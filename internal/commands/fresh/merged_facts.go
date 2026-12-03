package fresh

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Obedience-Corp/camp/internal/campaign"
	"github.com/Obedience-Corp/camp/internal/config"
	"github.com/Obedience-Corp/camp/internal/git"
	commit "github.com/Obedience-Corp/camp/internal/git/commit"
	"github.com/Obedience-Corp/camp/internal/intent"
	"github.com/Obedience-Corp/camp/internal/ui"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

// campaignRootFor is the threaded campRoot when set, else a cwd detect. Empty
// disables merge-fact recording for this project.
func campaignRootFor(ctx context.Context, opts freshOptions) string {
	if opts.campRoot != "" {
		return opts.campRoot
	}
	root, err := campaign.DetectCached(ctx)
	if err != nil {
		return ""
	}
	return root
}

// pruneMerge is what prune observed. equivalent names the deletions proven by
// squash or patch-id equivalence or a merged pull request head; the rest were
// ancestors of the base, which alone does not prove any work was merged.
// tips are the branch tips before prune, prePull the local and origin
// default before the fetch, and postRef the base prune measured against.
type pruneMerge struct {
	root, projectPath string
	deleted           []string
	equivalent        map[string]bool
	branchPaths       map[string]string
	branchPathsErr    error
	tips              map[string]branchTip
	prePull           []string
	postRef           string
	dryRun            bool
}

// recordPrunedMerges writes a merged fact on every worktree link whose branch
// prune just deleted. Recording a fact is not a decision, so it ignores
// merged_workitems and never prompts. Failures are reported, never fatal.
func recordPrunedMerges(ctx context.Context, out io.Writer, pm pruneMerge) {
	if pm.root == "" || len(pm.deleted) == 0 {
		return
	}
	if pm.branchPathsErr != nil {
		_, _ = fmt.Fprintf(out, "%s merge facts: worktree branch map unavailable (%v); directory-name matching is off\n", ui.WarningIcon(), pm.branchPathsErr)
	}
	cfg, err := config.LoadCampaignConfig(ctx, pm.root)
	if err != nil {
		_, _ = fmt.Fprintf(out, "%s merge facts not recorded: %v\n", ui.WarningIcon(), err)
		return
	}
	registry, err := links.Load(ctx, pm.root)
	if err != nil {
		_, _ = fmt.Fprintf(out, "%s merge facts not recorded: %v\n", ui.WarningIcon(), err)
		return
	}
	layout := links.LayoutFor(cfg.Paths().Projects, cfg.Paths().Worktrees)
	pending := unrecordedMerges(matchPrunedBranchLinks(registry.Links, layout, projectRelPath(pm.root, pm.projectPath),
		pm.deleted, pm.branchPaths, pm.branchPathsErr != nil))
	pending = provenMerges(ctx, out, pm, cfg.ID, pending)
	if len(pending) == 0 {
		return
	}
	if pm.dryRun {
		for _, m := range pending {
			_, _ = fmt.Fprintf(out, "  would record merge of %s on link %s\n", m.branch, m.link.ID)
		}
		return
	}
	written, err := writeMergeFacts(ctx, pm, pending)
	if err != nil {
		_, _ = fmt.Fprintf(out, "%s merge facts not recorded: %v\n", ui.WarningIcon(), err)
		return
	}
	for _, m := range written {
		_, _ = fmt.Fprintf(out, "  recorded merge of %s on link %s\n", m.branch, m.link.ID)
	}
	commitMergeFacts(ctx, out, cfg, pm.root, written)
}

// provenMerges drops matches with no proof of merged work and says so. The
// landed refs are read once, and only when an ancestry deletion needs them.
func provenMerges(ctx context.Context, out io.Writer, pm pruneMerge, campaignID string, pending []prunedLinkMerge) []prunedLinkMerge {
	proof := mergeProof{
		equivalent: pm.equivalent,
		refOf:      func(l links.Link) string { return linkWorkitemRef(ctx, pm.root, l) },
		history: func(m prunedLinkMerge) bool {
			return mergedByHistory(ctx, pm.projectPath, pm.tips[m.branch], m.link.CreatedAt, pm.prePull, pm.postRef)
		},
	}
	defaultRef := "the default branch"
	for _, m := range pending {
		if pm.equivalent[m.branch] {
			continue
		}
		ref, landedRefs, err := landed.LandedRefs(ctx, pm.projectPath, campaignID)
		if err != nil {
			_, _ = fmt.Fprintf(out, "%s merge facts: could not read tagged commits (%v); tags are not used as proof\n", ui.WarningIcon(), err)
		}
		if ref != "" {
			defaultRef = ref
		}
		proof.landedRefs = landedRefs
		break
	}
	proven, unproven := proveMerges(pending, proof)
	for _, m := range unproven {
		_, _ = fmt.Fprintf(out, "  no merge recorded for %s on link %s: no commits made since the link, pulled commits, or workitem-tagged commits show its own work on %s\n", m.branch, m.link.ID, defaultRef)
	}
	return proven
}

func unrecordedMerges(matches []prunedLinkMerge) []prunedLinkMerge {
	var out []prunedLinkMerge
	for _, m := range matches {
		if m.link.Merged == nil {
			out = append(out, m)
		}
	}
	return out
}

func writeMergeFacts(ctx context.Context, pm pruneMerge, pending []prunedLinkMerge) ([]prunedLinkMerge, error) {
	fact := links.LinkMerge{At: time.Now().UTC().Truncate(time.Second), Via: links.MergeViaPrune}
	if ref, err := git.LocalDefaultRef(ctx, pm.projectPath); err == nil {
		fact.DefaultRef = ref
		fact.DefaultSHA, fact.At = defaultTip(ctx, pm.projectPath, ref, fact.At)
	}
	var written []prunedLinkMerge
	err := links.WithLock(ctx, pm.root, func(reg *links.Links) error {
		written = applyMergeFacts(reg, pending, fact)
		if len(written) == 0 {
			return links.ErrSkipSave
		}
		return nil
	})
	return written, err
}

// defaultTip is the default ref's short SHA and commit time. The commit time,
// not the clock, dates the fact, so evidence ordering follows git history.
func defaultTip(ctx context.Context, repo, ref string, fallback time.Time) (string, time.Time) {
	out, err := git.Output(ctx, repo, "log", "-1", "--format=%h%x1f%cI", "--abbrev=8", ref)
	if err != nil {
		return "", fallback
	}
	sha, date, _ := strings.Cut(strings.TrimSpace(out), "\x1f")
	at, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return sha, fallback
	}
	return sha, at.UTC()
}

// applyMergeFacts sets the fact on rows that still have none, so a second
// prune of the same branch never duplicates or rewrites it.
func applyMergeFacts(reg *links.Links, pending []prunedLinkMerge, fact links.LinkMerge) []prunedLinkMerge {
	var written []prunedLinkMerge
	for _, m := range pending {
		row, ok := reg.FindByID(m.link.ID)
		if !ok || row.Merged != nil {
			continue
		}
		f := fact
		f.Branch = m.branch
		row.Merged = &f
		m.link = *row
		written = append(written, m)
	}
	return written
}

func commitMergeFacts(ctx context.Context, out io.Writer, cfg *config.CampaignConfig, root string, written []prunedLinkMerge) {
	first := written[0].link
	var id, ref string
	if sameWorkitem(written) {
		id, ref = first.WorkitemID, linkWorkitemRef(ctx, root, first)
	}
	res := commit.Workitem(ctx, commit.WorkitemOptions{
		Options: commit.Options{
			CampaignRoot: root, CampaignID: cfg.ID,
			Files: commit.NormalizeFiles(root, links.LinksPath(root)), SelectiveOnly: true,
		},
		Action:      commit.WorkitemEdit,
		WorkitemID:  id,
		WorkitemRef: ref,
		Title:       mergeFactsCommitTitle(written, ref),
	})
	if res.Err != nil {
		_, _ = fmt.Fprintf(out, "%s merge facts recorded but not committed: %v\n", ui.WarningIcon(), res.Err)
	}
}

func sameWorkitem(written []prunedLinkMerge) bool {
	for _, m := range written[1:] {
		if m.link.WorkitemID != written[0].link.WorkitemID {
			return false
		}
	}
	return true
}

func mergeFactsCommitTitle(written []prunedLinkMerge, ref string) string {
	if len(written) == 1 {
		who := ref
		if who == "" {
			who = written[0].link.WorkitemID
		}
		return fmt.Sprintf("Record merged branch %s for %s", written[0].branch, who)
	}
	branches := make([]string, 0, len(written))
	for _, m := range written {
		branches = append(branches, m.branch)
	}
	return "Record merged branches " + strings.Join(branches, ", ")
}

// linkWorkitemRef reads the WI- ref of the workitem the link's key names: the
// .workitem marker for a directory, the frontmatter for an intent. Unmarked
// directories have none; callers fall back to the workitem id.
func linkWorkitemRef(ctx context.Context, root string, link links.Link) string {
	kind, rel, ok := strings.Cut(link.WorkitemKey, ":")
	if !ok || rel == "" {
		return ""
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if kind == string(wkitem.WorkflowTypeIntent) {
		content, err := os.ReadFile(abs)
		if err != nil {
			return ""
		}
		i, err := intent.ParseIntentFromFile(abs, content)
		if err != nil {
			return ""
		}
		return i.Ref
	}
	meta, err := wkitem.LoadMetadata(ctx, abs)
	if err != nil || meta == nil {
		return ""
	}
	return meta.Ref
}

// projectRelPath returns projectPath relative to the campaign root, slash-form.
func projectRelPath(root, projectPath string) string {
	rel, err := filepath.Rel(root, projectPath)
	if err != nil {
		return projectPath
	}
	return filepath.ToSlash(rel)
}
