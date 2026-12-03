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

// GitReader reads already-fetched local refs only.
type GitReader struct {
	Root string
}

const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
	logFormat = "--format=%H%x1f%cI%x1f%S%x1f%s%x1f%b%x1e"
)

func (r GitReader) Read(ctx context.Context, repo string) (RepoFacts, error) {
	abs := filepath.Join(r.Root, filepath.FromSlash(repo))
	defaultRef, err := git.LocalDefaultRef(ctx, abs)
	if err != nil {
		return RepoFacts{}, err
	}
	facts := RepoFacts{DefaultRef: defaultRef}
	if facts.Landed, err = readLanded(ctx, abs, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	if facts.Unlanded, err = readUnlanded(ctx, abs, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	if facts.Worktrees, err = readWorktrees(ctx, r.Root, abs, defaultRef); err != nil {
		return RepoFacts{}, err
	}
	return facts, nil
}

type logEntry struct {
	sha    string
	date   time.Time
	source string
	refs   []string
}

func readLanded(ctx context.Context, repo, defaultRef string) (map[string]LandedRef, error) {
	entries, err := taggedLog(ctx, repo, defaultRef)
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

func readUnlanded(ctx context.Context, repo, defaultRef string) (map[string][]string, error) {
	entries, err := taggedLog(ctx, repo, "--source", "--branches", "--not", defaultRef)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	seen := map[string]bool{}
	for _, e := range entries {
		branch := strings.TrimPrefix(e.source, "refs/heads/")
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
func taggedLog(ctx context.Context, repo string, revs ...string) ([]logEntry, error) {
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
		refs := TagRefs(fields[3], fields[4])
		if len(refs) == 0 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, fields[1])
		entries = append(entries, logEntry{sha: fields[0], date: date, source: fields[2], refs: refs})
	}
	return entries, nil
}

// TagRefs returns the distinct workitem refs carried by a commit's subject and
// by body lines, which is where squash merges list the original subjects.
func TagRefs(subject, body string) []string {
	seen := map[string]bool{}
	var refs []string
	add := func(line string) {
		ref := git.ParseTag(strings.TrimLeft(strings.TrimSpace(line), "*-+ \t")).WorkitemRef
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

func readWorktrees(ctx context.Context, root, repo, defaultRef string) (map[string]WorktreeTip, error) {
	entries, err := worktree.NewGitWorktree(repo).List(ctx)
	if err != nil {
		return nil, camperrors.Wrapf(err, "list worktrees in %s", repo)
	}
	merged, err := mergedBranches(ctx, repo, defaultRef)
	if err != nil {
		return nil, err
	}
	out := map[string]WorktreeTip{}
	for _, e := range entries {
		if e.IsBare || e.Prunable != "" || e.Commit == "" {
			continue
		}
		tip := WorktreeTip{Head: e.Commit}
		if !e.IsDetached {
			tip.Branch = e.Branch
			tip.MergedIntoDefault = merged[e.Branch]
		} else if tip.MergedIntoDefault, err = git.IsAncestor(ctx, repo, e.Commit, defaultRef); err != nil {
			return nil, err
		}
		if tip.MergedIntoDefault {
			if err := describeMergedTip(ctx, repo, &tip); err != nil {
				return nil, err
			}
		}
		out[campaignRel(root, e.Path)] = tip
	}
	return out, nil
}

func mergedBranches(ctx context.Context, repo, defaultRef string) (map[string]bool, error) {
	out, err := git.Output(ctx, repo, "for-each-ref", "--merged="+defaultRef, "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return nil, camperrors.Wrapf(err, "list branches merged into %s", defaultRef)
	}
	merged := map[string]bool{}
	for _, b := range strings.Split(out, "\n") {
		if b = strings.TrimSpace(b); b != "" {
			merged[b] = true
		}
	}
	return merged, nil
}

// describeMergedTip dates the tip and marks a branch that never moved from
// where it was created: its tip is an ancestor only because no work exists.
func describeMergedTip(ctx context.Context, repo string, tip *WorktreeTip) error {
	date, err := git.Output(ctx, repo, "log", "-1", "--format=%cI", tip.Head)
	if err != nil {
		return camperrors.Wrapf(err, "read commit date of %s", tip.Head)
	}
	tip.Date, _ = time.Parse(time.RFC3339, date)
	if tip.Branch == "" {
		return nil
	}
	reflog, err := git.Output(ctx, repo, "reflog", "show", "--format=%H", "refs/heads/"+tip.Branch, "--")
	if err != nil || reflog == "" {
		return ctx.Err()
	}
	tip.Unstarted = allEqual(strings.Split(reflog, "\n"), tip.Head)
	return nil
}

func allEqual(lines []string, want string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) != want {
			return false
		}
	}
	return true
}

func campaignRel(root, abs string) string {
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	if rel, err := filepath.Rel(root, abs); err == nil && !strings.HasPrefix(rel, "..") {
		return CleanPath(rel)
	}
	return CleanPath(abs)
}
