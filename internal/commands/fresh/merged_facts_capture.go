package fresh

import (
	"context"
	"strings"

	"github.com/Obedience-Corp/camp/internal/config"
	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

// mergeEvidence is read before fresh fetches: the default refs as they were,
// the worktree each branch was checked out in, and each branch's tip.
type mergeEvidence struct {
	root           string
	prePull        []string
	branchPaths    map[string]string
	branchPathsErr error
	tips           map[string]branchTip
}

// captureMergeEvidence reads the evidence for one project. Only branches that
// match an unrecorded worktree link get the uniqueness check, which is the
// costly part. Failures leave fields empty, which proves nothing.
func captureMergeEvidence(ctx context.Context, root, projectPath, defaultBranch string) mergeEvidence {
	ev := mergeEvidence{root: root}
	if root == "" {
		return ev
	}
	ev.prePull = []string{
		commitSHA(ctx, projectPath, defaultBranch),
		commitSHA(ctx, projectPath, "origin/"+defaultBranch),
	}
	ev.branchPaths, ev.branchPathsErr = listWorktreeBranchPaths(ctx, root, projectPath)
	tips, err := localBranchTips(ctx, projectPath)
	if err != nil {
		return ev
	}
	for branch := range linkedBranches(ctx, root, projectPath, tips, ev.branchPaths, ev.branchPathsErr != nil) {
		tip := tips[branch]
		tip.Unique = uniqueTip(ctx, projectPath, branch, tip.SHA, defaultBranch, ev.prePull)
		tips[branch] = tip
	}
	ev.tips = tips
	return ev
}

// linkedBranches names the local branches a worktree link without a merge
// fact would match if prune deleted them.
func linkedBranches(ctx context.Context, root, projectPath string, tips map[string]branchTip, branchPaths map[string]string, listFailed bool) map[string]bool {
	cfg, err := config.LoadCampaignConfig(ctx, root)
	if err != nil {
		return nil
	}
	registry, err := links.Load(ctx, root)
	if err != nil {
		return nil
	}
	branches := make([]string, 0, len(tips))
	for b := range tips {
		branches = append(branches, b)
	}
	layout := links.LayoutFor(cfg.Paths().Projects, cfg.Paths().Worktrees)
	out := map[string]bool{}
	for _, m := range unrecordedMerges(matchPrunedBranchLinks(root, registry.Links, layout, projectRelPath(root, projectPath), branches, branchPaths, listFailed)) {
		out[m.branch] = true
	}
	return out
}

// uniqueTip: no ref other than the branch's own and the default's holds the
// tip as its own work. A branch cut at another branch's tip, with no commits
// of its own, shares that tip, so neither can claim it. A ref that contains
// the tip only through the default branch, cut from the default after the
// merge, does not count. Local refs only; any error is not unique.
func uniqueTip(ctx context.Context, repo, branch, tip, defaultBranch string, prePull []string) bool {
	if tip == "" {
		return false
	}
	out, err := git.Output(ctx, repo, "for-each-ref", "--contains", tip,
		"--format=%(refname)%09%(objectname)%09%(*objectname)", "refs/heads", "refs/remotes", "refs/tags")
	if err != nil {
		return false
	}
	allowed := map[string]bool{
		"refs/heads/" + branch: true, "refs/remotes/origin/" + branch: true,
		"refs/heads/" + defaultBranch: true, "refs/remotes/origin/" + defaultBranch: true,
		"refs/remotes/origin/HEAD": true,
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if fields[0] == "" || allowed[fields[0]] {
			continue
		}
		for _, sha := range fields[1:] {
			if sha == tip {
				return false
			}
		}
		if stacksOn(ctx, repo, fields[0], tip, prePull) {
			return false
		}
	}
	return true
}

// stacksOn: one of ref's commits that are not on the pre-fetch default has
// the tip as a parent, so ref builds on the tip itself rather than on a
// default commit that already contains it.
func stacksOn(ctx context.Context, repo, ref, tip string, prePull []string) bool {
	args := []string{"rev-list", "--parents", ref}
	var not []string
	for _, sha := range prePull {
		if sha != "" {
			not = append(not, sha)
		}
	}
	if len(not) > 0 {
		args = append(append(args, "--not"), not...)
	}
	out, err := git.Output(ctx, repo, args...)
	if err != nil {
		return true
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		for _, parent := range fields[min(1, len(fields)):] {
			if parent == tip {
				return true
			}
		}
	}
	return false
}
