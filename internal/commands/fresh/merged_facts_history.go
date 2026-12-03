package fresh

import (
	"context"
	"strings"
	"time"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/git"
)

// branchTip is a branch's tip and its committer date, captured before the
// fetch: the refs are gone afterwards, and only the tip says what merged.
// Unique is set by uniqueTip.
type branchTip struct {
	SHA       string
	Committed time.Time
	Unique    bool
}

func localBranchTips(ctx context.Context, projectPath string) (map[string]branchTip, error) {
	out, err := git.Output(ctx, projectPath, "for-each-ref", "--format=%(refname:lstrip=2)%09%(objectname)%09%(committerdate:iso-strict)", "refs/heads")
	if err != nil {
		return nil, camperrors.Wrap(err, "list branch tips before prune")
	}
	tips := map[string]branchTip{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) != 3 || fields[0] == "" {
			continue
		}
		committed, _ := time.Parse(time.RFC3339, fields[2])
		tips[fields[0]] = branchTip{SHA: fields[1], Committed: committed}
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

// mergedByHistory proves from the graph and dates that a branch's own
// commits reached the default ref, with no tag needed. The tip must be on the
// default after the pull, and either it arrived with this run's pull (on
// neither the local nor the origin default before the fetch), or it was
// committed at or after the link was created and reached the default through
// a merge rather than as a commit on its first-parent chain. A branch cut from
// the default with no commits of its own sits on that chain. Any git error
// leaves the merge unproven, and so does a tip another ref shares (see
// uniqueTip).
func mergedByHistory(ctx context.Context, repo string, tip branchTip, linkCreated time.Time, prePull []string, postRef string) bool {
	if tip.SHA == "" || !tip.Unique || postRef == "" {
		return false
	}
	if after, err := git.IsAncestor(ctx, repo, tip.SHA, postRef); err != nil || !after {
		return false
	}
	if arrivedWithPull(ctx, repo, tip.SHA, prePull) {
		return true
	}
	return committedSinceLink(tip, linkCreated) && offFirstParentChain(ctx, repo, tip.SHA, postRef)
}

// offFirstParentChain walks the default's first-parent history down to the
// tip's parents, so the walk ends at the branch point; the tip is on the chain
// only if the walk passes through it. An error counts as on the chain.
func offFirstParentChain(ctx context.Context, repo, tip, postRef string) bool {
	out, err := git.Output(ctx, repo, "rev-list", "--first-parent", postRef, "--not", tip+"^@")
	if err != nil {
		return false
	}
	for _, sha := range strings.Fields(out) {
		if sha == tip {
			return false
		}
	}
	return true
}

// committedSinceLink: both times are whole seconds, so a commit made in the
// second the link was created counts as the branch's own work.
func committedSinceLink(tip branchTip, linkCreated time.Time) bool {
	if tip.Committed.IsZero() || linkCreated.IsZero() {
		return false
	}
	return !tip.Committed.Before(linkCreated.Truncate(time.Second))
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
