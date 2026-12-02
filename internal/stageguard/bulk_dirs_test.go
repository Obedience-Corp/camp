package stageguard

import (
	"reflect"
	"slices"
	"testing"
)

func concat(groups ...[]Candidate) []Candidate {
	var all []Candidate
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}

func tallyPaths(dirs []DirTally) []string {
	paths := make([]string, 0, len(dirs))
	for _, d := range dirs {
		paths = append(paths, d.Path)
	}
	return paths
}

func TestTrackedDirSet(t *testing.T) {
	got := trackedDirSet([]string{"media/alpha/script.md", "media/README.md", "top.md"})
	want := map[string]bool{"media": true, "media/alpha": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("trackedDirSet() = %v, want %v", got, want)
	}
}

func TestPlanCleanDirs(t *testing.T) {
	tracked := trackedDirSet([]string{
		"media/README.md",
		"media/alpha/script.md",
		"media/beta/plan.md",
		"media/gamma/storyboard.md",
		"top/a/notes.md",
		"top/b/notes.md",
	})

	cases := []struct {
		name       string
		candidates []Candidate
		prefix     string
		minCount   int
		wantDirs   []string
		wantCounts []int
		wantClear  bool
	}{
		{
			name: "the heaviest clean folder alone is enough",
			candidates: concat(
				bulkCandidates("media/alpha/work/clips", 627, 1<<10),
				bulkCandidates("media/beta/work", 400, 1<<10),
				bulkCandidates("media/gamma", 4, 1<<10),
			),
			prefix:     "media",
			minCount:   1000,
			wantDirs:   []string{"media/alpha/work"},
			wantCounts: []int{627},
			wantClear:  true,
		},
		{
			name: "several folders are chosen heaviest first until the batch clears",
			candidates: concat(
				bulkCandidates("media/alpha/work", 30, 1<<10),
				bulkCandidates("media/beta/work", 29, 1<<10),
				bulkCandidates("media/gamma/work", 28, 1<<10),
				bulkCandidates("media/gamma", 5, 1<<10),
			),
			prefix:     "media",
			minCount:   50,
			wantDirs:   []string{"media/alpha/work", "media/beta/work"},
			wantCounts: []int{30, 29},
			wantClear:  true,
		},
		{
			name: "a shallower ancestor still over the limit keeps the selection going",
			candidates: concat(
				bulkCandidates("top/a/w", 30, 1<<10),
				bulkCandidates("top/a/v", 25, 1<<10),
				bulkCandidates("top/b", 40, 1<<10),
			),
			prefix:     "top/a",
			minCount:   50,
			wantDirs:   []string{"top/a/w", "top/a/v"},
			wantCounts: []int{30, 25},
			wantClear:  true,
		},
		{
			name: "files beside tracked work have no clean folder to name",
			candidates: concat(
				bulkCandidates("media/alpha", 40, 1<<10),
				bulkCandidates("media/beta", 40, 1<<10),
			),
			prefix:    "media",
			minCount:  50,
			wantDirs:  []string{},
			wantClear: false,
		},
		{
			name: "clean folders too small to clear are a breakdown only",
			candidates: concat(
				bulkCandidates("media/alpha/work", 10, 1<<10),
				bulkCandidates("media/alpha", 60, 1<<10),
			),
			prefix:     "media",
			minCount:   50,
			wantDirs:   []string{"media/alpha/work"},
			wantCounts: []int{10},
			wantClear:  false,
		},
		{
			name: "the breakdown is capped",
			candidates: concat(
				bulkCandidates("media/alpha/one", 7, 1<<10),
				bulkCandidates("media/alpha/two", 6, 1<<10),
				bulkCandidates("media/alpha/three", 5, 1<<10),
				bulkCandidates("media/alpha/four", 4, 1<<10),
				bulkCandidates("media/alpha/five", 3, 1<<10),
				bulkCandidates("media/alpha/six", 2, 1<<10),
				bulkCandidates("media/alpha", 60, 1<<10),
			),
			prefix:     "media",
			minCount:   50,
			wantDirs:   []string{"media/alpha/one", "media/alpha/two", "media/alpha/three", "media/alpha/four", "media/alpha/five"},
			wantCounts: []int{7, 6, 5, 4, 3},
			wantClear:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dirs, clear := planCleanDirs(tc.candidates, tc.prefix, tracked, tc.minCount)
			if clear != tc.wantClear {
				t.Errorf("clear = %v, want %v", clear, tc.wantClear)
			}
			if got := tallyPaths(dirs); !slices.Equal(got, tc.wantDirs) {
				t.Fatalf("dirs = %v, want %v", got, tc.wantDirs)
			}
			for i, d := range dirs {
				if d.Count != tc.wantCounts[i] || d.Bytes != int64(tc.wantCounts[i])<<10 {
					t.Errorf("%s = %d files, %d bytes; want %d files", d.Path, d.Count, d.Bytes, tc.wantCounts[i])
				}
			}
		})
	}
}

func TestCleanAncestorIsTheShallowestUntrackedDirectory(t *testing.T) {
	tracked := trackedDirSet([]string{"media/alpha/script.md"})
	cases := []struct {
		path   string
		want   string
		wantOK bool
	}{
		{path: "media/alpha/work/clips/c1.bin", want: "media/alpha/work", wantOK: true},
		{path: "media/new/c1.bin", want: "media/new", wantOK: true},
		{path: "media/alpha/notes.md", wantOK: false},
		{path: "media/loose.md", wantOK: false},
	}
	for _, tc := range cases {
		got, ok := cleanAncestor(tc.path, "media", tracked)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("cleanAncestor(%q) = %q, %v; want %q, %v", tc.path, got, ok, tc.want, tc.wantOK)
		}
	}
}
