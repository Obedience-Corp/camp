// Package landed decides from local git facts whether a workitem's
// implementation is on the default branches its primary links name. The
// reader never fetches; a verdict is inference evidence and never promotes.
package landed

import (
	"time"

	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

type ScopeState string

const (
	ScopeSettled ScopeState = "settled"
	ScopeOpen    ScopeState = "open"
	ScopeUnknown ScopeState = "unknown"
)

type VerdictState string

const (
	VerdictUnlinked VerdictState = "unlinked"
	VerdictOpen     VerdictState = "open"
	VerdictUnknown  VerdictState = "unknown"
	VerdictSettled  VerdictState = "settled"
)

type LandedRef struct {
	SHA   string
	Date  time.Time
	Count int
}

type WorktreeTip struct {
	Branch            string
	Head              string
	MergedIntoDefault bool
}

// RepoFacts is one repository read once per run. Err makes every scope in the
// repository unknown.
type RepoFacts struct {
	DefaultRef string
	Landed     map[string]LandedRef
	Unlanded   map[string][]string
	// Worktrees is keyed by campaign-relative path and omits prunable entries.
	Worktrees map[string]WorktreeTip
	// Unmerged names local branches ("b") and origin refs ("origin/b") with
	// commits that are not on DefaultRef.
	Unmerged map[string]bool
	Err      error
}

// Evidence.Key is what decline memory compares: it changes only when new
// proof appears.
type Evidence struct {
	Key string
}

type Scope struct {
	Link     links.Link
	Repo     string
	State    ScopeState
	Reason   string
	Evidence Evidence
	// NotCheckout marks an unknown scope whose repository directory is not a
	// checkout at all, such as an uninitialized submodule.
	NotCheckout bool
}

type Verdict struct {
	State    VerdictState
	Scopes   []Scope
	Evidence string
}

func (v Verdict) ScopesIn(state ScopeState) []Scope {
	var out []Scope
	for _, s := range v.Scopes {
		if s.State == state {
			out = append(out, s)
		}
	}
	return out
}

func (v Verdict) HasSettled() bool {
	return len(v.ScopesIn(ScopeSettled)) > 0
}

// OnlyNotCheckout reports an unknown verdict whose every unknown scope is a
// project directory that is not a checkout: there is nothing to read.
func (v Verdict) OnlyNotCheckout() bool {
	unknown := v.ScopesIn(ScopeUnknown)
	for _, s := range unknown {
		if !s.NotCheckout {
			return false
		}
	}
	return len(unknown) > 0
}

type Input struct {
	Aliases      map[string]bool
	Links        []links.Link
	Facts        map[string]RepoFacts
	ExistingDirs map[string]bool
	// WorktreeResidue names existing directories that are a removed
	// worktree's leftovers; they read as gone, not as a non-checkout.
	WorktreeResidue map[string]bool
	// WorktreeKeys maps a symlinked link path to its real path's key in
	// RepoFacts.Worktrees; other paths are their own key.
	WorktreeKeys map[string]string
	Layout       links.ScopeLayout
}
