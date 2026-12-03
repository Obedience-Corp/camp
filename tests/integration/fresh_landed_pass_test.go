//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// campTagID is the short camp id tags carry, read from the camp that
// contains dir. Only tags with this camp's id count as landed evidence.
func campTagID(t *testing.T, tc *TestContainer, dir string) string {
	t.Helper()
	id := strings.TrimSpace(tc.Shell(t, `d=`+dir+`
while [ "$d" != / ] && [ ! -f "$d/.campaign/campaign.yaml" ]; do d=$(dirname "$d"); done
sed -n 's/^id: *//p' "$d/.campaign/campaign.yaml"`))
	require.GreaterOrEqual(t, len(id), 8, "camp id for %s", dir)
	return id[:8]
}

type ndjsonEvent struct {
	Type   string `json:"type"`
	Text   string `json:"text"`
	Prompt *struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"prompt"`
}

type interactiveRun struct {
	prompts []ndjsonEvent
	output  string
	raw     string
}

// runInteractive runs camp with --interaction-json, answering prompt-1.. in
// order. Stdin stays open until camp exits, because EOF cancels the session.
func runInteractive(t *testing.T, tc *TestContainer, dir string, answers []string, args ...string) interactiveRun {
	t.Helper()
	var feed strings.Builder
	for i, a := range answers {
		fmt.Fprintf(&feed, "printf '%%s\\n' '{\"id\":\"prompt-%d\",\"value\":\"%s\"}' >&3\n", i+1, a)
	}
	script := fmt.Sprintf(`
cd %s
f=$(mktemp -u)
mkfifo "$f"
CAMP_NO_DEFER=1 timeout 90 /camp %s --interaction-json < "$f" > "$f.out" 2>&1 &
pid=$!
exec 3>"$f"
%s
wait $pid
status=$?
exec 3>&-
cat "$f.out"
echo "exit=$status"
`, dir, strings.Join(args, " "), feed.String())
	raw := tc.Shell(t, script)
	require.Contains(t, raw, "exit=0", "interactive run failed:\n%s", raw)
	run := interactiveRun{raw: raw}
	var out strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		var ev ndjsonEvent
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "prompt":
			run.prompts = append(run.prompts, ev)
		case "output":
			out.WriteString(ev.Text)
		}
	}
	run.output = out.String()
	return run
}

func workitemRef(t *testing.T, tc *TestContainer, dir string) string {
	t.Helper()
	ref := strings.TrimSpace(tc.Shell(t, "sed -n 's/^ref: *//p' "+dir+"/.workitem"))
	require.Regexp(t, `^WI-[0-9a-f]{6}$`, ref)
	return ref
}

// landTaggedCommit commits straight to the project's main and pushes it.
func landTaggedCommit(t *testing.T, tc *TestContainer, projectDir, ref, name string) {
	t.Helper()
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s checkout -q main
printf '%[3]s\n' >> %[1]s/%[3]s.txt
git -C %[1]s add .
git -C %[1]s commit -q -m '[obey-campaign:%[4]s-%[2]s] %[3]s'
git -C %[1]s push -q origin main
`, projectDir, ref, name, campTagID(t, tc, projectDir)))
}

// setupLandedDesign is a design with a completed run, primary-linked to
// test-project, with one tagged commit on main. It returns the camp, the
// project, and the design's ref.
func setupLandedDesign(t *testing.T, tc *TestContainer, name string, completed bool) (string, string, string) {
	t.Helper()
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, name)
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	if completed {
		stampCompletedRun(t, tc, campaignPath, "design", "spec")
	} else {
		stampActiveRun(t, tc, campaignPath, "design", "spec")
	}
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--project", "test-project")
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	landTaggedCommit(t, tc, projectDir, ref, "spec-work")
	return campaignPath, projectDir, ref
}

func TestIntegration_FreshLanded_SettledDesignPromptsAndPromotes(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, ref := setupLandedDesign(t, tc, "landed-promote", true)

	run := runInteractive(t, tc, campaignPath, []string{"yes"}, "fresh", "test-project", "--no-push")
	require.Len(t, run.prompts, 1, "exactly one landed prompt:\n%s", run.raw)
	p := run.prompts[0].Prompt
	t.Logf("prompt event:\n%s\n%s", p.Title, p.Description)
	assert.Equal(t, `Design "spec" is implemented. Promote to completed?`, p.Title)
	assert.Contains(t, p.Description, "ID:        design-spec-fixed ("+ref+")")
	assert.Contains(t, p.Description, "Run:       r1 completed")
	assert.Contains(t, p.Description, "Landed:    projects/test-project  1 "+ref+" commit on origin/main")
	assert.Contains(t, run.output, "promoted design-spec-fixed ("+ref+") to completed", run.output)

	gone, err := tc.CheckDirExists(campaignPath + "/workflow/design/spec")
	require.NoError(t, err)
	assert.False(t, gone, "the design must move on Promote")
	audit := tc.Shell(t, "cat "+campaignPath+"/.campaign/workitems/.workitems.jsonl")
	assert.Contains(t, audit, "landed_implementation", "the promote must carry the landed evidence")
	assert.Empty(t, tc.GitOutput(t, campaignPath, "status", "--porcelain", "--", "workflow"), "the move must be committed")
}

func TestIntegration_FreshLanded_ActiveRunDoesNotPrompt(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupLandedDesign(t, tc, "landed-active", false)

	run := runInteractive(t, tc, campaignPath, []string{"no"}, "fresh", "test-project", "--no-push")
	assert.Empty(t, run.prompts, "a design whose run is still active must not be asked about:\n%s", run.raw)
	assert.NotContains(t, run.output, "is implemented")
	stays, err := tc.CheckDirExists(campaignPath + "/workflow/design/spec")
	require.NoError(t, err)
	assert.True(t, stays)
}

func TestIntegration_FreshLanded_SkipIsRememberedUntilNewerWorkLands(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, ref := setupLandedDesign(t, tc, "landed-skip", true)
	marker := campaignPath + "/workflow/design/spec/.workitem"

	first := runInteractive(t, tc, campaignPath, []string{"no"}, "fresh", "test-project", "--no-push")
	require.Len(t, first.prompts, 1, first.raw)
	head := tc.GitOutput(t, projectDir, "rev-parse", "origin/main")
	body, err := tc.ReadFile(marker)
	require.NoError(t, err)
	assert.Contains(t, body, "completion_reviewed_evidence: "+head+"+1", "Skip must record the evidence it declined:\n%s", body)
	assert.Empty(t, tc.GitOutput(t, campaignPath, "status", "--porcelain", "--", "workflow"), "the skip must be committed")

	second := runInteractive(t, tc, campaignPath, []string{"no"}, "fresh", "test-project", "--no-push")
	assert.Empty(t, second.prompts, "the same evidence must not ask again:\n%s", second.raw)

	landTaggedCommit(t, tc, projectDir, ref, "more-work")
	third := runInteractive(t, tc, campaignPath, []string{"no"}, "fresh", "test-project", "--no-push")
	require.Len(t, third.prompts, 1, "a newer landed commit must ask again:\n%s", third.raw)
}

func TestIntegration_FreshLanded_SweepModeNeverAutoPromotesLandedEvidence(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupLandedDesign(t, tc, "landed-sweep-mode", true)
	require.NoError(t, tc.WriteFile(campaignPath+"/.campaign/settings/fresh.yaml", "completed_runs: sweep\nmerged_workitems: prompt\n"))
	commitFixture(t, tc, campaignPath)

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-project", "--no-push")
	require.NoError(t, err, output)
	assert.Contains(t, output, "design-spec-fixed is implemented", output)
	assert.Contains(t, output, "    promote: camp workitem promote design-spec-fixed --target completed", output)

	res := runSweepJSON(t, tc, campaignPath)
	assert.Equal(t, 0, res.Swept, "the sweep must not promote on landed evidence: %+v", res)
	require.Len(t, res.Landed, 1, "%+v", res)
	assert.Equal(t, "settled", res.Landed[0].Verdict)
	stays, err := tc.CheckDirExists(campaignPath + "/workflow/design/spec")
	require.NoError(t, err)
	assert.True(t, stays, "inference evidence never moves a workitem on its own")
}

func TestIntegration_FreshLanded_NonTTYHeldLineAndOff(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupFreshCampaignWithTwoSubmodules(t, tc, "landed-held")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	stampCompletedRun(t, tc, campaignPath, "design", "spec")
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/test-b
git -C %[1]s/projects/test-b worktree add -q -b feat-b %[1]s/projects/worktrees/test-b/feat-b
printf 'wip\n' > %[1]s/projects/worktrees/test-b/feat-b/wip.txt
git -C %[1]s/projects/worktrees/test-b/feat-b add .
git -C %[1]s/projects/worktrees/test-b/feat-b commit -q -m 'wip'
`, campaignPath))
	for _, args := range [][]string{{"--project", "test-a"}, {"--worktree", "projects/worktrees/test-b/feat-b"}} {
		out, err := tc.RunCampInDir(campaignPath, append([]string{"workitem", "link", "design-spec-fixed"}, args...)...)
		require.NoError(t, err, "link: %s", out)
	}
	commitFixture(t, tc, campaignPath)
	landTaggedCommit(t, tc, campaignPath+"/projects/test-a", ref, "a-work")

	output, err := tc.RunCampInDir(campaignPath, "fresh", "test-a", "--no-push")
	require.NoError(t, err, output)
	t.Logf("non-TTY fresh output:\n%s", output)
	assert.Contains(t, output, "design-spec-fixed held: projects/worktrees/test-b/feat-b branch feat-b not merged", output)
	assert.Contains(t, output, "    landed: projects/test-a (1 "+ref+" commit on origin/main)", output)
	assert.Contains(t, output, "    promote anyway: camp workitem promote design-spec-fixed --target completed", output)

	require.NoError(t, tc.WriteFile(campaignPath+"/.campaign/settings/fresh.yaml", "merged_workitems: \"off\"\n"))
	commitFixture(t, tc, campaignPath)
	output, err = tc.RunCampInDir(campaignPath, "fresh", "test-a", "--no-push")
	require.NoError(t, err, output)
	assert.NotContains(t, output, "held:", "merged_workitems: off must print nothing from the landed pass:\n%s", output)
	assert.NotContains(t, output, "is implemented", output)
}

func TestIntegration_FreshLanded_FreshAllAsksOncePerItem(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupFreshCampaignWithTwoSubmodules(t, tc, "landed-all")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	stampCompletedRun(t, tc, campaignPath, "design", "spec")
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	for _, p := range []string{"test-a", "test-b"} {
		wt := "projects/worktrees/" + p + "/feat-" + p
		tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/%[2]s
git -C %[1]s/projects/%[2]s worktree add -q -b feat-%[2]s %[1]s/%[3]s
printf 'work\n' > %[1]s/%[3]s/work.txt
git -C %[1]s/%[3]s add .
git -C %[1]s/%[3]s commit -q -m '[obey-campaign:%[5]s-%[4]s] work on %[2]s'
git -C %[1]s/projects/%[2]s merge -q --no-ff -m 'merge feat-%[2]s' feat-%[2]s
git -C %[1]s/projects/%[2]s push -q origin main
`, campaignPath, p, wt, ref, campTagID(t, tc, campaignPath)))
		out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--worktree", wt)
		require.NoError(t, err, "link: %s", out)
	}
	commitFixture(t, tc, campaignPath)

	run := runInteractive(t, tc, campaignPath, []string{"no", "no"}, "fresh", "all", "--no-push")
	assert.Contains(t, run.output, "recorded merge of feat-test-a on link", run.raw)
	assert.Contains(t, run.output, "recorded merge of feat-test-b on link", run.raw)
	require.Len(t, run.prompts, 1, "one question per workitem however many branches were pruned:\n%s", run.raw)
	assert.Contains(t, run.prompts[0].Prompt.Description, "projects/test-a")
	assert.Contains(t, run.prompts[0].Prompt.Description, "projects/test-b")
}

// D2: direct-to-main work with no branch to prune is still seen.
func TestIntegration_FreshLanded_IntentWithDirectCommitsPrompts(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "landed-intent")
	const ref = "WI-abc123"
	intentPath := campaignPath + "/.campaign/intents/inbox/fix-thing.md"
	require.NoError(t, tc.WriteFile(intentPath, "---\nid: fix-thing-20261202-120000\nref: "+ref+
		"\ntitle: Fix thing\nstatus: inbox\ncreated_at: 2026-12-02T12:00:00Z\ntype: bug\n---\n\n# Fix thing\n"))
	commitFixture(t, tc, campaignPath)
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "fix-thing-20261202-120000", "--project", "test-project")
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)
	landTaggedCommit(t, tc, projectDir, ref, "direct-fix")

	run := runInteractive(t, tc, campaignPath, []string{"yes"}, "fresh", "test-project", "--no-push")
	require.Len(t, run.prompts, 1, "a landed intent must be asked about with no branch pruned:\n%s", run.raw)
	assert.Equal(t, `Intent "Fix thing" is implemented. Move it to done?`, run.prompts[0].Prompt.Title)
	stays, err := tc.CheckFileExists(intentPath)
	require.NoError(t, err)
	assert.False(t, stays, "accepting must move the intent out of inbox:\n%s", run.raw)
}

func TestIntegration_WorkitemSweep_DesignWithNothingLandedAwaitsImplementation(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupFreshCampaignWithSubmodule(t, tc, "landed-awaiting")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	stampCompletedRun(t, tc, campaignPath, "design", "spec")
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--project", "test-project")
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)

	res := runSweepJSON(t, tc, campaignPath)
	require.Len(t, res.Skipped, 1, "a built-nowhere design must stay visible: %+v", res)
	assert.Equal(t, "design_awaits_implementation", res.Skipped[0].Reason)
	assert.Contains(t, res.Skipped[0].Detail, "projects/test-project no WI-")
	assert.Empty(t, res.Landed)

	report, err := tc.RunCampInDir(campaignPath, "workitem", "sweep", "--dry-run")
	require.NoError(t, err, report)
	assert.Contains(t, report, "design-spec-fixed: design awaits implementation: projects/test-project no WI-", report)
}

// setupNestedProtosCampaign is a camp whose project test-project carries a
// submodule at protos, which camp lists as the project test-project@protos.
func setupNestedProtosCampaign(t *testing.T, tc *TestContainer, name string) (string, string) {
	t.Helper()
	campaignPath := "/campaigns/" + name
	protosBare, protosSeed := "/test/"+name+"-protos.git", "/test/"+name+"-protos-seed"
	projectBare, projectSeed := "/test/"+name+"-project.git", "/test/"+name+"-project-seed"
	tc.Shell(t, fmt.Sprintf(`
set -e
for pair in "%[1]s %[2]s" "%[3]s %[4]s"; do
  set -- $pair
  git init -q --bare "$1"
  git clone -q "$1" "$2"
  git -C "$2" config user.email test@test.com
  git -C "$2" config user.name Test
  printf 'seed\n' > "$2/README.md"
  git -C "$2" add .
  git -C "$2" -c commit.gpgsign=false commit -q -m seed
  git -C "$2" branch -M main
  git --git-dir "$1" symbolic-ref HEAD refs/heads/main
done
GIT_ALLOW_PROTOCOL=file git -C %[2]s push -q origin main
GIT_ALLOW_PROTOCOL=file git -C %[4]s submodule add -q %[1]s protos
git -C %[4]s -c commit.gpgsign=false commit -q -m 'add protos'
git -C %[4]s push -q origin main
`, protosBare, protosSeed, projectBare, projectSeed))
	_, err := tc.InitCampaign(campaignPath, name, "product")
	require.NoError(t, err)
	tc.Shell(t, fmt.Sprintf(`
set -e
cd %[1]s
GIT_ALLOW_PROTOCOL=file git submodule add -q %[2]s projects/test-project
GIT_ALLOW_PROTOCOL=file git -C projects/test-project submodule update -q --init --recursive
git -C projects/test-project/protos checkout -q -B main origin/main
git -c commit.gpgsign=false commit -q -m 'Add nested project'
`, campaignPath, projectBare))
	return campaignPath, campaignPath + "/projects/test-project/protos"
}

func TestIntegration_WorkitemSweep_NestedSubmoduleProjectReadsItsCheckout(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, protosDir := setupNestedProtosCampaign(t, tc, "landed-nested")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	stampCompletedRun(t, tc, campaignPath, "design", "spec")
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	wtRel := "projects/worktrees/test-project@protos/feat-p"
	tc.Shell(t, fmt.Sprintf(`
set -e
mkdir -p %[1]s/projects/worktrees/test-project@protos
git -C %[2]s worktree add -q -b feat-p %[1]s/%[3]s
printf 'proto\n' > %[1]s/%[3]s/p.txt
git -C %[1]s/%[3]s add .
git -C %[1]s/%[3]s -c user.email=t@t -c user.name=t -c commit.gpgsign=false commit -q -m '[obey-campaign:%[5]s-%[4]s] proto work'
git -C %[2]s -c user.email=t@t -c user.name=t merge -q --no-ff -m 'merge feat-p' feat-p
GIT_ALLOW_PROTOCOL=file git -C %[2]s push -q origin main
`, campaignPath, protosDir, wtRel, ref, campTagID(t, tc, campaignPath)))
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--worktree", wtRel)
	require.NoError(t, err, "link: %s", out)
	t.Logf("link output:\n%s", out)
	commitFixture(t, tc, campaignPath)

	res := runSweepJSON(t, tc, campaignPath)
	require.Len(t, res.Landed, 1, "%+v", res)
	assert.Equal(t, "settled", res.Landed[0].Verdict,
		"a projects/<name>@<subpath> scope must be read at its submodule, not reported as having no default branch: %+v", res.Landed[0])
}

// An uninitialized submodule is an empty directory inside the camp repo. The
// camp's own tagged commits for the design must not read as the project's
// landed work: the design still awaits implementation.
func TestIntegration_WorkitemSweep_UninitializedProjectIsNotLanded(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, _, _ := setupFreshCampaignWithSubmodule(t, tc, "landed-uninit")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	stampCompletedRun(t, tc, campaignPath, "design", "spec")
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--project", "test-project")
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	tc.Shell(t, fmt.Sprintf(`
set -e
cd %[1]s
printf 'design\n' >> workflow/design/spec/notes.md
git add -A
git -c commit.gpgsign=false commit -q -m '[obey-campaign:%[2]s-%[3]s] write the design doc'
git submodule deinit -q -f projects/test-project
test -d projects/test-project
test -z "$(ls -A projects/test-project)"
`, campaignPath, campTagID(t, tc, campaignPath), ref))

	res := runSweepJSON(t, tc, campaignPath)
	assert.Empty(t, res.Landed, "the camp repo's tags must not settle an uninitialized project: %+v", res)
	require.Len(t, res.Skipped, 1, "%+v", res)
	assert.Equal(t, "design_awaits_implementation", res.Skipped[0].Reason)
	assert.Contains(t, res.Skipped[0].Detail, "projects/test-project not a git checkout")

	report, err := tc.RunCampInDir(campaignPath, "workitem", "sweep", "--dry-run")
	require.NoError(t, err, report)
	t.Logf("dry run:\n%s", report)
	assert.NotContains(t, report, "is implemented", report)
	assert.NotContains(t, report, "projects/test-project projects/test-project", report)
}

// A real checkout whose default branch cannot be found is not the same as a
// directory with nothing to read: finished work there must stay visible as
// held, with the reason and the promote command.
func TestIntegration_WorkitemSweep_CheckoutWithoutDefaultRefIsHeld(t *testing.T) {
	skipIfShort(t)
	tc := GetSharedContainer(t)
	campaignPath, projectDir, _ := setupFreshCampaignWithSubmodule(t, tc, "landed-trunk")
	createSweepWorkitem(t, tc, campaignPath, "design", "spec")
	out, err := tc.RunCampInDir(campaignPath, "workitem", "link", "design-spec-fixed", "--project", "test-project")
	require.NoError(t, err, "link: %s", out)
	commitFixture(t, tc, campaignPath)
	ref := workitemRef(t, tc, campaignPath+"/workflow/design/spec")
	landTaggedCommit(t, tc, projectDir, ref, "spec-work")
	tc.Shell(t, fmt.Sprintf(`
set -e
git -C %[1]s branch -q -m main trunk
git -C %[1]s update-ref -d refs/remotes/origin/HEAD || true
git -C %[1]s update-ref -d refs/remotes/origin/main
! git -C %[1]s rev-parse -q --verify origin/main
`, projectDir))

	report, err := tc.RunCampInDir(campaignPath, "workitem", "sweep", "--dry-run")
	require.NoError(t, err, report)
	t.Logf("dry run:\n%s", report)
	assert.Contains(t, report, "design-spec-fixed held: projects/test-project no default branch ref", report)
	assert.Contains(t, report, "camp workitem promote design-spec-fixed --target completed", report)
}
