package fresh

import (
	"context"
	"path/filepath"
	"strings"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/prune"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
	"github.com/Obedience-Corp/camp/internal/worktree"
)

// listWorktreeBranchPaths records each live (non-detached) worktree's git
// branch → campaign-relative path. Capture this BEFORE prune: after prune the
// branch is gone and the worktree is often detached or removed, so git can no
// longer answer "which worktree held this branch."
//
// A non-nil error means the map could not be captured (ctx already cancelled,
// or `git worktree list` failed): callers must NOT treat that the same as "git
// has no live worktree for this branch" and fall back to basename guessing.
// That fallback is exactly Bug A (feat/fix/chore prefixes never matching); an
// unrequested map must not silently reopen it.
func listWorktreeBranchPaths(ctx context.Context, root, projectPath string) (map[string]string, error) {
	if projectPath == "" {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := worktree.NewGitWorktree(projectPath).List(ctx)
	if err != nil {
		return nil, camperrors.Wrap(err, "list worktrees before prune")
	}
	out := make(map[string]string, len(entries))
	for _, e := range entries {
		if e.IsDetached || e.Branch == "" || e.Branch == "HEAD (detached)" {
			continue
		}
		out[e.Branch] = worktreeScopePath(root, e.Path)
	}
	return out, nil
}

// worktreeScopePath converts a git worktree absolute path to the slash-form
// campaign-relative path stored on worktree-scope links.
func worktreeScopePath(root, abs string) string {
	if abs == "" {
		return ""
	}
	if root != "" {
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			root = resolved
		}
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			abs = resolved
		}
		if rel, err := filepath.Rel(root, abs); err == nil {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(filepath.Clean(abs))
}

func canonicalPrunedBranch(branch string) string {
	branch = strings.TrimSpace(branch)
	branch = strings.TrimPrefix(branch, "refs/heads/")
	branch = strings.TrimPrefix(branch, "origin/")
	return branch
}

func lookupBranchPath(branchPaths map[string]string, branch string) (string, bool) {
	if len(branchPaths) == 0 || branch == "" {
		return "", false
	}
	if path, ok := branchPaths[branch]; ok && path != "" {
		return path, true
	}
	canon := canonicalPrunedBranch(branch)
	if canon != branch {
		if path, ok := branchPaths[canon]; ok && path != "" {
			return path, true
		}
	}
	return "", false
}

func sameScopePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return filepath.ToSlash(filepath.Clean(a)) == filepath.ToSlash(filepath.Clean(b))
}

// mergeEquivalentBranches names the deleted branches prune matched to the
// base by squash or patch-id equivalence or a merged pull request head.
func mergeEquivalentBranches(results []prune.Result) map[string]bool {
	out := map[string]bool{}
	for _, r := range results {
		if r.MergeEquivalent && (r.Status == prune.StatusDeleted || r.Status == prune.StatusWouldDelete) {
			out[canonicalPrunedBranch(r.Branch)] = true
		}
	}
	return out
}

// mergeProof is the evidence a pruned branch's merge can rest on. history,
// when set, reports git-graph proof for a branch: see mergedByHistory.
type mergeProof struct {
	equivalent map[string]bool
	landedRefs map[string]landed.LandedRef
	refOf      func(links.Link) string
	history    func(branch string) bool
}

// proveMerges keeps a match only when the deletion proves work merged: prune
// saw equivalence, the link's workitem has tagged commits on the default
// branch, or git history shows the branch's own commits arriving there. A tip
// that is merely an ancestor may be a branch with no commits.
func proveMerges(pending []prunedLinkMerge, p mergeProof) (proven, unproven []prunedLinkMerge) {
	for _, m := range pending {
		if p.proves(m) {
			proven = append(proven, m)
			continue
		}
		unproven = append(unproven, m)
	}
	return proven, unproven
}

func (p mergeProof) proves(m prunedLinkMerge) bool {
	if p.equivalent[m.branch] {
		return true
	}
	if p.refOf != nil {
		if ref := p.refOf(m.link); ref != "" && p.landedRefs[ref].Count > 0 {
			return true
		}
	}
	return p.history != nil && p.history(m.branch)
}

// prunedLinkMerge is one worktree link row whose branch prune just deleted.
type prunedLinkMerge struct {
	link   links.Link
	branch string
}

// matchPrunedBranchLinks maps each pruned branch to the worktree link rows at
// the path git recorded for it before prune. Directory-name matching is the
// fallback only when git had no worktree for the branch, only within this
// project, and never when the branch map could not be captured.
func matchPrunedBranchLinks(all []links.Link, layout links.ScopeLayout, projectScope string, prunedBranches []string, branchPaths map[string]string, listFailed bool) []prunedLinkMerge {
	var out []prunedLinkMerge
	seenBranch, seenLink := map[string]bool{}, map[string]bool{}
	for _, raw := range prunedBranches {
		branch := canonicalPrunedBranch(raw)
		if branch == "" || seenBranch[branch] {
			continue
		}
		seenBranch[branch] = true
		for _, link := range linksForPrunedBranch(all, layout, projectScope, branch, branchPaths, listFailed) {
			if seenLink[link.ID] {
				continue
			}
			seenLink[link.ID] = true
			out = append(out, prunedLinkMerge{link: link, branch: branch})
		}
	}
	return out
}

func linksForPrunedBranch(all []links.Link, layout links.ScopeLayout, projectScope, branch string, branchPaths map[string]string, listFailed bool) []links.Link {
	if path, mapped := lookupBranchPath(branchPaths, branch); mapped {
		return worktreeLinksWhere(all, func(l links.Link) bool { return sameScopePath(l.Scope.Path, path) })
	}
	if listFailed {
		return nil
	}
	return worktreeLinksWhere(all, func(l links.Link) bool {
		return filepath.Base(filepath.FromSlash(l.Scope.Path)) == branch &&
			sameScopePath(l.Scope.ProjectFor(layout), projectScope)
	})
}

func worktreeLinksWhere(all []links.Link, keep func(links.Link) bool) []links.Link {
	var out []links.Link
	for _, l := range all {
		if l.Scope.Kind == links.ScopeWorktree && keep(l) {
			out = append(out, l)
		}
	}
	return out
}
