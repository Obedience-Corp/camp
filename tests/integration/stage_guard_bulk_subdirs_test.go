//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupMixedBulkCampaign builds the shape that made the bulk report name the
// wrong folder: media/ already holds tracked work, and the new files arrive
// spread across subdirectories that are each under the bulk limit while
// together they exceed it, plus a few scattered small files beside tracked
// content. It runs at the shipped 1,000-file limit.
func setupMixedBulkCampaign(t *testing.T, tc *TestContainer, name string) string {
	t.Helper()
	campPath := setupGuardCampaign(t, tc, name)

	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/alpha media/beta media/gamma
		printf 'alpha script' > media/alpha/script.md
		printf 'beta plan' > media/beta/plan.md
		printf 'gamma storyboard' > media/gamma/storyboard.md
		printf 'media index' > media/README.md
	`, campPath))
	output, err := tc.RunCampInDir(campPath, "commit", "-a", "-m", "tracked media work")
	require.NoError(t, err, "output:\n%s", output)

	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/alpha/work/clips media/beta/work
		for i in $(seq 1 627); do printf 'alpha clip %%d\n' $i > media/alpha/work/clips/c$i.bin; done
		for i in $(seq 1 400); do printf 'beta take %%d\n' $i > media/beta/work/t$i.bin; done
		printf 'alpha notes' > media/alpha/notes.md
		printf 'beta todo' > media/beta/todo.md
		printf 'gamma shots' > media/gamma/shots.md
		printf 'index notes' > media/index-notes.md
	`, campPath))
	return campPath
}

// blockedBulkCommit runs `camp commit -a` expecting the bulk guard to refuse,
// and returns the report.
func blockedBulkCommit(t *testing.T, tc *TestContainer, campPath string) string {
	t.Helper()
	stdout, stderr, exitCode, err := tc.RunCampSplitInDir(campPath, "commit", "-a", "-m", "bulk")
	require.NoError(t, err)
	require.NotEqual(t, 0, exitCode, "the bulk guard must refuse; stdout:\n%s\nstderr:\n%s", stdout, stderr)
	require.Empty(t, stagedPaths(t, tc, campPath), "a bulk refusal stages nothing")
	t.Logf("bulk report:\n%s", stderr)
	return stdout + stderr
}

var (
	printedDeclare   = regexp.MustCompile(`camp artifacts add (\S+)`)
	printedGitignore = regexp.MustCompile(`echo '([^']+)' >> \.gitignore`)
)

func printedArgs(re *regexp.Regexp, report string) []string {
	var args []string
	for _, m := range re.FindAllStringSubmatch(report, -1) {
		args = append(args, m[1])
	}
	return args
}

// assertMixedCommitLanded checks that following the advice committed the
// tracked edits' neighbors and the scattered small files while the named
// folder stayed out of git.
func assertMixedCommitLanded(t *testing.T, tc *TestContainer, campPath string) {
	t.Helper()
	output, err := tc.RunCampInDir(campPath, "commit", "-a", "-m", "after following the advice")
	require.NoError(t, err, "the commit must pass once the advice is followed; output:\n%s", output)

	committed := tc.GitOutput(t, campPath, "show", "--name-only", "--format=", "HEAD")
	for _, path := range []string{
		"media/alpha/notes.md", "media/beta/todo.md", "media/gamma/shots.md", "media/index-notes.md",
		"media/beta/work/t1.bin", "media/beta/work/t400.bin",
	} {
		assert.Contains(t, committed, path, "small new files outside the named folder must be committed")
	}
	assert.NotContains(t, committed, "media/alpha/work/", "the named folder must stay out of the commit")

	tracked := tc.GitOutput(t, campPath, "ls-files", "media")
	for _, path := range []string{"media/README.md", "media/alpha/script.md", "media/beta/plan.md", "media/gamma/storyboard.md"} {
		assert.Contains(t, tracked, path, "tracked files must stay tracked")
	}
	assert.NotContains(t, tracked, "media/alpha/work/")
	assert.Empty(t, tc.GitOutput(t, campPath, "status", "--porcelain", "--", "media/alpha/work"),
		"the named folder must not reappear as untracked once handled")
}

func TestIntegration_BulkMixedPrefixNamesCleanFolders(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupMixedBulkCampaign(t, tc, "bulk-mixed-names")

	report := blockedBulkCommit(t, tc, campPath)
	assert.Contains(t, report, "media/   1,031 files")
	assert.Contains(t, report, "beside files git already tracks")
	assert.Contains(t, report, "are committed unless you set them aside too:\n"+
		"    media/beta/work/    400 files,")
	assert.Equal(t, []string{"media/alpha/work"}, printedArgs(printedDeclare, report))
	assert.Equal(t, []string{"media/alpha/work/"}, printedArgs(printedGitignore, report))

	stdout, stderr, exitCode, err := tc.RunCampSplitInDir(campPath, "commit", "--json", "-a", "-m", "bulk")
	require.NoError(t, err)
	require.NotEqual(t, 0, exitCode, "stderr:\n%s", stderr)
	var doc struct {
		OK       bool `json:"ok"`
		Excluded []struct {
			Path   string `json:"path"`
			Reason string `json:"reason"`
			Bulk   struct {
				HasTrackedFiles bool `json:"has_tracked_files"`
				CleanDirs       []struct {
					Path  string `json:"path"`
					Files int    `json:"files"`
				} `json:"clean_dirs"`
				OtherCleanDirs []struct {
					Path  string `json:"path"`
					Files int    `json:"files"`
				} `json:"other_clean_dirs"`
				CleanDirsClear bool     `json:"clean_dirs_clear"`
				Targets        []string `json:"targets"`
				Remedies       []string `json:"remedies"`
			} `json:"bulk"`
		} `json:"excluded"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &doc), "stdout:\n%s", stdout)
	require.Len(t, doc.Excluded, 1)
	entry := doc.Excluded[0]
	assert.False(t, doc.OK)
	assert.Equal(t, "bulk_guard", entry.Reason)
	assert.Equal(t, "media", entry.Path)
	assert.True(t, entry.Bulk.HasTrackedFiles)
	assert.True(t, entry.Bulk.CleanDirsClear)
	assert.Equal(t, []string{"media/alpha/work"}, entry.Bulk.Targets)
	require.Len(t, entry.Bulk.CleanDirs, 1)
	assert.Equal(t, 627, entry.Bulk.CleanDirs[0].Files)
	require.Len(t, entry.Bulk.OtherCleanDirs, 1)
	assert.Equal(t, "media/beta/work", entry.Bulk.OtherCleanDirs[0].Path)
	assert.Equal(t, 400, entry.Bulk.OtherCleanDirs[0].Files)
	assert.Equal(t, []string{"gitignore", "artifacts_add", "commit_large", "bulk_guard_off"}, entry.Bulk.Remedies)
}

func TestIntegration_BulkMixedPrefixDeclareAdviceClears(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupMixedBulkCampaign(t, tc, "bulk-mixed-declare")

	targets := printedArgs(printedDeclare, blockedBulkCommit(t, tc, campPath))
	require.NotEmpty(t, targets)
	for _, target := range targets {
		output, err := tc.RunCampInDir(campPath, "artifacts", "add", target)
		require.NoError(t, err, "output:\n%s", output)
	}
	assertMixedCommitLanded(t, tc, campPath)
}

func TestIntegration_BulkMixedPrefixGitignoreAdviceClears(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupMixedBulkCampaign(t, tc, "bulk-mixed-gitignore")

	report := blockedBulkCommit(t, tc, campPath)
	targets := printedArgs(printedGitignore, report)
	require.NotEmpty(t, targets)
	for _, target := range targets {
		tc.Shell(t, fmt.Sprintf("cd %s && echo '%s' >> .gitignore", campPath, target))
	}
	assertMixedCommitLanded(t, tc, campPath)
}

// Declaring the tracked parent makes a mixed root, whose small new files are
// still committed and still counted, so the block stands. The advice then
// names the clean folder for gitignore only: declaring it would nest one
// artifact root inside another.
func TestIntegration_BulkMixedRootDeclaredStillBlocks(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupMixedBulkCampaign(t, tc, "bulk-mixed-declared-parent")

	output, err := tc.RunCampInDir(campPath, "artifacts", "add", "media")
	require.NoError(t, err, "output:\n%s", output)
	require.Contains(t, output, "(mixed)")

	report := blockedBulkCommit(t, tc, campPath)
	assert.Empty(t, printedArgs(printedDeclare, report),
		"a folder inside a declared root must not be declared again")
	targets := printedArgs(printedGitignore, report)
	require.Equal(t, []string{"media/alpha/work/"}, targets)

	tc.Shell(t, fmt.Sprintf("cd %s && echo '%s' >> .gitignore", campPath, targets[0]))
	assertMixedCommitLanded(t, tc, campPath)

	doctor, _ := tc.RunCampInDir(campPath, "doctor", "-c", "artifacts")
	assert.NotContains(t, doctor, "nested inside declared root", "doctor:\n%s", doctor)
}

func TestIntegration_BulkMixedPrefixSeveralFoldersClear(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupGuardCampaign(t, tc, "bulk-mixed-several")
	writeGuardConfig(t, tc, campPath, "    max_added_files: 50")

	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/a media/b media/c
		printf 'a' > media/a/script.md
		printf 'b' > media/b/script.md
		printf 'c' > media/c/script.md
	`, campPath))
	output, err := tc.RunCampInDir(campPath, "commit", "-a", "-m", "tracked media work")
	require.NoError(t, err, "output:\n%s", output)
	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/a/work media/b/work media/c/work
		for i in $(seq 1 30); do printf 'a%%d' $i > media/a/work/f$i.bin; done
		for i in $(seq 1 29); do printf 'b%%d' $i > media/b/work/f$i.bin; done
		for i in $(seq 1 28); do printf 'c%%d' $i > media/c/work/f$i.bin; done
		for i in $(seq 1 5); do printf 'n%%d' $i > media/c/note$i.md; done
	`, campPath))

	report := blockedBulkCommit(t, tc, campPath)
	assert.Contains(t, report, "keep and sync them")
	assert.Contains(t, report, "set them aside too:\n    media/c/work/   28 files,")
	targets := printedArgs(printedDeclare, report)
	require.Equal(t, []string{"media/a/work", "media/b/work"}, targets)
	for _, target := range targets {
		output, err := tc.RunCampInDir(campPath, "artifacts", "add", target)
		require.NoError(t, err, "output:\n%s", output)
	}

	output, err = tc.RunCampInDir(campPath, "commit", "-a", "-m", "after following the advice")
	require.NoError(t, err, "output:\n%s", output)
	committed := tc.GitOutput(t, campPath, "show", "--name-only", "--format=", "HEAD")
	assert.Contains(t, committed, "media/c/work/f1.bin")
	assert.Contains(t, committed, "media/c/note1.md")
	assert.NotContains(t, committed, "media/a/work/")
	assert.NotContains(t, committed, "media/b/work/")
}

func TestIntegration_BulkMixedPrefixWithoutCleanSubsetOffersOnlyOverrides(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupGuardCampaign(t, tc, "bulk-mixed-no-subset")
	writeGuardConfig(t, tc, campPath, "    max_added_files: 50")

	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/alpha
		printf 'alpha script' > media/alpha/script.md
	`, campPath))
	output, err := tc.RunCampInDir(campPath, "commit", "-a", "-m", "tracked media work")
	require.NoError(t, err, "output:\n%s", output)
	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p media/alpha/work
		for i in $(seq 1 60); do printf 'x%%d' $i > media/alpha/f$i.md; done
		for i in $(seq 1 5); do printf 'y%%d' $i > media/alpha/work/w$i.bin; done
	`, campPath))

	report := blockedBulkCommit(t, tc, campPath)
	assert.NotContains(t, report, ".gitignore")
	assert.NotContains(t, report, "camp artifacts add")
	assert.Contains(t, report, "media/alpha/work/")
	assert.Contains(t, report, "camp commit --commit-large")
	assert.Contains(t, report, "camp settings set local.commit.guards.bulk off")
}

func TestIntegration_BulkCleanPrefixReportUnchanged(t *testing.T) {
	tc := GetSharedContainer(t)
	campPath := setupGuardCampaign(t, tc, "bulk-clean-prefix")
	writeGuardConfig(t, tc, campPath, "    max_added_files: 50")
	tc.Shell(t, fmt.Sprintf(`
		cd %s
		mkdir -p vendor_tree
		for i in $(seq 1 120); do printf 'x' > vendor_tree/f$i.js; done
	`, campPath))

	report := blockedBulkCommit(t, tc, campPath)
	assert.Contains(t, report, "  vendor_tree/   120 files, 120 B\n\n"+
		"Nothing was staged. Camp does not guess on bulk directories:\n\n"+
		"  gitignore it        echo 'vendor_tree/' >> .gitignore\n"+
		"  keep and sync it    camp artifacts add vendor_tree\n"+
		"  commit it anyway    camp commit --commit-large -m \"...\"\n"+
		"  turn the guard off  camp settings set local.commit.guards.bulk off\n")
	assert.NotContains(t, report, "already tracks")
	assert.False(t, strings.Contains(report, "Folders with nothing tracked"))
}
