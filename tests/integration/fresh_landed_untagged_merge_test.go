//go:build integration
// +build integration

package integration

import (
	"fmt"
	"testing"
	"time"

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
// dry-run fresh and then a real one. Each branch was committed after its link
// was created, which is the proof.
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

// An untagged fast-forward merged locally puts the tip on main's first-parent
// chain, where an untouched branch would also sit, and the pull brings
// nothing: no proof, so the item is held with its promote command.
func TestIntegration_FreshMergeFact_UntaggedLocalFastForwardIsHeld(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-ff-local")
	createBackstopWorkitem(t, tc, campaignPath, "ffplain")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-ffplain", "ffplain")
	commitFixture(t, tc, campaignPath)
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q -b ffplain
printf 'ff\n' > %[1]s/ffplain.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'untagged ff work'
git -C %[1]s checkout -q main
git -C %[1]s merge -q --ff-only ffplain
git -C %[1]s push -q origin main
`, projectDir))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for ffplain on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:")
	assert.Contains(t, output, "design-ffplain held: projects/worktrees/test-project/ffplain directory is not a checkout of projects/test-project", output)
	assert.Contains(t, output, "promote anyway: camp workitem promote design-ffplain --target completed", output)
}

// mergeHourOld commits untagged work on branch dated an hour ago, merges it
// --no-ff into main, and pushes, all before any link exists for it.
func mergeHourOld(t *testing.T, tc *TestContainer, projectDir, branch string) {
	t.Helper()
	tc.Shell(t, fmt.Sprintf(`
set -e
export GIT_AUTHOR_DATE='%[3]s' GIT_COMMITTER_DATE='%[3]s'
git -C %[1]s checkout -q -b %[2]s
printf 'old work\n' > %[1]s/%[2]s.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'work on %[2]s'
git -C %[1]s checkout -q main
git -C %[1]s merge -q --no-ff -m 'merge %[2]s' %[2]s
git -C %[1]s push -q origin main
`, projectDir, branch, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)))
}

// A branch cut at another merged branch's tip has no commits of its own; its
// tip predates the link made for it, so prune's deletion proves nothing.
func TestIntegration_FreshMergeFact_UntouchedBranchAtMergedBranchTipRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-untouched-tip")
	mergeHourOld(t, tc, projectDir, "feat-a")
	tc.Shell(t, "git -C "+projectDir+" branch idle feat-a")
	createBackstopWorkitem(t, tc, campaignPath, "idle")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-idle", "idle")
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for idle on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "an untouched branch must not settle its link")
}

// Work committed and merged before its worktree was linked: no date, tag, pull,
// or equivalence proof, so no fact, and the item is held with its promote command.
func TestIntegration_FreshMergeFact_LinkedAfterCommitsRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-linked-late")
	mergeHourOld(t, tc, projectDir, "late")
	createBackstopWorkitem(t, tc, campaignPath, "late")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-late", "late")
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for late on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "work linked after its commits must not settle its link")
	assert.Contains(t, output, "design-late held: projects/worktrees/test-project/late directory is not a checkout of projects/test-project", output)
	assert.Contains(t, output, "promote anyway: camp workitem promote design-late --target completed", output)
}

// setupStackedOnFeatA links idle, then commits a1 on feat-a and pushes it.
// When ownWork is set, idle commits c1 on top of a1 and is pushed; otherwise
// idle is cut at feat-a's tip with nothing of its own. Another clone then
// merges the top branch --no-ff into main on the remote.
func setupStackedOnFeatA(t *testing.T, tc *TestContainer, name string, ownWork bool) (string, string) {
	t.Helper()
	campaignPath, projectDir, bareDir := setupFreshCampaignWithSubmodule(t, tc, name)
	createBackstopWorkitem(t, tc, campaignPath, "idle")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-idle", "idle")
	commitFixture(t, tc, campaignPath)
	top := "feat-a"
	child := "git -C %[1]s branch idle feat-a"
	if ownWork {
		top = "idle"
		child = `git -C %[1]s checkout -q -b idle feat-a
printf 'c1\n' > %[1]s/c1.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'c1'
git -C %[1]s push -q origin idle
git -C %[1]s checkout -q main`
	}
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q -b feat-a
printf 'a1\n' > %[1]s/a1.txt
git -C %[1]s add .
git -C %[1]s commit -q -m 'a1'
git -C %[1]s push -q origin feat-a
git -C %[1]s checkout -q main
`+child+`
other=$(mktemp -d)
git clone -q %[2]s "$other"
git -C "$other" config user.email other@test.com
git -C "$other" config user.name Other
git -C "$other" merge -q --no-ff -m 'merge %[3]s' origin/%[3]s
git -C "$other" push -q origin main
`, projectDir, bareDir, top))
	return campaignPath, projectDir
}

// The reviewer's trigger: idle shares feat-a's tip, so the commit that
// arrives with the pull is feat-a's work, not idle's.
func TestIntegration_FreshMergeFact_StackedUntouchedBranchRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _ := setupStackedOnFeatA(t, tc, "mergefact-stacked-idle", false)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for idle on link", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "a branch sharing another branch's tip must not settle its link")
}

func TestIntegration_FreshMergeFact_StackedBranchWithOwnWorkRecords(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _ := setupStackedOnFeatA(t, tc, "mergefact-stacked-own", true)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of idle on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: idle")
}

// The worktree lives outside the camp and the link path is a symlink to it.
// git lists the real path, and prune removes the worktree, leaving the link
// dangling; both still key the same, so the merge is recorded and settles.
func TestIntegration_FreshMergeFact_SymlinkedWorktreeRecordsAndSettles(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-symlinked")
	createBackstopWorkitem(t, tc, campaignPath, "symwt")
	outside := "/test/mergefact-symlinked-wts/symwt"
	wtRel := "projects/worktrees/test-project/symwt"
	require.NoError(t, tc.WriteFile(campaignPath+"/"+wtRel+"/.keep", ""))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-symwt", "--worktree", wtRel)
	require.NoError(t, err, "link: %s", out)
	// link refuses a path that already escapes the camp, so the checkout moves
	// behind a symlink after linking, as when worktrees move to another volume.
	tc.Shell(t, fmt.Sprintf(`
set -e
rm -rf %[1]s/%[4]s
mkdir -p /test/mergefact-symlinked-wts
git -C %[2]s worktree add -q -b feat/symwt %[3]s
ln -s %[3]s %[1]s/%[4]s
`, campaignPath, projectDir, outside, wtRel))
	commitFixture(t, tc, campaignPath)
	tc.Shell(t, fmt.Sprintf(`
set -e
printf 'sym\n' > %[2]s/sym.txt
git -C %[2]s add .
git -C %[2]s commit -q -m 'untagged symlinked work'
git -C %[1]s merge -q --no-ff -m 'merge feat/symwt' feat/symwt
git -C %[1]s push -q origin main
`, projectDir, outside))

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of feat/symwt on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: feat/symwt")
	assert.Contains(t, output, "design-symwt is implemented", output)
}
