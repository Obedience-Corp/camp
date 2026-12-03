package landed

import (
	"errors"
	"strings"
	"testing"
	"time"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

const (
	testRef     = "WI-c698b0"
	sdkRepo     = "projects/pi-go-sdk"
	obeyRepo    = "projects/obey"
	obeyWT      = "projects/worktrees/obey/pi-provider"
	obeyWTOther = "projects/worktrees/obey/pi-followup"
)

var (
	day1 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	day2 = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	day3 = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
)

func aliases() map[string]bool {
	return map[string]bool{testRef: true, "design-pi-go-sdk": true, "pi-go-sdk": true}
}

func projectLink(id, path string, role links.Role) links.Link {
	return links.Link{ID: id, Scope: links.LinkScope{Kind: links.ScopeProject, Path: path}, Role: role}
}

func worktreeLink(id, path string, merged *links.LinkMerge) links.Link {
	return links.Link{ID: id, Scope: links.LinkScope{Kind: links.ScopeWorktree, Path: path, Project: obeyRepo}, Role: links.RolePrimary, Merged: merged}
}

func landedFacts(sha string, at time.Time, n int) RepoFacts {
	return RepoFacts{DefaultRef: "origin/main", Landed: map[string]LandedRef{testRef: {SHA: sha, Date: at, Count: n}}}
}

func emptyFacts() RepoFacts {
	return RepoFacts{DefaultRef: "origin/main"}
}

func withWorktree(f RepoFacts, tip WorktreeTip) RepoFacts {
	f.Worktrees = map[string]WorktreeTip{obeyWT: tip}
	return f
}

func withUnlanded(f RepoFacts, branch string) RepoFacts {
	f.Unlanded = map[string][]string{testRef: {branch}}
	return f
}

func withUnmerged(f RepoFacts, refs ...string) RepoFacts {
	f.Unmerged = map[string]bool{}
	for _, r := range refs {
		f.Unmerged[r] = true
	}
	return f
}

func TestClassify(t *testing.T) {
	merged := &links.LinkMerge{At: day3, Branch: "pi-provider", Via: links.MergeViaPrune}
	tests := []struct {
		name         string
		links        []links.Link
		facts        map[string]RepoFacts
		existing     map[string]bool
		residue      map[string]bool
		want         VerdictState
		wantStates   []ScopeState
		wantReason   string
		wantEvidence string
	}{
		{
			name:  "no links is unlinked",
			links: nil,
			want:  VerdictUnlinked,
		},
		{
			name:  "related project link neither holds nor settles",
			links: []links.Link{projectLink("l1", sdkRepo, links.RoleRelated)},
			facts: map[string]RepoFacts{sdkRepo: landedFacts("aaa", day1, 3)},
			want:  VerdictUnlinked,
		},
		{
			name:  "non-repository primary link is ignored",
			links: []links.Link{{ID: "l1", Scope: links.LinkScope{Kind: links.ScopeFestival, Path: "festivals/active/x"}, Role: links.RolePrimary}},
			want:  VerdictUnlinked,
		},
		{
			name:         "project link with landed tags settles",
			links:        []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)},
			facts:        map[string]RepoFacts{sdkRepo: landedFacts("aaa", day1, 3)},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "3 WI-c698b0 commits on origin/main",
			wantEvidence: "aaa+3",
		},
		{
			name:  "project link with an unlanded branch is open even when tags landed",
			links: []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)},
			facts: map[string]RepoFacts{sdkRepo: func() RepoFacts {
				f := landedFacts("aaa", day1, 3)
				f.Unlanded = map[string][]string{testRef: {"feat/more"}}
				return f
			}()},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch feat/more has unmerged WI-c698b0 commits",
		},
		{
			name:       "project link with no commits is open",
			links:      []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)},
			facts:      map[string]RepoFacts{sdkRepo: emptyFacts()},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "no WI-c698b0 commits yet",
		},
		{
			name:         "worktree link with a merge fact settles",
			links:        []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:        map[string]RepoFacts{obeyRepo: emptyFacts()},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "branch pi-provider merged 2026-12-03",
			wantEvidence: "merged:l2@2026-12-03T10:00:00Z",
		},
		{
			name:         "live ancestor worktree with the item's tags landed settles on the landed commit",
			links:        []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:        map[string]RepoFacts{obeyRepo: withWorktree(landedFacts("ccc", day2, 2), WorktreeTip{Branch: "pi-provider", Head: "bbb", MergedIntoDefault: true})},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "branch pi-provider merged into origin/main; 2 WI-c698b0 commits",
			wantEvidence: "ccc+2",
		},
		{
			name:       "live ancestor worktree without the item's tags is open",
			links:      []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:      map[string]RepoFacts{obeyRepo: withWorktree(emptyFacts(), WorktreeTip{Branch: "pi-provider", Head: "bbb", MergedIntoDefault: true})},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "no WI-c698b0 commits yet",
		},
		{
			name:       "a live worktree outranks a merge fact",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withWorktree(emptyFacts(), WorktreeTip{Branch: "pi-provider", Head: "bbb", MergedIntoDefault: true})},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "no WI-c698b0 commits yet",
		},
		{
			name:       "a live unmerged worktree outranks a merge fact",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withWorktree(landedFacts("ccc", day2, 1), WorktreeTip{Branch: "pi-provider", Head: "bbb"})},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch pi-provider not merged",
		},
		{
			name:  "unlanded commits beat an ancestor tip",
			links: []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts: map[string]RepoFacts{obeyRepo: withUnlanded(withWorktree(landedFacts("ccc", day2, 1),
				WorktreeTip{Branch: "pi-provider", Head: "bbb", MergedIntoDefault: true}), "origin/pi-more")},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch origin/pi-more has unmerged WI-c698b0 commits",
		},
		{
			name:       "removed worktree with unlanded commits is open even with a merge fact",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withUnlanded(emptyFacts(), "pi-more")},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch pi-more has unmerged WI-c698b0 commits",
		},
		{
			name:  "live unmerged worktree is open",
			links: []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts: map[string]RepoFacts{obeyRepo: {DefaultRef: "origin/main", Worktrees: map[string]WorktreeTip{
				obeyWT: {Branch: "pi-provider", Head: "bbb"},
			}}},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch pi-provider not merged",
		},
		{
			name:         "removed worktree with landed tags settles",
			links:        []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:        map[string]RepoFacts{obeyRepo: landedFacts("ccc", day2, 1)},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "worktree removed; 1 WI-c698b0 commit on origin/main",
			wantEvidence: "ccc+1",
		},
		{
			name:       "removed worktree with nothing is unknown",
			links:      []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:      map[string]RepoFacts{obeyRepo: emptyFacts()},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "worktree removed with no recorded merge",
		},
		{
			name:       "directory that git does not list is unknown",
			links:      []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:      map[string]RepoFacts{obeyRepo: emptyFacts()},
			existing:   map[string]bool{obeyWT: true},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "directory is not a checkout of projects/obey",
		},
		{
			name:       "a directory that is not a checkout does not settle on landed tags",
			links:      []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:      map[string]RepoFacts{obeyRepo: landedFacts("ccc", day2, 1)},
			existing:   map[string]bool{obeyWT: true},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "directory is not a checkout of projects/obey",
		},
		{
			name:         "a directory that is not a checkout settles on a merge fact",
			links:        []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:        map[string]RepoFacts{obeyRepo: landedFacts("ccc", day2, 1)},
			existing:     map[string]bool{obeyWT: true},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "branch pi-provider merged 2026-12-03",
			wantEvidence: "merged:l2@2026-12-03T10:00:00Z",
		},
		{
			name:       "a directory that is not a checkout with unlanded commits is open despite a fact",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withUnlanded(emptyFacts(), "pi-more")},
			existing:   map[string]bool{obeyWT: true},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch pi-more has unmerged WI-c698b0 commits",
		},
		{
			name:       "a fact whose branch gained untagged commits is open",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withUnmerged(emptyFacts(), "pi-provider")},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch pi-provider has unmerged commits",
		},
		{
			name:       "a fact whose branch is still unmerged on origin is open",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: withUnmerged(emptyFacts(), "origin/pi-provider")},
			existing:   map[string]bool{obeyWT: true},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen},
			wantReason: "branch origin/pi-provider has unmerged commits",
		},
		{
			name:         "another branch's unmerged commits do not reopen a fact",
			links:        []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:        map[string]RepoFacts{obeyRepo: withUnmerged(emptyFacts(), "pi-provider-old")},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantEvidence: "merged:l2@2026-12-03T10:00:00Z",
		},
		{
			name:         "a removed worktree's leftover directory reads as removed and settles on landed tags",
			links:        []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:        map[string]RepoFacts{obeyRepo: landedFacts("ccc", day2, 1)},
			existing:     map[string]bool{obeyWT: true},
			residue:      map[string]bool{obeyWT: true},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled},
			wantReason:   "worktree removed; 1 WI-c698b0 commit on origin/main",
			wantEvidence: "ccc+1",
		},
		{
			name:       "a removed worktree's leftover directory with nothing landed is unknown as removed",
			links:      []links.Link{worktreeLink("l2", obeyWT, nil)},
			facts:      map[string]RepoFacts{obeyRepo: emptyFacts()},
			existing:   map[string]bool{obeyWT: true},
			residue:    map[string]bool{obeyWT: true},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "worktree removed with no recorded merge",
		},
		{
			name:  "multi-project with one open scope is open",
			links: []links.Link{projectLink("l1", sdkRepo, links.RolePrimary), worktreeLink("l2", obeyWT, nil)},
			facts: map[string]RepoFacts{sdkRepo: landedFacts("aaa", day1, 3), obeyRepo: {DefaultRef: "origin/main", Worktrees: map[string]WorktreeTip{
				obeyWT: {Branch: "pi-provider", Head: "bbb"},
			}}},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeSettled, ScopeOpen},
		},
		{
			name:         "multi-project with both settled keys on every scope's evidence",
			links:        []links.Link{projectLink("l1", sdkRepo, links.RolePrimary), worktreeLink("l2", obeyWT, merged)},
			facts:        map[string]RepoFacts{sdkRepo: landedFacts("aaa", day1, 3), obeyRepo: emptyFacts()},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled, ScopeSettled},
			wantEvidence: "aaa+3,merged:l2@2026-12-03T10:00:00Z",
		},
		{
			name:         "an older merge fact stays in the key beside a newer landed SHA",
			links:        []links.Link{projectLink("l1", sdkRepo, links.RolePrimary), worktreeLink("l2", obeyWT, &links.LinkMerge{At: day1, Branch: "pi-provider"})},
			facts:        map[string]RepoFacts{sdkRepo: landedFacts("ddd", day3, 4), obeyRepo: emptyFacts()},
			want:         VerdictSettled,
			wantEvidence: "ddd+4,merged:l2@2026-12-01T10:00:00Z",
		},
		{
			name:       "repo fact error makes a merged scope unknown, never settled",
			links:      []links.Link{worktreeLink("l2", obeyWT, merged)},
			facts:      map[string]RepoFacts{obeyRepo: {Err: errors.New("git log timed out")}},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "git log timed out",
		},
		{
			name:       "unread repository is unknown",
			links:      []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)},
			want:       VerdictUnknown,
			wantStates: []ScopeState{ScopeUnknown},
			wantReason: "repository projects/pi-go-sdk was not read",
		},
		{
			name:  "open beats unknown",
			links: []links.Link{projectLink("l1", sdkRepo, links.RolePrimary), worktreeLink("l2", obeyWT, nil)},
			facts: map[string]RepoFacts{sdkRepo: emptyFacts(), obeyRepo: emptyFacts()},
			want:  VerdictOpen,
		},
		{
			name:         "project link defers to the item's worktree in the same repository",
			links:        []links.Link{projectLink("l1", obeyRepo, links.RolePrimary), worktreeLink("l2", obeyWT, merged)},
			facts:        map[string]RepoFacts{obeyRepo: emptyFacts()},
			want:         VerdictSettled,
			wantStates:   []ScopeState{ScopeSettled, ScopeSettled},
			wantEvidence: "merged:l2@2026-12-03T10:00:00Z",
		},
		{
			name: "project link takes the worst of its worktrees",
			links: []links.Link{projectLink("l1", obeyRepo, links.RolePrimary), worktreeLink("l2", obeyWT, merged),
				worktreeLink("l3", obeyWTOther, nil)},
			facts: map[string]RepoFacts{obeyRepo: {DefaultRef: "origin/main", Worktrees: map[string]WorktreeTip{
				obeyWTOther: {Branch: "pi-followup", Head: "eee"},
			}}},
			want:       VerdictOpen,
			wantStates: []ScopeState{ScopeOpen, ScopeSettled, ScopeOpen},
			wantReason: "via projects/worktrees/obey/pi-followup: branch pi-followup not merged",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Classify(Input{Aliases: aliases(), Links: tt.links, Facts: tt.facts, ExistingDirs: tt.existing, WorktreeResidue: tt.residue})
			if v.State != tt.want {
				t.Fatalf("verdict = %s, want %s (scopes %+v)", v.State, tt.want, v.Scopes)
			}
			if tt.wantStates != nil {
				if len(v.Scopes) != len(tt.wantStates) {
					t.Fatalf("got %d scopes, want %d", len(v.Scopes), len(tt.wantStates))
				}
				for i, s := range v.Scopes {
					if s.State != tt.wantStates[i] {
						t.Errorf("scope %d (%s) = %s (%s), want %s", i, s.Link.ID, s.State, s.Reason, tt.wantStates[i])
					}
				}
			}
			if tt.wantReason != "" && !anyReason(v, tt.wantReason) {
				t.Errorf("no scope reason %q in %+v", tt.wantReason, v.Scopes)
			}
			if v.Evidence != tt.wantEvidence {
				t.Errorf("evidence = %q, want %q", v.Evidence, tt.wantEvidence)
			}
		})
	}
}

func TestClassify_UnsettledScopesCarryNoEvidence(t *testing.T) {
	v := Classify(Input{
		Aliases: aliases(),
		Links:   []links.Link{projectLink("l1", sdkRepo, links.RolePrimary), worktreeLink("l2", obeyWT, nil)},
		Facts:   map[string]RepoFacts{sdkRepo: landedFacts("aaa", day1, 1), obeyRepo: emptyFacts()},
	})
	if v.Evidence != "" {
		t.Fatalf("an unsettled verdict must carry no evidence, got %q", v.Evidence)
	}
	for _, s := range v.ScopesIn(ScopeUnknown) {
		if s.Evidence.Key != "" {
			t.Errorf("unknown scope %s carries evidence %q", s.Link.ID, s.Evidence.Key)
		}
	}
	if !v.HasSettled() {
		t.Error("the landed project scope should be reported as settled")
	}
}

func TestRepoFor(t *testing.T) {
	tests := []struct {
		scope links.LinkScope
		want  string
	}{
		{links.LinkScope{Kind: links.ScopeProject, Path: "projects/camp/internal"}, "projects/camp"},
		{links.LinkScope{Kind: links.ScopeWorktree, Path: "projects/worktrees/obey/x"}, "projects/obey"},
		{links.LinkScope{Kind: links.ScopeWorktree, Path: "projects/worktrees/obey/x", Project: "projects/obey-renamed"}, "projects/obey-renamed"},
		{links.LinkScope{Kind: links.ScopeRepo, Path: "vendor/tool/"}, "vendor/tool"},
		{links.LinkScope{Kind: links.ScopeCampaignPath, Path: "workflow/design/x"}, ""},
	}
	for _, tt := range tests {
		if got := RepoFor(links.ScopeLayout{}, tt.scope); got != tt.want {
			t.Errorf("RepoFor(%+v) = %q, want %q", tt.scope, got, tt.want)
		}
	}
}

func anyReason(v Verdict, want string) bool {
	for _, s := range v.Scopes {
		if strings.Contains(s.Reason, want) {
			return true
		}
	}
	return false
}

// Work that lands with an older committer date leaves the newest SHA in
// place; the count still changes the key, so a Skip asks again.
func TestClassify_EvidenceChangesWhenOlderDatedWorkLands(t *testing.T) {
	links := []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)}
	before := Classify(Input{Aliases: aliases(), Links: links, Facts: map[string]RepoFacts{sdkRepo: landedFacts("aaa", day3, 2)}})
	after := Classify(Input{Aliases: aliases(), Links: links, Facts: map[string]RepoFacts{sdkRepo: landedFacts("aaa", day3, 3)}})
	if before.State != VerdictSettled || after.State != VerdictSettled {
		t.Fatalf("verdicts = %s, %s", before.State, after.State)
	}
	if before.Evidence == after.Evidence {
		t.Errorf("evidence %q did not change when a third commit landed", before.Evidence)
	}
}

// New work in one repo, dated before another repo's newest commit, still
// changes the key, so a Skip asks again.
func TestClassify_EvidenceChangesWhenOlderDatedWorkLandsInAnotherRepo(t *testing.T) {
	const repoA, repoB = "projects/a", "projects/b"
	ls := []links.Link{projectLink("la", repoA, links.RolePrimary), projectLink("lb", repoB, links.RolePrimary)}
	dec10 := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	dec5 := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	dec8 := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	before := Classify(Input{Aliases: aliases(), Links: ls, Facts: map[string]RepoFacts{
		repoA: landedFacts("aaa", dec10, 1), repoB: landedFacts("bbb", dec5, 1),
	}})
	after := Classify(Input{Aliases: aliases(), Links: ls, Facts: map[string]RepoFacts{
		repoA: landedFacts("aaa", dec10, 1), repoB: landedFacts("ccc", dec8, 4),
	}})
	if before.State != VerdictSettled || after.State != VerdictSettled {
		t.Fatalf("verdicts = %s, %s", before.State, after.State)
	}
	if before.Evidence == after.Evidence {
		t.Errorf("evidence %q did not change when repo b gained older-dated work", before.Evidence)
	}
}

// Only a directory that is not a checkout is marked as such; any other read
// failure, such as a missing default ref, stays an ordinary unknown.
func TestClassify_OnlyNotCheckoutErrorsAreMarked(t *testing.T) {
	ls := []links.Link{projectLink("l1", sdkRepo, links.RolePrimary)}
	for _, tt := range []struct {
		name string
		err  error
		want bool
	}{
		{"not a checkout", ErrNotCheckout, true},
		{"wrapped not a checkout", camperrors.Wrap(ErrNotCheckout, "read"), true},
		{"no default branch ref", errors.New("no default branch ref"), false},
		{"timeout", errors.New("git read timed out after 5s"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := Classify(Input{Aliases: aliases(), Links: ls, Facts: map[string]RepoFacts{sdkRepo: {Err: tt.err}}})
			if v.State != VerdictUnknown || len(v.Scopes) != 1 {
				t.Fatalf("verdict = %+v", v)
			}
			if got := v.Scopes[0].NotCheckout; got != tt.want {
				t.Errorf("NotCheckout = %v, want %v", got, tt.want)
			}
			if got := v.OnlyNotCheckout(); got != tt.want {
				t.Errorf("OnlyNotCheckout = %v, want %v", got, tt.want)
			}
		})
	}
}
