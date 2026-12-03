package landed

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

// Classify is pure: every input is already read.
func Classify(in Input) Verdict {
	primary := repoPrimaryLinks(in.Links, in.Layout)
	if len(primary) == 0 {
		return Verdict{State: VerdictUnlinked}
	}
	scopes := make([]Scope, len(primary))
	for i, l := range primary {
		if l.Scope.Kind == links.ScopeWorktree {
			scopes[i] = classifyWorktree(in, l)
		}
	}
	for i, l := range primary {
		if l.Scope.Kind != links.ScopeWorktree {
			scopes[i] = classifyProject(in, l, scopes)
		}
	}
	return verdictFrom(scopes)
}

// RepoFor names the repository a scope's commits live in, or "" when the scope
// is not a repository.
func RepoFor(layout links.ScopeLayout, scope links.LinkScope) string {
	switch scope.Kind {
	case links.ScopeProject, links.ScopeWorktree:
		return scope.ProjectFor(layout)
	case links.ScopeRepo:
		if scope.Project != "" {
			return scope.Project
		}
		return CleanPath(scope.Path)
	}
	return ""
}

// CleanPath is the slash-form key used for scope paths and worktree paths.
func CleanPath(p string) string {
	if p == "" {
		return ""
	}
	return strings.TrimSuffix(filepath.ToSlash(filepath.Clean(filepath.FromSlash(p))), "/")
}

func repoPrimaryLinks(all []links.Link, layout links.ScopeLayout) []links.Link {
	var out []links.Link
	for _, l := range all {
		if l.Role == links.RolePrimary && RepoFor(layout, l.Scope) != "" {
			out = append(out, l)
		}
	}
	return out
}

func repoFacts(in Input, repo string) (RepoFacts, string, bool) {
	facts, ok := in.Facts[repo]
	if !ok {
		return RepoFacts{}, "repository " + repo + " was not read", false
	}
	if facts.Err != nil {
		return facts, facts.Err.Error(), false
	}
	return facts, "", true
}

// classifyWorktree proves own work by evidence: a live checkout at the link
// path is judged by its tip and the item's tagged commits, and a recorded
// merge fact counts only once git no longer lists that checkout. A directory
// that is not a checkout settles only on a fact: its tags prove nothing about
// that directory. A removed worktree's leftovers read as gone.
func classifyWorktree(in Input, l links.Link) Scope {
	repo := RepoFor(in.Layout, l.Scope)
	s := Scope{Link: l, Repo: repo}
	facts, why, ok := repoFacts(in, repo)
	if !ok {
		s.NotCheckout = errors.Is(facts.Err, ErrNotCheckout)
		return withState(s, ScopeUnknown, why)
	}
	path := CleanPath(l.Scope.Path)
	key := path
	if k := in.WorktreeKeys[path]; k != "" {
		key = k
	}
	if tip, live := facts.Worktrees[key]; live {
		return classifyLiveWorktree(in, s, facts, tip)
	}
	if ref, branches, found := matchUnlanded(in.Aliases, facts.Unlanded); found {
		return withState(s, ScopeOpen, unlandedReason(branches, ref))
	}
	if m := l.Merged; m != nil {
		return classifyMergeFact(s, facts, l.ID, *m)
	}
	if in.ExistingDirs[path] && !in.WorktreeResidue[path] {
		return withState(s, ScopeUnknown, "directory is not a checkout of "+repo)
	}
	if ref, landed, found := matchLanded(in.Aliases, facts.Landed); found {
		s.Evidence = landedEvidence(landed)
		return withState(s, ScopeSettled, fmt.Sprintf("worktree removed; %s on %s", commitCount(landed.Count, ref), facts.DefaultRef))
	}
	return withState(s, ScopeUnknown, "worktree removed with no recorded merge")
}

// classifyMergeFact settles on a recorded merge unless the fact's branch,
// locally or on origin, still holds commits off the default ref: work added
// after the fact was recorded.
func classifyMergeFact(s Scope, facts RepoFacts, linkID string, m links.LinkMerge) Scope {
	for _, b := range []string{m.Branch, "origin/" + m.Branch} {
		if m.Branch != "" && facts.Unmerged[b] {
			return withState(s, ScopeOpen, fmt.Sprintf("branch %s has unmerged commits", b))
		}
	}
	s.Evidence = Evidence{Key: "merged:" + linkID + "@" + m.At.UTC().Format(time.RFC3339)}
	return withState(s, ScopeSettled, fmt.Sprintf("branch %s merged %s", m.Branch, m.At.UTC().Format("2006-01-02")))
}

// classifyLiveWorktree: an unmerged tip is open; a tip on the default branch
// is settled only when the item's tagged commits landed and none are still
// unmerged elsewhere, since an ancestor tip alone may be a branch with no work.
func classifyLiveWorktree(in Input, s Scope, facts RepoFacts, tip WorktreeTip) Scope {
	label := tip.Branch
	if label == "" {
		label = "detached HEAD"
	}
	if !tip.MergedIntoDefault {
		return withState(s, ScopeOpen, fmt.Sprintf("branch %s not merged", label))
	}
	if ref, branches, found := matchUnlanded(in.Aliases, facts.Unlanded); found {
		return withState(s, ScopeOpen, unlandedReason(branches, ref))
	}
	if ref, landed, found := matchLanded(in.Aliases, facts.Landed); found {
		s.Evidence = landedEvidence(landed)
		return withState(s, ScopeSettled, fmt.Sprintf("branch %s merged into %s; %s", label, facts.DefaultRef, commitCount(landed.Count, ref)))
	}
	return withState(s, ScopeOpen, "no "+aliasLabel(in.Aliases)+" commits yet")
}

// classifyProject defers to the item's worktree links in the same repository:
// the work a project link names is carried by those checkouts.
func classifyProject(in Input, l links.Link, scopes []Scope) Scope {
	repo := RepoFor(in.Layout, l.Scope)
	s := Scope{Link: l, Repo: repo}
	facts, why, ok := repoFacts(in, repo)
	if !ok {
		s.NotCheckout = errors.Is(facts.Err, ErrNotCheckout)
		return withState(s, ScopeUnknown, why)
	}
	if ref, branches, found := matchUnlanded(in.Aliases, facts.Unlanded); found {
		return withState(s, ScopeOpen, unlandedReason(branches, ref))
	}
	if sib, found := worstSibling(scopes, repo); found {
		s.Evidence = sib.Evidence
		return withState(s, sib.State, "via "+sib.Link.Scope.Path+": "+sib.Reason)
	}
	if ref, landed, found := matchLanded(in.Aliases, facts.Landed); found {
		s.Evidence = landedEvidence(landed)
		return withState(s, ScopeSettled, fmt.Sprintf("%s on %s", commitCount(landed.Count, ref), facts.DefaultRef))
	}
	return withState(s, ScopeOpen, "no "+aliasLabel(in.Aliases)+" commits yet")
}

func worstSibling(scopes []Scope, repo string) (Scope, bool) {
	var worst Scope
	found := false
	for _, s := range scopes {
		if s.Link.Scope.Kind != links.ScopeWorktree || s.Repo != repo {
			continue
		}
		if !found || stateRank(s.State) > stateRank(worst.State) {
			worst, found = s, true
		}
	}
	return worst, found
}

func stateRank(s ScopeState) int {
	switch s {
	case ScopeOpen:
		return 2
	case ScopeUnknown:
		return 1
	}
	return 0
}

func withState(s Scope, state ScopeState, reason string) Scope {
	s.State, s.Reason = state, reason
	if state != ScopeSettled {
		s.Evidence = Evidence{}
	}
	return s
}

func verdictFrom(scopes []Scope) Verdict {
	v := Verdict{Scopes: scopes, State: VerdictSettled}
	for _, s := range scopes {
		switch {
		case s.State == ScopeOpen:
			v.State = VerdictOpen
		case s.State == ScopeUnknown && v.State != VerdictOpen:
			v.State = VerdictUnknown
		}
	}
	if v.State == VerdictSettled {
		v.Evidence = evidenceKey(scopes)
	}
	return v
}

// evidenceKey joins every settled scope's key, so new work in any one repo
// changes it, whatever that work's committer date.
func evidenceKey(scopes []Scope) string {
	seen := map[string]bool{}
	var keys []string
	for _, s := range scopes {
		if k := s.Evidence.Key; k != "" && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

// landedEvidence keys on the newest SHA and the commit count, so work that
// lands with an older committer date still changes the key and re-asks.
func landedEvidence(l LandedRef) Evidence {
	return Evidence{Key: fmt.Sprintf("%s+%d", l.SHA, l.Count)}
}

func matchLanded(aliases map[string]bool, landed map[string]LandedRef) (string, LandedRef, bool) {
	var out LandedRef
	var ref string
	for _, a := range sortedAliases(aliases) {
		l, ok := landed[a]
		if !ok {
			continue
		}
		if ref == "" {
			ref = a
		}
		out.Count += l.Count
		if l.Date.After(out.Date) || out.SHA == "" {
			out.SHA, out.Date = l.SHA, l.Date
		}
	}
	return ref, out, ref != ""
}

func matchUnlanded(aliases map[string]bool, unlanded map[string][]string) (string, []string, bool) {
	seen := map[string]bool{}
	var ref string
	var branches []string
	for _, a := range sortedAliases(aliases) {
		for _, b := range unlanded[a] {
			if ref == "" {
				ref = a
			}
			if !seen[b] {
				seen[b] = true
				branches = append(branches, b)
			}
		}
	}
	sort.Strings(branches)
	return ref, branches, ref != ""
}

func unlandedReason(branches []string, ref string) string {
	if len(branches) == 1 {
		return fmt.Sprintf("branch %s has unmerged %s commits", branches[0], ref)
	}
	return fmt.Sprintf("branches %s have unmerged %s commits", strings.Join(branches, ", "), ref)
}

func commitCount(n int, ref string) string {
	if n == 1 {
		return "1 " + ref + " commit"
	}
	return fmt.Sprintf("%d %s commits", n, ref)
}

// aliasLabel prefers the WI- ref, the only alias commit tags carry.
func aliasLabel(aliases map[string]bool) string {
	sorted := sortedAliases(aliases)
	for _, a := range sorted {
		if strings.HasPrefix(a, "WI-") {
			return a
		}
	}
	if len(sorted) > 0 {
		return sorted[0]
	}
	return "workitem"
}

func sortedAliases(aliases map[string]bool) []string {
	out := make([]string, 0, len(aliases))
	for a, ok := range aliases {
		if ok && a != "" {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}
