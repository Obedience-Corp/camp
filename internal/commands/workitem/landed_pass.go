package workitem

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Obedience-Corp/camp/internal/campaign"
	"github.com/Obedience-Corp/camp/internal/config"
	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/project"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

// landedOutcome is what the landed pass does for one item.
type landedOutcome string

const (
	landedSilent   landedOutcome = ""
	landedAsk      landedOutcome = "ask"
	landedHeld     landedOutcome = "held"
	landedUnlinked landedOutcome = "unlinked"
	// landedAwaiting is a design whose run completed with nothing landed yet.
	landedAwaiting landedOutcome = "awaiting"
)

type landedItem struct {
	item    wkitem.WorkItem
	runID   string
	verdict landed.Verdict
	outcome landedOutcome
}

type landedPlan struct {
	items []landedItem
}

func (p landedPlan) with(outcome landedOutcome) []landedItem {
	var out []landedItem
	for _, it := range p.items {
		if it.outcome == outcome {
			out = append(out, it)
		}
	}
	return out
}

// resolveLandedMode maps merged_workitems to what can happen here: inference
// evidence prompts only when someone can answer and otherwise reports.
func resolveLandedMode(configured string, canAsk bool) string {
	switch configured {
	case FreshSweepModeOff:
		return FreshSweepModeOff
	case FreshSweepModePrompt:
		if canAsk {
			return FreshSweepModePrompt
		}
	}
	return FreshSweepModeReport
}

// configuredLandedMode reads merged_workitems for the campaign at cwd.
func configuredLandedMode(ctx context.Context) (string, error) {
	root, err := campaign.DetectCached(ctx)
	if err != nil {
		return "", camperrors.Wrap(err, "not in a camp directory")
	}
	cfg, err := config.LoadFreshConfig(ctx, root)
	if err != nil {
		return "", err
	}
	return cfg.ResolveFreshMergedWorkitems(), nil
}

// landedCandidates is every active workitem the landed pass may speak about:
// not a festival, not already handled by tier 1 this run, not recurring, and
// not in a workflow run that has yet to say done.
func landedCandidates(items []wkitem.WorkItem, handled map[string]bool) []wkitem.WorkItem {
	var out []wkitem.WorkItem
	for _, item := range items {
		if item.WorkflowType == wkitem.WorkflowTypeFestival || handled[item.Key] || wkitem.InDungeonPath(item.RelativePath) {
			continue
		}
		if item.Completion != nil && item.Completion.Policy == wkitem.CompletionPolicyRecurring {
			continue
		}
		if wf := item.WorkflowMeta; wf != nil && !loopSaidDoneOrAbsent(wf) {
			continue
		}
		out = append(out, item)
	}
	// Ask in path order, so the prompt sequence does not depend on discovery
	// order and repeats run to run.
	sort.SliceStable(out, func(i, j int) bool { return out[i].RelativePath < out[j].RelativePath })
	return out
}

// loopSaidDoneOrAbsent: no run is active, and the latest run completed or
// the item has no workflow loop at all.
func loopSaidDoneOrAbsent(wf *wkitem.WorkItemWorkflow) bool {
	if wf.ActiveRunID != "" {
		return false
	}
	if wf.LatestRunID == "" && wf.WorkflowID == "" {
		return true
	}
	return wf.LatestRunStatus == wkitem.RunStatusCompleted
}

// completedRunID is the run that said done, or "" for a loop-less item.
func completedRunID(item wkitem.WorkItem) string {
	if wf := item.WorkflowMeta; wf != nil && wf.ActiveRunID == "" && wf.LatestRunStatus == wkitem.RunStatusCompleted {
		return wf.LatestRunID
	}
	return ""
}

// landedOutcomeFor applies the outcome table: settled asks unless declined at
// the same evidence, open is listed only once something has landed, unknown
// is listed unless its only cause is a project directory that is not a
// checkout with nothing landed, and an unlinked design is listed only after its run.
func landedOutcomeFor(item wkitem.WorkItem, v landed.Verdict) landedOutcome {
	switch v.State {
	case landed.VerdictSettled:
		if item.Completion != nil && item.Completion.ReviewedEvidence != "" && item.Completion.ReviewedEvidence == v.Evidence {
			return landedSilent
		}
		return landedAsk
	case landed.VerdictOpen, landed.VerdictUnknown:
		if v.HasSettled() || (v.State == landed.VerdictUnknown && !v.OnlyNotCheckout()) {
			return landedHeld
		}
		if item.WorkflowType == wkitem.WorkflowTypeDesign && completedRunID(item) != "" {
			return landedAwaiting
		}
	case landed.VerdictUnlinked:
		if item.WorkflowType == wkitem.WorkflowTypeDesign && completedRunID(item) != "" {
			return landedUnlinked
		}
	}
	return landedSilent
}

// planLandedPass classifies the candidates against one fresh read of the link
// registry, so merge facts written earlier in this fresh run are seen.
func planLandedPass(ctx context.Context, cfg *config.CampaignConfig, root string, items []wkitem.WorkItem, handled map[string]bool, reader landed.FactsReader) (landedPlan, error) {
	cands := landedCandidates(items, handled)
	if len(cands) == 0 {
		return landedPlan{}, nil
	}
	registry, err := links.Load(ctx, root)
	if err != nil {
		return landedPlan{}, camperrors.Wrap(err, "loading workitem link registry")
	}
	layout := links.LayoutFor(cfg.Paths().Projects, cfg.Paths().Worktrees)
	itemLinks := make([][]links.Link, len(cands))
	var repos []string
	for i := range cands {
		itemLinks[i] = linksOfWorkitem(registry, &cands[i])
		repos = append(repos, primaryRepos(layout, itemLinks[i])...)
	}
	reader = withProjectCheckouts(ctx, root, reader, repos)
	facts, err := landed.ReadAll(ctx, reader, repos, landed.ReadOptions{Timeout: commitsPerRepoTimeout, Workers: commitsWorkerCount(len(repos))})
	if err != nil {
		return landedPlan{}, err
	}
	dirs := landed.ProbeScopeDirs(root, worktreeLinkPaths(itemLinks))
	var plan landedPlan
	for i, item := range cands {
		v := landed.Classify(landed.Input{
			Aliases: WorkitemAliases(refOfItem(item), &item), Links: itemLinks[i],
			Facts: facts, ExistingDirs: dirs.Existing, WorktreeResidue: dirs.Residue,
			WorktreeKeys: dirs.Keys, Layout: layout,
		})
		if outcome := landedOutcomeFor(item, v); outcome != landedSilent {
			plan.items = append(plan.items, landedItem{item: item, runID: completedRunID(item), verdict: v, outcome: outcome})
		}
	}
	return plan, nil
}

// checkoutReader reads a repository at the checkout camp's project list names
// for it: a nested project projects/<name>@<subpath> lives at its submodule.
type checkoutReader struct {
	inner     landed.FactsReader
	checkouts map[string]string
}

func (r checkoutReader) Read(ctx context.Context, repo string) (landed.RepoFacts, error) {
	if path, ok := r.checkouts[repo]; ok {
		repo = path
	}
	return r.inner.Read(ctx, repo)
}

// withProjectCheckouts maps nested project names to their checkouts with the
// project list, which is only consulted when a scope names one.
func withProjectCheckouts(ctx context.Context, root string, reader landed.FactsReader, repos []string) landed.FactsReader {
	nested := false
	for _, r := range repos {
		nested = nested || strings.Contains(r, "@")
	}
	if !nested {
		return reader
	}
	projects, err := project.ListLocations(ctx, root)
	if err != nil {
		return reader
	}
	checkouts := map[string]string{}
	for _, p := range projects {
		name := filepath.ToSlash(filepath.Join("projects", p.Name))
		if path := filepath.ToSlash(p.Path); path != name {
			checkouts[name] = path
		}
	}
	return checkoutReader{inner: reader, checkouts: checkouts}
}

func linksOfWorkitem(registry *links.Links, item *wkitem.WorkItem) []links.Link {
	var out []links.Link
	for _, l := range registry.Links {
		if wkitem.LinkMatchesWorkitem(item, l.WorkitemID, l.WorkitemKey) {
			out = append(out, l)
		}
	}
	return out
}

func primaryRepos(layout links.ScopeLayout, ls []links.Link) []string {
	var out []string
	for _, l := range ls {
		if l.Role != links.RolePrimary {
			continue
		}
		if repo := landed.RepoFor(layout, l.Scope); repo != "" {
			out = append(out, repo)
		}
	}
	return out
}

func worktreeLinkPaths(all [][]links.Link) []string {
	var out []string
	for _, ls := range all {
		for _, l := range ls {
			if l.Scope.Kind == links.ScopeWorktree {
				out = append(out, l.Scope.Path)
			}
		}
	}
	return out
}

// handledKeys is the set tier 1 already promoted, asked about, or reported.
func handledKeys(work *sweepWork) map[string]bool {
	out := map[string]bool{}
	for _, c := range work.actionable {
		out[c.Item.Key] = true
	}
	for _, s := range work.skipped {
		out[s.Item.Key] = true
	}
	return out
}

// planLandedFor runs the plan for a resolved sweep, or returns an empty plan
// when merged_workitems is off: no discovery beyond tier 1's and no git.
func planLandedFor(ctx context.Context, work *sweepWork, mode string) (landedPlan, error) {
	if mode == FreshSweepModeOff {
		return landedPlan{}, nil
	}
	return planLandedPass(ctx, work.cfg, work.root, work.items, handledKeys(work), landed.GitReader{Root: work.root, CampaignID: work.cfg.ID})
}
