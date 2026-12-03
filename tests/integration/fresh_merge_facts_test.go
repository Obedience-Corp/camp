//go:build integration
// +build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createBackstopWorkitem creates a design workitem at the campaign root and
// commits it, returning the id used at creation.
func createBackstopWorkitem(t *testing.T, tc *TestContainer, campaignPath, slug string) string {
	t.Helper()
	id := "design-" + slug
	out, err := tc.RunCampInDir(campaignPath,
		"workitem", "create", slug, "--type", "design", "--title", slug, "--id", id)
	require.NoError(t, err, "workitem create: %s", out)
	_, _, err = tc.ExecCommand("sh", "-c", "cd "+campaignPath+" && git add -A && git commit -q -m 'add workitem'")
	require.NoError(t, err)
	return id
}

// mergeAndPruneBranch creates branch in the submodule with one commit tagged
// for ref, merges it into main on origin, and leaves it locally merged so
// camp fresh's prune deletes it. The tag is the proof an ancestry deletion
// needs; an empty ref makes an untagged commit.
func mergeAndPruneBranch(t *testing.T, tc *TestContainer, projectDir, branch, ref string) {
	t.Helper()
	subject := "work on " + branch
	if ref != "" {
		subject = "[obey-campaign:" + campTagID(t, tc, projectDir) + "-" + ref + "] " + subject
	}
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -b %[2]s
printf 'work\n' >> %[1]s/%[2]s.txt
git -C %[1]s add .
git -C %[1]s commit -m '%[3]s'
git -C %[1]s checkout main
git -C %[1]s merge --no-ff -m 'merge %[2]s' %[2]s
git -C %[1]s push origin main
`, projectDir, branch, subject))
}

// linkPlainWorktreeDir links a worktree-scope directory whose basename is the
// branch name; no git worktree exists for it.
func linkPlainWorktreeDir(t *testing.T, tc *TestContainer, campaignPath, id, branch string) {
	t.Helper()
	require.NoError(t, tc.WriteFile(campaignPath+"/projects/worktrees/test-project/"+branch+"/.keep", ""))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", id, "--worktree", "projects/worktrees/test-project/"+branch)
	require.NoError(t, err, "link: %s", out)
}

func readLinks(t *testing.T, tc *TestContainer, campaignPath string) string {
	t.Helper()
	body, err := tc.ReadFile(campaignPath + "/.campaign/workitems/links.yaml")
	require.NoError(t, err)
	return body
}

func TestIntegration_FreshMergeFact_RecordedOnceAndCommitted(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-once")

	createBackstopWorkitem(t, tc, campaignPath, "myfeature")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-myfeature", "myfeature")
	require.NoError(t, tc.WriteFile(campaignPath+"/.campaign/settings/fresh.yaml", "merged_workitems: \"off\"\n"))
	commitFixture(t, tc, campaignPath)

	ref := workitemRef(t, tc, campaignPath+"/workflow/design/myfeature")
	mergeAndPruneBranch(t, tc, projectDir, "myfeature", ref)
	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)

	assert.Regexp(t, `recorded merge of myfeature on link lnk_\d{8}_[0-9a-f]{6}`, output,
		"recording a fact must be reported even with merged_workitems off:\n%s", output)
	body := readLinks(t, tc, campaignPath)
	assert.Equal(t, 1, strings.Count(body, "merged:"), "links.yaml:\n%s", body)
	assert.Contains(t, body, "branch: myfeature")
	assert.Contains(t, body, "via: prune")
	assert.Contains(t, body, "default_ref: origin/main")
	assert.Empty(t, tc.GitOutput(t, campaignPath, "status", "--porcelain", "--", ".campaign/workitems/links.yaml"),
		"the fact must be committed, not left dirty")
	assert.Contains(t, tc.GitOutput(t, campaignPath, "log", "-1", "--format=%s", "--", ".campaign/workitems/links.yaml"),
		"Record merged branch myfeature for WI-")

	mergeAndPruneBranch(t, tc, projectDir, "myfeature", ref)
	output, err = tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "second fresh: %s", output)
	assert.NotContains(t, output, "recorded merge of myfeature", "a second prune must not record again:\n%s", output)
	assert.Equal(t, body, readLinks(t, tc, campaignPath), "a second prune must not rewrite the fact")
}

func TestIntegration_FreshMergeFact_DryRunWritesNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-dryrun")

	createBackstopWorkitem(t, tc, campaignPath, "myfeature")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-myfeature", "myfeature")
	commitFixture(t, tc, campaignPath)
	before := readLinks(t, tc, campaignPath)
	headBefore := tc.GitOutput(t, campaignPath, "rev-parse", "HEAD")

	mergeAndPruneBranch(t, tc, projectDir, "myfeature", workitemRef(t, tc, campaignPath+"/workflow/design/myfeature"))
	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push", "--dry-run")
	require.NoError(t, err, "fresh --dry-run: %s", output)

	assert.Contains(t, output, "would record merge of myfeature on link", "dry-run must say what it would record:\n%s", output)
	assert.Equal(t, before, readLinks(t, tc, campaignPath), "dry-run must not write links.yaml")
	assert.Equal(t, headBefore, tc.GitOutput(t, campaignPath, "rev-parse", "HEAD"), "dry-run must not commit")
}

func TestIntegration_FreshMergeFact_NoMatchingLinkRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-nomatch")

	createBackstopWorkitem(t, tc, campaignPath, "unrelated")
	linkPlainWorktreeDir(t, tc, campaignPath, "design-unrelated", "unrelated")
	commitFixture(t, tc, campaignPath)

	mergeAndPruneBranch(t, tc, projectDir, "some-branch", "")
	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.NotContains(t, output, "recorded merge", "a branch matching no link must record nothing:\n%s", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:")
}

// The prefixed branch never matches its directory name, so the fact can only
// come from the worktree list captured before prune removed the worktree.
func TestIntegration_FreshMergeFact_PrefixedBranchUsesWorktreeList(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-prefixed")

	createBackstopWorkitem(t, tc, campaignPath, "ledger-emission")
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/ledger-emission")
	wtRel := "projects/worktrees/test-project/campaign-ledger-emission"
	tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/test-project
git -C %[2]s worktree add -b feat/campaign-ledger-emission %[1]s/%[3]s
printf 'work\n' > %[1]s/%[3]s/work.txt
git -C %[1]s/%[3]s add .
git -C %[1]s/%[3]s commit -m '[obey-campaign:%[5]s-%[4]s] work on feat/campaign-ledger-emission'
git -C %[2]s merge --no-ff -m 'merge feat/campaign-ledger-emission' feat/campaign-ledger-emission
git -C %[2]s push origin main
`, campaignPath, projectDir, wtRel, ref, campTagID(t, tc, campaignPath)))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-ledger-emission", "--worktree", wtRel)
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of feat/campaign-ledger-emission on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: feat/campaign-ledger-emission")
}

// The trigger for the false fact: a worktree linked before any commit is an
// ancestor of main, so prune deletes its branch. That proves no work merged.
func TestIntegration_FreshMergeFact_UncommittedWorktreeBranchRecordsNothing(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-empty")
	createBackstopWorkitem(t, tc, campaignPath, "fresh-start")
	wtRel := "projects/worktrees/test-project/fresh-start"
	tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/test-project
git -C %[2]s worktree add -q -b fresh-start %[1]s/%[3]s
`, campaignPath, projectDir, wtRel))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-fresh-start", "--worktree", wtRel)
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "no merge recorded for fresh-start on link", output)
	assert.NotContains(t, output, "recorded merge of fresh-start", output)
	assert.NotContains(t, readLinks(t, tc, campaignPath), "merged:", "a branch with no commits must not settle its link")
}

// A squash merge leaves no tag and no ancestry; prune's equivalence check is
// the proof, so the fact is recorded without workitem-tagged commits.
func TestIntegration_FreshMergeFact_SquashMergeRecordsWithoutTags(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "mergefact-squash")
	createBackstopWorkitem(t, tc, campaignPath, "squashed")
	wtRel := "projects/worktrees/test-project/feat-sq"
	tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/test-project
git -C %[2]s worktree add -q -b feat-sq %[1]s/%[3]s
printf 'squash me\n' > %[1]s/%[3]s/sq.txt
git -C %[1]s/%[3]s add .
git -C %[1]s/%[3]s commit -q -m 'untagged work'
git -C %[1]s/%[3]s push -q -u origin feat-sq
git -C %[2]s checkout -q main
git -C %[2]s merge -q --squash feat-sq
git -C %[2]s commit -q -m 'feat-sq (#1)'
git -C %[2]s push -q origin main
git -C %[2]s push -q origin --delete feat-sq
`, campaignPath, projectDir, wtRel))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-squashed", "--worktree", wtRel)
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, "fresh: %s", output)
	assert.Contains(t, output, "recorded merge of feat-sq on link", output)
	assert.Contains(t, readLinks(t, tc, campaignPath), "branch: feat-sq")
}
