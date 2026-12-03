package workitem

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/Obedience-Corp/camp/internal/config"
	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	commit "github.com/Obedience-Corp/camp/internal/git/commit"
	"github.com/Obedience-Corp/camp/internal/intent"
	"github.com/Obedience-Corp/camp/internal/ledger"
	"github.com/Obedience-Corp/camp/internal/paths"
	"github.com/Obedience-Corp/camp/internal/ui"
	"github.com/Obedience-Corp/camp/internal/ui/interaction"
	"github.com/Obedience-Corp/camp/internal/ui/theme"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/pkg/ledgerkit"
)

// runLandedPass prints held and unlinked items, then asks per settled item in
// prompt mode or lists it in report mode. Nothing promotes without an answer.
func runLandedPass(ctx context.Context, cmd *cobra.Command, cfg *config.CampaignConfig, root string, plan landedPlan, mode string) error {
	out := cmd.OutOrStdout()
	if mode != FreshSweepModePrompt {
		return writeLandedReport(out, plan, true)
	}
	if err := writeLandedReport(out, plan, false); err != nil {
		return err
	}
	ask := plan.with(landedAsk)
	for i, it := range ask {
		if err := ctx.Err(); err != nil {
			return err
		}
		promote, err := interaction.Confirm(ctx, landedPromptTitle(it.item), landedPromptDescription(it), "Promote", "Skip")
		if err != nil {
			if !theme.IsCancelled(err) && ctx.Err() == nil {
				_, _ = fmt.Fprintf(out, "%s prompt failed for %s: %v\n", ui.WarningIcon(), landedLabel(it.item), err)
				continue
			}
			_, _ = fmt.Fprintf(out, "  %s cancelled; %d workitem(s) left untouched\n", ui.InfoIcon(), len(ask)-i)
			return nil
		}
		applyLandedAnswer(ctx, cmd, cfg, root, it, promote)
		if remaining := len(ask) - i - 1; !promote && remaining > 0 && skipAllRemaining(ctx, remaining) {
			_, _ = fmt.Fprintf(out, "  %s %d workitem(s) left for the next run\n", ui.InfoIcon(), remaining)
			return nil
		}
	}
	return nil
}

func applyLandedAnswer(ctx context.Context, cmd *cobra.Command, cfg *config.CampaignConfig, root string, it landedItem, promote bool) {
	out := cmd.OutOrStdout()
	if !promote {
		if err := recordLandedDecline(ctx, cmd, cfg, root, it.item, it.verdict.Evidence); err != nil {
			_, _ = fmt.Fprintf(out, "%s could not remember the skip for %s: %v\n", ui.WarningIcon(), landedLabel(it.item), err)
		}
		return
	}
	if err := PromoteMergedWorkitem(ctx, out, cfg, root, it.item, wkitem.EvidenceLandedImplementation); err != nil {
		_, _ = fmt.Fprintf(out, "%s promote failed for %s: %v\n", ui.WarningIcon(), landedLabel(it.item), err)
		return
	}
	_, _ = fmt.Fprintf(out, "%s promoted %s to completed\n", ui.SuccessIcon(), landedLabel(it.item))
}

func skipAllRemaining(ctx context.Context, remaining int) bool {
	all, err := interaction.Confirm(ctx, fmt.Sprintf("Skip all %d remaining without asking?", remaining), "", "Skip all", "Keep asking")
	return err == nil && all
}

func landedPromptTitle(item wkitem.WorkItem) string {
	label := item.Title
	if label == "" {
		label = wkitem.LinkWorkitemID(&item)
	}
	target := "Promote to completed?"
	if item.WorkflowType == wkitem.WorkflowTypeIntent {
		target = "Move it to done?"
	}
	return fmt.Sprintf("%s %q is implemented. %s", capitalized(string(item.WorkflowType)), label, target)
}

func capitalized(s string) string {
	if s == "" {
		return "Workitem"
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func landedPromptDescription(it landedItem) string {
	lines := []string{"ID:        " + landedLabel(it.item)}
	if it.item.RelativePath != "" {
		lines = append(lines, "Directory: "+filepath.ToSlash(it.item.RelativePath))
	}
	if it.runID != "" {
		lines = append(lines, "Run:       "+it.runID+" completed")
	}
	settled := it.verdict.ScopesIn(landed.ScopeSettled)
	width := 0
	for _, s := range settled {
		width = max(width, len(s.Repo))
	}
	for i, s := range settled {
		label := "Landed:    "
		if i > 0 {
			label = strings.Repeat(" ", len(label))
		}
		lines = append(lines, fmt.Sprintf("%s%-*s  %s", label, width, s.Repo, s.Reason))
	}
	return strings.Join(lines, "\n")
}

// recordLandedDecline remembers the evidence a person declined, through the
// completion write path for directories and the intent file for intents.
func recordLandedDecline(ctx context.Context, cmd *cobra.Command, cfg *config.CampaignConfig, root string, item wkitem.WorkItem, evidence string) error {
	if item.WorkflowType == wkitem.WorkflowTypeIntent {
		return recordIntentLandedDecline(ctx, cmd, cfg, root, item, evidence)
	}
	result, err := setWorkitemCompletion(ctx, cmd, wkitem.LinkWorkitemID(&item), completionRequest{Decision: completionSkipLanded, Evidence: evidence})
	if err != nil {
		return err
	}
	return emitCompletionHuman(cmd.OutOrStdout(), result, completionSkipLanded)
}

func recordIntentLandedDecline(ctx context.Context, cmd *cobra.Command, cfg *config.CampaignConfig, root string, item wkitem.WorkItem, evidence string) error {
	svc := intent.NewIntentService(root, paths.NewResolverFromConfig(root, cfg).Intents())
	id := wkitem.LinkWorkitemID(&item)
	i, err := svc.Find(ctx, id)
	if err != nil {
		return camperrors.Wrapf(err, "finding idea %s", id)
	}
	i.CompletionReviewedEvidence = evidence
	if err := svc.Save(ctx, i); err != nil {
		return camperrors.Wrap(err, "saving idea")
	}
	title := fmt.Sprintf("skip landed evidence %s for %s", evidence, landedLabel(item))
	ledger.NewFromRoot(ctx, root, ledger.WarnTo(cmd.ErrOrStderr())).
		Emit(ctx, ledgerkit.KindDecided, ledgerkit.Scope{Workitem: id},
			ledger.WithWhy(title),
			ledger.WithPayload(map[string]any{"target": "completion", "decision": string(completionSkipLanded), "after_reviewed_evidence": evidence}))
	opts := AmbientCommitOptions(ctx, root, cfg.ID, cmd.ErrOrStderr())
	opts.Files = commit.NormalizeFiles(root, i.Path)
	opts.SelectiveOnly = true
	res := commit.Intent(ctx, commit.IntentOptions{Options: opts, Action: commit.IntentEdit, IntentTitle: i.Title, Description: title})
	if res.Err != nil {
		return camperrors.Wrap(res.Err, "committing idea skip")
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "  skipped %s; asks again when newer work lands\n", landedLabel(item))
	return err
}
