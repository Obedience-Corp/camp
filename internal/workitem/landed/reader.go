package landed

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/worktree"
)

// FactsReader reads one repository, addressed by campaign-relative path.
type FactsReader interface {
	Read(ctx context.Context, repo string) (RepoFacts, error)
}

// GitReader reads already-fetched local refs only. Only tags carrying
// CampaignID count, so another camp sharing a repository cannot settle an item.
type GitReader struct {
	Root       string
	CampaignID string
}

const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
	logFormat = "--format=%H%x1f%cI%x1f%S%x1f%s%x1f%b%x1e"
)

func (r GitReader) Read(ctx context.Context, repo string) (RepoFacts, error) {
	abs := filepath.Join(r.Root, filepath.FromSlash(repo))
	if err := requireCheckout(ctx, abs, repo); err != nil {
		return RepoFacts{}, err
	}
	defaultRef, err := git.LocalDefaultRef(ctx, abs)
	if err != nil {
		return RepoFacts{}, err
	}
	facts := RepoFacts{DefaultRef: defaultRef}
	if facts.Landed, err = readLanded(ctx, abs, r.CampaignID, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	if facts.Unlanded, err = readUnlanded(ctx, abs, r.CampaignID, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	if facts.Unmerged, err = unmergedRefs(ctx, abs, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	if facts.Worktrees, err = readWorktrees(ctx, r.Root, abs, defaultRef, facts.Unmerged); err != nil {
		return RepoFacts{}, err
	}
	return facts, nil
}

// LandedRefs reads this camp's tagged commits on a repository's local default
// ref, addressed by absolute path. It never fetches.
func LandedRefs(ctx context.Context, repo, campaignID string) (string, map[string]LandedRef, error) {
	if err := requireCheckout(ctx, repo, repo); err != nil {
		return "", nil, err
	}
	defaultRef, err := git.LocalDefaultRef(ctx, repo)
	if err != nil {
		return "", nil, err
	}
	refs, err := readLanded(ctx, repo, campaignID, defaultRef)
	return defaultRef, refs, err
}

// ErrNotCheckout marks a project directory that is not the root of its own
// checkout, such as an uninitialized submodule.
var ErrNotCheckout = camperrors.New("not a git checkout")

// requireCheckout refuses a directory that is not the root of its own
// checkout. In an uninitialized submodule or a plain directory, git walks up
// and answers from the enclosing camp repository, whose own tagged commits
// would then read as the project's landed work.
func requireCheckout(ctx context.Context, abs, label string) error {
	ok, err := git.IsWorktreeRoot(ctx, abs)
	if err != nil {
		return camperrors.Wrapf(err, "check %s is a git checkout", label)
	}
	if !ok {
		return ErrNotCheckout
	}
	return nil
}

type logEntry struct {
	sha    string
	date   time.Time
	source string
	refs   []string
}

func readLanded(ctx context.Context, repo, campaignID, defaultRef string) (map[string]LandedRef, error) {
	entries, err := taggedLog(ctx, repo, campaignID, defaultRef)
	if err != nil {
		return nil, err
	}
	out := map[string]LandedRef{}
	for _, e := range entries {
		for _, ref := range e.refs {
			l := out[ref]
			l.Count++
			if l.SHA == "" || e.date.After(l.Date) {
				l.SHA, l.Date = e.sha, e.date
			}
			out[ref] = l
		}
	}
	return out, nil
}

// readUnlanded reads local branches and origin's remote-tracking refs, so a
// pushed branch with no local ref still holds its item. It never fetches.
// --exclude patterns for --remotes are relative to refs/remotes/.
func readUnlanded(ctx context.Context, repo, campaignID, defaultRef string) (map[string][]string, error) {
	entries, err := taggedLog(ctx, repo, campaignID, "--source", "--branches", "--exclude=origin/HEAD", "--remotes=origin", "--not", defaultRef)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	seen := map[string]bool{}
	for _, e := range entries {
		branch := strings.TrimPrefix(strings.TrimPrefix(e.source, "refs/heads/"), "refs/remotes/")
		for _, ref := range e.refs {
			if branch == "" || seen[ref+"\x00"+branch] {
				continue
			}
			seen[ref+"\x00"+branch] = true
			out[ref] = append(out[ref], branch)
		}
	}
	return out, nil
}

// taggedLog uses --grep only as a prefilter: a commit counts for a ref only
// when its subject or a body line carries a parseable campaign tag.
func taggedLog(ctx context.Context, repo, campaignID string, revs ...string) ([]logEntry, error) {
	args := append([]string{"log", "--grep=WI-", logFormat}, revs...)
	out, err := git.Output(ctx, repo, args...)
	if err != nil {
		return nil, camperrors.Wrapf(err, "scan tagged commits in %s", repo)
	}
	var entries []logEntry
	for _, rec := range strings.Split(out, recordSep) {
		fields := strings.SplitN(strings.TrimLeft(rec, "\n"), fieldSep, 5)
		if len(fields) < 5 || fields[0] == "" {
			continue
		}
		refs := TagRefs(campaignID, fields[3], fields[4])
		if len(refs) == 0 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, fields[1])
		entries = append(entries, logEntry{sha: fields[0], date: date, source: fields[2], refs: refs})
	}
	return entries, nil
}

// TagRefs returns the distinct workitem refs that this camp's tags carry in a
// commit's subject and body lines, which is where squash merges list the
// original subjects.
func TagRefs(campaignID, subject, body string) []string {
	seen := map[string]bool{}
	var refs []string
	add := func(line string) {
		tag := git.ParseTag(strings.TrimLeft(strings.TrimSpace(line), "*-+ \t"))
		if !git.TagFromCampaign(tag, campaignID) {
			return
		}
		ref := tag.WorkitemRef
		if ref != "" && !seen[ref] {
			seen[ref] = true
			refs = append(refs, ref)
		}
	}
	add(subject)
	for _, line := range strings.Split(body, "\n") {
		add(line)
	}
	return refs
}

func readWorktrees(ctx context.Context, root, repo, defaultRef string, unmerged map[string]bool) (map[string]WorktreeTip, error) {
	entries, err := worktree.NewGitWorktree(repo).List(ctx)
	if err != nil {
		return nil, camperrors.Wrapf(err, "list worktrees in %s", repo)
	}
	out := map[string]WorktreeTip{}
	for _, e := range entries {
		if e.IsBare || e.Prunable != "" || e.Commit == "" {
			continue
		}
		tip := WorktreeTip{Head: e.Commit}
		if !e.IsDetached {
			tip.Branch = e.Branch
			tip.MergedIntoDefault = !unmerged[e.Branch]
		} else if tip.MergedIntoDefault, err = git.IsAncestor(ctx, repo, e.Commit, defaultRef); err != nil {
			return nil, err
		}
		out[WorktreeKey(root, e.Path)] = tip
	}
	return out, nil
}

// unmergedRefs names the local branches and origin's remote-tracking refs
// holding commits that are not on the default ref: "b" and "origin/b".
func unmergedRefs(ctx context.Context, repo, defaultRef string) (map[string]bool, error) {
	out, err := git.Output(ctx, repo, "for-each-ref", "--no-merged="+defaultRef, "--format=%(refname)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, camperrors.Wrapf(err, "list branches not merged into %s", defaultRef)
	}
	unmerged := map[string]bool{}
	for _, ref := range strings.Split(out, "\n") {
		ref = strings.TrimSpace(ref)
		if ref == "" || ref == "refs/remotes/origin/HEAD" {
			continue
		}
		unmerged[strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/")] = true
	}
	return unmerged, nil
}
