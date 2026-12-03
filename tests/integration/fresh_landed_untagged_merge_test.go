//go:build integration
// +build integration

package integration

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mergeUntaggedNoFF mirrors festival-app's project-fresh fixture: an untagged
// commit on a local branch, merged --no-ff into the project's main and pushed
// before fresh runs, so the merge is already on the pre-pull default.
func mergeUntaggedNoFF(t *testing.T, tc *TestContainer, projectDir, slug string) {
	t.Helper()
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q -b %[2]s
printf 'merged work\n' > %[1]s/%[2]s.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'work on %[2]s'
git -C %[1]s checkout -q main
git -C %[1]s merge -q --no-ff -m 'merge %[2]s' %[2]s
`, projectDir, slug))
}

// The festival-app desktop e2e shape: plain-directory worktree links, designs
// with no workflow run, untagged commits, --no-ff merges pushed before a
// dry-run fresh and then a real one. The merge commits are the proof.
func TestIntegration_FreshLanded_UntaggedNoFFMergePrompts(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "landed-untagged-noff")
	for _, slug := range []string{"promote-me", "skip-me"} {
		createBackstopWorkitem(t, tc, campaignPath, slug)
		linkPlainWorktreeDir(t, tc, campaignPath, "design-"+slug, slug)
		mergeUntaggedNoFF(t, tc, projectDir, slug)
	}
	tc.Shell(t, "git -C "+projectDir+" push -q origin main")
	require.NoError(t, tc.WriteFile(campaignPath+"/.campaign/settings/fresh.yaml",
		"push_upstream: false\ncompleted_runs: off\nmerged_workitems: prompt\n"))
	commitFixture(t, tc, campaignPath)

	dry, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--dry-run")
	require.NoError(t, err, "fresh --dry-run: %s", dry)

	run := runInteractive(t, tc, campaignPath, []string{"yes", "no"}, "fresh", "test-project")
	require.Len(t, run.prompts, 2, "both merged designs must be asked:\n%s", run.raw)
	assert.Contains(t, run.prompts[0].Prompt.Title, `"promote-me"`, run.raw)
	assert.Contains(t, run.prompts[1].Prompt.Title, `"skip-me"`, run.raw)
	assert.Contains(t, run.output, "recorded merge of promote-me on link", run.output)

	promoted, err := tc.CheckDirExists(campaignPath + "/workflow/design/promote-me")
	require.NoError(t, err)
	assert.False(t, promoted, "Promote must move promote-me")
	kept, err := tc.CheckDirExists(campaignPath + "/workflow/design/skip-me")
	require.NoError(t, err)
	assert.True(t, kept, "Skip must keep skip-me")
}

// A branch with no commits of its own is deleted as an ancestor while the
// pull brings someone else's commits. Neither proof applies, so no fact.
func TestIntegration_FreshMergeFact_UntouchedBranchDuringPullRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, bareDir := setupFreshCampaignWithSubmodule(t, tc, "mergefact-untouched-pull")
	createBackstopWorkitem(t, tc, campaignPath, "idle")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-idle", "idle")
	commitFixture(t, tc, campaignPath)
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s branch idle main
other=$(mktemp -d)
git clone -q %[2]s "$other"
git -C "$other" config user.email other@test.com
git -C "$other" config user.name Other
printf 'unrelated\n' > "$other/unrelated.txt"
git -C "$other" add .
git -C "$other" commit -q -m 'unrelated work'
git -C "$other" push -q origin main
`, projectDir, bareDir))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for idle on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "an untouched branch must not settle its link")
}

// Local main is behind an already-fetched origin/main, and an untouched
// branch is cut from origin/main: it is new to local main but was already
// fetched, so the pull did not bring it and proves nothing.
func TestIntegration_FreshMergeFact_UntouchedBranchFromFetchedOriginRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, bareDir := setupFreshCampaignWithSubmodule(t, tc, "mergefact-untouched-fetched")
	createBackstopWorkitem(t, tc, campaignPath, "idle")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-idle", "idle")
	commitFixture(t, tc, campaignPath)
	tc.Shell(t, fmt.Sprintf(`
set -e
other=$(mktemp -d)
git clone -q %[2]s "$other"
git -C "$other" config user.email other@test.com
git -C "$other" config user.name Other
printf 'unrelated\n' > "$other/unrelated.txt"
git -C "$other" add .
git -C "$other" commit -q -m 'unrelated work'
git -C "$other" push -q origin main
git -C %[1]s fetch -q origin
git -C %[1]s branch idle origin/main
`, projectDir, bareDir))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for idle on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "an already-fetched untouched branch must not settle its link")
}

// A fast-forward merge pulled by this fresh: the tip was not on the default
// before the pull and is after it, with no merge commit and no tag.
func TestIntegration_FreshMergeFact_FastForwardPulledRecords(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, bareDir := setupFreshCampaignWithSubmodule(t, tc, "mergefact-ff-pull")
	createBackstopWorkitem(t, tc, campaignPath, "ffwork")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-ffwork", "ffwork")
	commitFixture(t, tc, campaignPath)
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q -b ffwork
printf 'ff\n' > %[1]s/ff.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'untagged ff work'
git -C %[1]s checkout -q main
git -C %[1]s push -q %[2]s ffwork:main
`, projectDir, bareDir))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of ffwork on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: ffwork")
}

// A local fast-forward merge leaves no merge commit and was on the default
// before fresh ran, so the workitem's tag on the default is the only proof.
func TestIntegration_FreshMergeFact_LocalFastForwardRecordsOnTagAlone(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-ff-tag")
	createBackstopWorkitem(t, tc, campaignPath, "fftag")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-fftag", "fftag")
	commitFixture(t, tc, campaignPath)
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/fftag")
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q -b fftag
printf 'ff\n' > %[1]s/fftag.txt
git -C %[1]s add .
git -C %[1]s commit -q -m '[obey-campaign:%[3]s-%[2]s] tagged ff work'
git -C %[1]s checkout -q main
git -C %[1]s merge -q --ff-only fftag
git -C %[1]s push -q origin main
`, projectDir, ref, campTagID(t, tc, campaignPath)))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of fftag on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: fftag")
}
