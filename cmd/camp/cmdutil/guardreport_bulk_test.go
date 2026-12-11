package cmdutil

import (
	"slices"
	"strings"
	"testing"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/stageguard"
)

const noRepo = "/nonexistent/camp-bulk-advice-test"

func bulkBlocked(v stageguard.GuardViolation) *git.GuardBlockedError {
	v.Kind = stageguard.Bulk
	return &git.GuardBlockedError{
		Kind:       stageguard.Bulk,
		Violations: []stageguard.GuardViolation{v},
		RepoPath:   noRepo,
	}
}

func renderBulk(blocked *git.GuardBlockedError) string {
	var out strings.Builder
	renderBulkRefusal(&out, blocked, "camp commit")
	return out.String()
}

// A prefix holding no tracked files is the vendor-dump case. Its report must
// stay exactly what it was before the mixed-prefix advice existed.
func TestRenderBulkRefusalCleanPrefixIsUnchanged(t *testing.T) {
	got := renderBulk(bulkBlocked(stageguard.GuardViolation{
		CommonPrefix: "vendor_tree",
		Count:        8432,
		TotalBytes:   61 << 20,
	}))
	want := "Error: 8,432 untracked files (61.0 MB) would be committed\n\n" +
		"  vendor_tree/   8,432 files, 61.0 MB\n\n" +
		"Nothing was staged. Camp does not guess on bulk directories:\n\n" +
		"  gitignore it        echo 'vendor_tree/' >> .gitignore\n" +
		"  keep and sync it    camp artifacts add vendor_tree\n" +
		"  commit it anyway    camp commit --commit-large -m \"...\"\n" +
		"  turn the guard off  camp settings set local.commit.guards.bulk off\n"
	if got != want {
		t.Errorf("clean-prefix report changed:\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderBulkRefusalMixedPrefixNamesCleanFolders(t *testing.T) {
	got := renderBulk(bulkBlocked(stageguard.GuardViolation{
		CommonPrefix:  "videos",
		Count:         1109,
		TotalBytes:    104 << 20,
		PrefixTracked: true,
		CleanDirs: []stageguard.DirTally{
			{Path: "videos/obey-voice-cypherpunk/work", Count: 627, Bytes: 86 << 20},
			{Path: "videos/festival-47-hours/work", Count: 273, Bytes: 15 << 20},
		},
		CleanDirsClear: true,
		OtherCleanDirs: []stageguard.DirTally{
			{Path: "videos/example-content/x", Count: 125, Bytes: 2 << 20},
		},
	}))

	for _, want := range []string{
		"  videos/   1,109 files, 104.0 MB, beside files git already tracks\n",
		"    videos/obey-voice-cypherpunk/work/   627 files, 86.0 MB\n",
		"    videos/festival-47-hours/work/       273 files, 15.0 MB\n",
		"The other 209 new files under videos/ stay under the limit and would be committed.\n" +
			"  These among them are also new with nothing tracked, and are committed unless you set them aside too:\n" +
			"    videos/example-content/x/            125 files, 2.0 MB\n\n",
		"  gitignore them      echo 'videos/obey-voice-cypherpunk/work/' >> .gitignore\n" +
			"                      echo 'videos/festival-47-hours/work/' >> .gitignore\n",
		"  keep and sync them  camp artifacts add videos/obey-voice-cypherpunk/work\n" +
			"                      camp artifacts add videos/festival-47-hours/work\n",
		"  commit it anyway    camp commit --commit-large",
		"  turn the guard off  camp settings set local.commit.guards.bulk off",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report missing %q; got:\n%s", want, got)
		}
	}
	for _, never := range []string{"echo 'videos/' >>", "camp artifacts add videos\n", "example-content/x/' >>", "add videos/example-content"} {
		if strings.Contains(got, never) {
			t.Errorf("report must not suggest %q for a folder holding tracked files; got:\n%s", never, got)
		}
	}
}

func TestRenderBulkRefusalWithoutAClearingSetOffersOnlyWhatWorks(t *testing.T) {
	cases := []struct {
		name      string
		cleanDirs []stageguard.DirTally
		wantLine  string
	}{
		{
			name:      "clean folders too small to clear",
			cleanDirs: []stageguard.DirTally{{Path: "media/alpha/work", Count: 10, Bytes: 10 << 10}},
			wantLine:  "Setting every such folder aside would still leave the commit over the limit.",
		},
		{
			name:     "no clean folders at all",
			wantLine: "Every folder holding these files also holds tracked files.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderBulk(bulkBlocked(stageguard.GuardViolation{
				CommonPrefix:  "media",
				Count:         1031,
				TotalBytes:    1 << 20,
				PrefixTracked: true,
				CleanDirs:     tc.cleanDirs,
			}))
			for _, want := range []string{
				tc.wantLine,
				"Nothing was staged. Ignoring or declaring media/ would hide or split its tracked files:",
				"  commit it anyway    camp commit --commit-large",
				"  turn the guard off  camp settings set local.commit.guards.bulk off",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("report missing %q; got:\n%s", want, got)
				}
			}
			for _, never := range []string{".gitignore", "camp artifacts add"} {
				if strings.Contains(got, never) {
					t.Errorf("report offers %q, which cannot clear the block; got:\n%s", never, got)
				}
			}
		})
	}
}

func TestBulkAdviceRemedies(t *testing.T) {
	cases := []struct {
		name string
		v    stageguard.GuardViolation
		want []string
	}{
		{
			name: "clean prefix",
			v:    stageguard.GuardViolation{CommonPrefix: "vendor_tree", Count: 1000},
			want: []string{BulkRemedyGitignore, BulkRemedyDeclare, BulkRemedyCommitLarge, BulkRemedyGuardOff},
		},
		{
			name: "mixed prefix with a clearing set",
			v: stageguard.GuardViolation{
				CommonPrefix: "media", Count: 1000, PrefixTracked: true, CleanDirsClear: true,
				CleanDirs: []stageguard.DirTally{{Path: "media/a", Count: 600}},
			},
			want: []string{BulkRemedyGitignore, BulkRemedyDeclare, BulkRemedyCommitLarge, BulkRemedyGuardOff},
		},
		{
			name: "mixed prefix without one",
			v:    stageguard.GuardViolation{CommonPrefix: "media", Count: 1000, PrefixTracked: true},
			want: []string{BulkRemedyCommitLarge, BulkRemedyGuardOff},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.v.Kind = stageguard.Bulk
			got := NewBulkAdvice(noRepo, []stageguard.GuardViolation{tc.v}).Remedies()
			if !slices.Equal(got, tc.want) {
				t.Errorf("Remedies() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestInsideAnyRoot(t *testing.T) {
	roots := []string{"media", "assets/raw"}
	cases := map[string]bool{
		"media":            true,
		"media/alpha/work": true,
		"assets/raw/x":     true,
		"mediax/work":      false,
		"assets/rawer":     false,
	}
	for dir, want := range cases {
		if got := insideAnyRoot(dir, roots); got != want {
			t.Errorf("insideAnyRoot(%q) = %v, want %v", dir, got, want)
		}
	}
}
