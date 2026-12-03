package fresh

import (
	"context"
	"strings"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/git"
)

// localBranchTips maps each local branch to its tip SHA. Capture it before
// prune: the refs are gone afterwards, and only the tip says what merged.
func localBranchTips(ctx context.Context, projectPath string) (map[string]string, error) {
	out, err := git.Output(ctx, projectPath, "for-each-ref", "--format=%(refname:short)%09%(objectname)", "refs/heads")
	if err != nil {
		return nil, camperrors.Wrap(err, "list branch tips before prune")
	}
	tips := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if branch, sha, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && branch != "" {
			tips[branch] = sha
		}
	}
	return tips, nil
}

// commitSHA resolves ref to a commit, or "" when it does not resolve.
func commitSHA(ctx context.Context, repo, ref string) string {
	out, err := git.Output(ctx, repo, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// mergedByHistory proves from the graph that a branch's own commits reached
// the default ref, with no tag needed. Either the tip arrived in this run's
// pull (on neither the local nor the origin default before the fetch, on the
// default after it), or a merge commit on the default's first-parent history
// names the tip as a side parent; `git merge` of a branch with no commits of
// its own makes no merge commit. A tip that was already on either default, or
// already fetched, proves nothing. Any git error leaves the merge unproven.
func mergedByHistory(ctx context.Context, repo, tip string, prePull []string, postRef string) bool {
	if tip == "" || postRef == "" {
		return false
	}
	if after, err := git.IsAncestor(ctx, repo, tip, postRef); err != nil || !after {
		return false
	}
	if arrivedWithPull(ctx, repo, tip, prePull) {
		return true
	}
	return mergedAsSideParent(ctx, repo, tip, postRef)
}

// arrivedWithPull: the tip was an ancestor of none of the pre-fetch default
// refs. With no pre-fetch ref resolved there is no baseline, so no proof.
func arrivedWithPull(ctx context.Context, repo, tip string, prePull []string) bool {
	baseline := false
	for _, ref := range prePull {
		if ref == "" {
			continue
		}
		before, err := git.IsAncestor(ctx, repo, tip, ref)
		if err != nil || before {
			return false
		}
		baseline = true
	}
	return baseline
}

// mergedAsSideParent walks only the first-parent merges not reachable from
// the tip, which bounds the walk to history since the branch point.
func mergedAsSideParent(ctx context.Context, repo, tip, postRef string) bool {
	out, err := git.Output(ctx, repo, "rev-list", "--first-parent", "--merges", "--parents", postRef, "^"+tip)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		parents := strings.Fields(line)
		if len(parents) < 3 {
			continue
		}
		for _, p := range parents[2:] {
			if p == tip {
				return true
			}
		}
	}
	return false
}
