package fresh

import (
	"testing"
	"time"

	"github.com/Obedience-Corp/camp/internal/prune"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

func wtLink(id, path string) links.Link {
	return links.Link{ID: id, WorkitemID: "design-" + id, Scope: links.LinkScope{Kind: links.ScopeWorktree, Path: path}, Role: links.RolePrimary}
}

func matchedIDs(ms []prunedLinkMerge) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		out[m.link.ID] = m.branch
	}
	return out
}

func TestCanonicalPrunedBranch(t *testing.T) {
	tests := []struct{ in, want string }{
		{"feat/foo", "feat/foo"},
		{"origin/feat/foo", "feat/foo"},
		{"refs/heads/feat/foo", "feat/foo"},
		{"  origin/fix/bar  ", "fix/bar"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := canonicalPrunedBranch(tc.in); got != tc.want {
			t.Errorf("canonicalPrunedBranch(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWorktreeScopePath(t *testing.T) {
	root := "/campaigns/demo"
	if got := worktreeScopePath(root, root+"/projects/worktrees/camp/ledger"); got != "projects/worktrees/camp/ledger" {
		t.Errorf("worktreeScopePath = %q", got)
	}
}

func TestMatchPrunedBranchLinks(t *testing.T) {
	all := []links.Link{
		wtLink("ledger", "projects/worktrees/camp/campaign-ledger"),
		wtLink("foo", "projects/worktrees/camp/foo"),
		wtLink("foo-elsewhere", "projects/worktrees/obey/foo"),
		{ID: "repo-foo", Scope: links.LinkScope{Kind: links.ScopeRepo, Path: "projects/worktrees/camp/foo"}},
		wtLink("shared-a", "projects/worktrees/camp/shared"),
		wtLink("shared-b", "projects/worktrees/camp/shared"),
	}
	tests := []struct {
		name        string
		pruned      []string
		branchPaths map[string]string
		listFailed  bool
		want        map[string]string
	}{
		{
			name:        "prefixed branch maps through the pre-prune worktree list",
			pruned:      []string{"feat/campaign-ledger"},
			branchPaths: map[string]string{"feat/campaign-ledger": "projects/worktrees/camp/campaign-ledger"},
			want:        map[string]string{"ledger": "feat/campaign-ledger"},
		},
		{
			name:   "prefixed branch is never guessed from a directory name",
			pruned: []string{"feat/campaign-ledger"},
			want:   map[string]string{},
		},
		{
			name:        "a recorded path with no link does not fall back to a basename",
			pruned:      []string{"foo"},
			branchPaths: map[string]string{"foo": "projects/worktrees/camp/other"},
			want:        map[string]string{},
		},
		{
			name:   "basename fallback stays inside the pruned project and ignores non-worktree rows",
			pruned: []string{"foo"},
			want:   map[string]string{"foo": "foo"},
		},
		{
			name:       "an unreadable branch map disables the basename fallback",
			pruned:     []string{"foo"},
			listFailed: true,
			want:       map[string]string{},
		},
		{
			name:        "origin and local deletions of one branch record once",
			pruned:      []string{"origin/feat/campaign-ledger", "feat/campaign-ledger"},
			branchPaths: map[string]string{"feat/campaign-ledger": "projects/worktrees/camp/campaign-ledger"},
			want:        map[string]string{"ledger": "feat/campaign-ledger"},
		},
		{
			name:        "every link row at the path gets the fact",
			pruned:      []string{"shared"},
			branchPaths: map[string]string{"shared": "projects/worktrees/camp/shared"},
			want:        map[string]string{"shared-a": "shared", "shared-b": "shared"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchedIDs(matchPrunedBranchLinks(all, links.ScopeLayout{}, "projects/camp", tt.pruned, tt.branchPaths, tt.listFailed))
			if len(got) != len(tt.want) {
				t.Fatalf("matched %v, want %v", got, tt.want)
			}
			for id, branch := range tt.want {
				if got[id] != branch {
					t.Errorf("link %s branch = %q, want %q (all %v)", id, got[id], branch, got)
				}
			}
		})
	}
}

func TestApplyMergeFacts_WritesOnceAndNeverRewrites(t *testing.T) {
	earlier := &links.LinkMerge{At: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Branch: "old", Via: links.MergeViaPrune}
	reg := &links.Links{Links: []links.Link{wtLink("a", "projects/worktrees/camp/a"), wtLink("b", "projects/worktrees/camp/b")}}
	reg.Links[1].Merged = earlier
	fact := links.LinkMerge{At: time.Date(2026, 12, 4, 17, 2, 11, 0, time.UTC), DefaultRef: "origin/main", Via: links.MergeViaPrune}
	pending := []prunedLinkMerge{{link: reg.Links[0], branch: "a"}, {link: reg.Links[1], branch: "b"}, {link: wtLink("gone", "x"), branch: "gone"}}

	written := applyMergeFacts(reg, pending, fact)
	if len(written) != 1 || written[0].link.ID != "a" {
		t.Fatalf("written = %+v, want only link a", written)
	}
	if m := reg.Links[0].Merged; m == nil || m.Branch != "a" || m.DefaultRef != "origin/main" || !m.At.Equal(fact.At) {
		t.Errorf("link a fact = %+v", m)
	}
	if reg.Links[1].Merged != earlier {
		t.Error("an existing fact must not be rewritten")
	}
	if again := applyMergeFacts(reg, pending, fact); len(again) != 0 {
		t.Errorf("second apply wrote %d facts, want none", len(again))
	}
}

func TestUnrecordedMerges_SkipsRowsWithAFact(t *testing.T) {
	done := wtLink("done", "p")
	done.Merged = &links.LinkMerge{Branch: "done"}
	got := unrecordedMerges([]prunedLinkMerge{{link: done}, {link: wtLink("new", "q")}})
	if len(got) != 1 || got[0].link.ID != "new" {
		t.Errorf("unrecorded = %+v", got)
	}
}

func TestMergeFactsCommitTitle(t *testing.T) {
	one := []prunedLinkMerge{{link: wtLink("a", "p"), branch: "pi-provider"}}
	if got := mergeFactsCommitTitle(one, "WI-c698b0"); got != "Record merged branch pi-provider for WI-c698b0" {
		t.Errorf("title = %q", got)
	}
	if got := mergeFactsCommitTitle(one, ""); got != "Record merged branch pi-provider for design-a" {
		t.Errorf("title without ref = %q", got)
	}
	two := append(one, prunedLinkMerge{link: wtLink("b", "q"), branch: "other"})
	if got := mergeFactsCommitTitle(two, ""); got != "Record merged branches pi-provider, other" {
		t.Errorf("multi title = %q", got)
	}
	if sameWorkitem(two) {
		t.Error("links of two workitems must not share one workitem tag")
	}
}

func TestProveMerges_AncestryAloneProvesNothing(t *testing.T) {
	refs := map[string]landed.LandedRef{"WI-aaaaaa": {SHA: "abc", Count: 2}}
	refOf := func(l links.Link) string {
		return map[string]string{"landed": "WI-aaaaaa", "empty": "WI-bbbbbb"}[l.ID]
	}
	pending := []prunedLinkMerge{
		{link: wtLink("squashed", "p1"), branch: "squashed"},
		{link: wtLink("landed", "p2"), branch: "tagged"},
		{link: wtLink("empty", "p3"), branch: "never-committed"},
		{link: wtLink("unmarked", "p4"), branch: "unmarked"},
	}
	proven, unproven := proveMerges(pending, mergeProof{equivalent: map[string]bool{"squashed": true}, landedRefs: refs, refOf: refOf})
	got := matchedIDs(proven)
	if len(got) != 2 || got["squashed"] == "" || got["landed"] == "" {
		t.Errorf("proven = %v, want squashed and landed", got)
	}
	if len(unproven) != 2 {
		t.Errorf("unproven = %+v, want the empty and unmarked branches", unproven)
	}
	if p, _ := proveMerges(pending[2:3], mergeProof{refOf: refOf}); len(p) != 0 {
		t.Error("with no landed refs read, an ancestry deletion must not be recorded")
	}
}

func TestProveMerges_HistoryProvesUntaggedWork(t *testing.T) {
	pending := []prunedLinkMerge{
		{link: wtLink("merged", "p1"), branch: "no-ff"},
		{link: wtLink("idle", "p2"), branch: "untouched"},
	}
	proof := mergeProof{history: func(m prunedLinkMerge) bool { return m.branch == "no-ff" }}
	proven, unproven := proveMerges(pending, proof)
	if got := matchedIDs(proven); len(got) != 1 || got["merged"] == "" {
		t.Errorf("proven = %v, want only the history-proven branch", got)
	}
	if len(unproven) != 1 || unproven[0].branch != "untouched" {
		t.Errorf("unproven = %+v, want the untouched branch", unproven)
	}
}

func TestCommittedSinceLink(t *testing.T) {
	linked := time.Date(2026, 12, 3, 5, 20, 32, 0, time.UTC)
	tests := []struct {
		name      string
		committed time.Time
		linked    time.Time
		want      bool
	}{
		{"committed after the link", linked.Add(time.Minute), linked, true},
		{"committed in the link's second", linked, linked.Add(400 * time.Millisecond), true},
		{"committed before the link", linked.Add(-time.Second), linked, false},
		{"untouched branch at an hour-old tip", linked.Add(-time.Hour), linked, false},
		{"no link time", linked, time.Time{}, false},
		{"no commit time", time.Time{}, linked, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := committedSinceLink(branchTip{SHA: "abc", Committed: tt.committed}, tt.linked); got != tt.want {
				t.Errorf("committedSinceLink = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMergeEquivalentBranches(t *testing.T) {
	got := mergeEquivalentBranches([]prune.Result{
		{Branch: "squashed", Status: prune.StatusDeleted, MergeEquivalent: true},
		{Branch: "ancestor", Status: prune.StatusDeleted},
		{Branch: "kept", Status: prune.StatusSkipped, MergeEquivalent: true},
		{Branch: "preview", Status: prune.StatusWouldDelete, MergeEquivalent: true},
	})
	if len(got) != 2 || !got["squashed"] || !got["preview"] {
		t.Errorf("equivalent = %v", got)
	}
}
