package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/stageguard"
)

func TestApplyGuardRefusalCarriesBulkAdvice(t *testing.T) {
	cases := []struct {
		name         string
		violation    stageguard.GuardViolation
		wantTracked  bool
		wantTargets  []string
		wantRemedies []string
		wantClean    int
		wantOthers   int
	}{
		{
			name:         "clean prefix targets the prefix",
			violation:    stageguard.GuardViolation{CommonPrefix: "vendor_tree", Count: 1200, TotalBytes: 4096},
			wantTargets:  []string{"vendor_tree"},
			wantRemedies: []string{"gitignore", "artifacts_add", "commit_large", "bulk_guard_off"},
		},
		{
			name: "mixed prefix targets the clean folders",
			violation: stageguard.GuardViolation{
				CommonPrefix: "media", Count: 1031, TotalBytes: 4096, PrefixTracked: true, CleanDirsClear: true,
				CleanDirs:      []stageguard.DirTally{{Path: "media/alpha/work", Count: 627, Bytes: 2048}},
				OtherCleanDirs: []stageguard.DirTally{{Path: "media/beta/work", Count: 400, Bytes: 1024}},
			},
			wantTracked:  true,
			wantTargets:  []string{"media/alpha/work"},
			wantRemedies: []string{"gitignore", "artifacts_add", "commit_large", "bulk_guard_off"},
			wantClean:    1,
			wantOthers:   1,
		},
		{
			name: "mixed prefix with no clearing set offers only the overrides",
			violation: stageguard.GuardViolation{
				CommonPrefix: "media", Count: 1031, TotalBytes: 4096, PrefixTracked: true,
			},
			wantTracked:  true,
			wantTargets:  []string{},
			wantRemedies: []string{"commit_large", "bulk_guard_off"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.violation.Kind = stageguard.Bulk
			result := newCommitJSONResult(".")
			result.applyGuardRefusal(&git.GuardBlockedError{
				Kind:       stageguard.Bulk,
				Violations: []stageguard.GuardViolation{tc.violation},
				RepoPath:   "/nonexistent/camp-bulk-json-test",
			})
			var buf bytes.Buffer
			if err := result.emit(&buf); err != nil {
				t.Fatal(err)
			}

			var doc struct {
				Excluded []struct {
					Path   string `json:"path"`
					Reason string `json:"reason"`
					Bulk   *struct {
						HasTrackedFiles bool              `json:"has_tracked_files"`
						CleanDirs       []json.RawMessage `json:"clean_dirs"`
						OtherCleanDirs  []json.RawMessage `json:"other_clean_dirs"`
						Targets         []string          `json:"targets"`
						Remedies        []string          `json:"remedies"`
					} `json:"bulk"`
				} `json:"excluded"`
			}
			if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
				t.Fatalf("unmarshal: %v\n%s", err, buf.String())
			}
			if len(doc.Excluded) != 1 || doc.Excluded[0].Bulk == nil {
				t.Fatalf("want one bulk_guard entry with advice; got:\n%s", buf.String())
			}
			entry := doc.Excluded[0]
			if entry.Reason != reasonBulkGuard || entry.Path != tc.violation.CommonPrefix {
				t.Errorf("entry = %s %s, want %s %s", entry.Reason, entry.Path, reasonBulkGuard, tc.violation.CommonPrefix)
			}
			bulk := entry.Bulk
			if bulk.HasTrackedFiles != tc.wantTracked {
				t.Errorf("has_tracked_files = %v, want %v", bulk.HasTrackedFiles, tc.wantTracked)
			}
			if bulk.Targets == nil || bulk.CleanDirs == nil || bulk.OtherCleanDirs == nil {
				t.Errorf("targets, clean_dirs and other_clean_dirs must be arrays, never null:\n%s", buf.String())
			}
			if len(bulk.OtherCleanDirs) != tc.wantOthers {
				t.Errorf("other_clean_dirs has %d entries, want %d", len(bulk.OtherCleanDirs), tc.wantOthers)
			}
			if !slices.Equal(bulk.Targets, tc.wantTargets) {
				t.Errorf("targets = %v, want %v", bulk.Targets, tc.wantTargets)
			}
			if !slices.Equal(bulk.Remedies, tc.wantRemedies) {
				t.Errorf("remedies = %v, want %v", bulk.Remedies, tc.wantRemedies)
			}
			if len(bulk.CleanDirs) != tc.wantClean {
				t.Errorf("clean_dirs has %d entries, want %d", len(bulk.CleanDirs), tc.wantClean)
			}
		})
	}
}
