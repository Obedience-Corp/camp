package workitem

import (
	"bytes"
	"strings"
	"testing"

	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

func landedTestItem(key string, typ wkitem.WorkflowType, wf *wkitem.WorkItemWorkflow) wkitem.WorkItem {
	return wkitem.WorkItem{Key: key, StableID: key, WorkflowType: typ, RelativePath: "workflow/" + string(typ) + "/" + key, WorkflowMeta: wf}
}

func TestLandedCandidates(t *testing.T) {
	completed := &wkitem.WorkItemWorkflow{LatestRunID: "run-1", LatestRunStatus: "completed"}
	items := []wkitem.WorkItem{
		landedTestItem("done-design", wkitem.WorkflowTypeDesign, completed),
		landedTestItem("quick-fix", "chore", nil),
		landedTestItem("no-loop", "chore", &wkitem.WorkItemWorkflow{}),
		landedTestItem("never-ran", "chore", &wkitem.WorkItemWorkflow{WorkflowID: "wf-1"}),
		landedTestItem("running", wkitem.WorkflowTypeDesign, &wkitem.WorkItemWorkflow{ActiveRunID: "run-2", LatestRunID: "run-1", LatestRunStatus: "completed"}),
		landedTestItem("stopped", wkitem.WorkflowTypeDesign, &wkitem.WorkItemWorkflow{LatestRunID: "run-1", LatestRunStatus: "abandoned"}),
		landedTestItem("fest", wkitem.WorkflowTypeFestival, nil),
		landedTestItem("tier-one", "bug", completed),
		{Key: "idea", StableID: "idea", WorkflowType: wkitem.WorkflowTypeIntent, RelativePath: ".campaign/intents/inbox/idea.md"},
		{Key: "shelved", WorkflowType: "chore", RelativePath: "workflow/chore/.dungeon/completed/shelved"},
		{Key: "recurring", WorkflowType: "chore", RelativePath: "workflow/chore/recurring", Completion: &wkitem.CompletionState{Policy: wkitem.CompletionPolicyRecurring}},
	}
	got := map[string]bool{}
	for _, it := range landedCandidates(items, map[string]bool{"tier-one": true}) {
		got[it.Key] = true
	}
	want := []string{"done-design", "quick-fix", "no-loop", "idea"}
	if len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for _, k := range want {
		if !got[k] {
			t.Errorf("missing candidate %s (got %v)", k, got)
		}
	}
}

func TestLandedCandidates_AskInPathOrder(t *testing.T) {
	items := []wkitem.WorkItem{
		{Key: "b", WorkflowType: wkitem.WorkflowTypeDesign, RelativePath: "workflow/design/skip-me"},
		{Key: "a", WorkflowType: wkitem.WorkflowTypeDesign, RelativePath: "workflow/design/promote-me"},
	}
	got := landedCandidates(items, nil)
	if len(got) != 2 || got[0].Key != "a" || got[1].Key != "b" {
		t.Errorf("order = %+v, want promote-me then skip-me", got)
	}
}

func scopeIn(path string, state landed.ScopeState, reason string) landed.Scope {
	return landed.Scope{Link: links.Link{Scope: links.LinkScope{Path: path}}, Repo: path, State: state, Reason: reason}
}

func TestLandedOutcomeFor(t *testing.T) {
	completed := &wkitem.WorkItemWorkflow{LatestRunID: "run-1", LatestRunStatus: "completed"}
	design := landedTestItem("d", wkitem.WorkflowTypeDesign, completed)
	declined := design
	declined.Completion = &wkitem.CompletionState{Policy: wkitem.CompletionPolicyReview, ReviewedEvidence: "abc"}
	settled := landed.Verdict{State: landed.VerdictSettled, Evidence: "abc", Scopes: []landed.Scope{scopeIn("projects/a", landed.ScopeSettled, "1 commit")}}
	newer := settled
	newer.Evidence = "def"
	partlyOpen := landed.Verdict{State: landed.VerdictOpen, Scopes: []landed.Scope{scopeIn("projects/a", landed.ScopeSettled, ""), scopeIn("projects/b", landed.ScopeOpen, "")}}
	nothingLanded := landed.Verdict{State: landed.VerdictOpen, Scopes: []landed.Scope{scopeIn("projects/b", landed.ScopeOpen, "")}}
	unknown := landed.Verdict{State: landed.VerdictUnknown, Scopes: []landed.Scope{scopeIn("projects/b", landed.ScopeUnknown, "")}}
	unread := landed.Verdict{State: landed.VerdictUnknown, Scopes: []landed.Scope{{Link: links.Link{Scope: links.LinkScope{Path: "projects/b"}}, Repo: "projects/b", State: landed.ScopeUnknown, Reason: "not a git checkout", NotCheckout: true}}}
	unreadPartly := unread
	unreadPartly.Scopes = append([]landed.Scope{scopeIn("projects/a", landed.ScopeSettled, "")}, unread.Scopes...)
	unlinked := landed.Verdict{State: landed.VerdictUnlinked}

	tests := []struct {
		name string
		item wkitem.WorkItem
		v    landed.Verdict
		want landedOutcome
	}{
		{"settled asks", design, settled, landedAsk},
		{"declined at the same evidence is silent", declined, settled, landedSilent},
		{"newer evidence asks again", declined, newer, landedAsk},
		{"open with something landed is held", design, partlyOpen, landedHeld},
		{"open with nothing landed is ordinary work", landedTestItem("c", "chore", completed), nothingLanded, landedSilent},
		{"a design whose run completed with nothing landed awaits implementation", design, nothingLanded, landedAwaiting},
		{"a design without a completed run and nothing landed says nothing", landedTestItem("d", wkitem.WorkflowTypeDesign, nil), nothingLanded, landedSilent},
		{"unknown is held", design, unknown, landedHeld},
		{"a non-checkout project with nothing landed says nothing", landedTestItem("c", "chore", completed), unread, landedSilent},
		{"a design with a non-checkout project and nothing landed awaits implementation", design, unread, landedAwaiting},
		{"a non-checkout project beside landed work is held", design, unreadPartly, landedHeld},
		{"unlinked design with a completed run", design, unlinked, landedUnlinked},
		{"unlinked design without a completed run", landedTestItem("d", wkitem.WorkflowTypeDesign, nil), unlinked, landedSilent},
		{"unlinked chore says nothing", landedTestItem("c", "chore", completed), unlinked, landedSilent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := landedOutcomeFor(tt.item, tt.v); got != tt.want {
				t.Errorf("outcome = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLandedJSONEntries_DesignsWithNothingLandedAreSkips(t *testing.T) {
	completed := &wkitem.WorkItemWorkflow{LatestRunID: "run-1", LatestRunStatus: "completed"}
	design := landedTestItem("d", wkitem.WorkflowTypeDesign, completed)
	awaiting := landedItem{item: design, runID: "run-1", outcome: landedAwaiting, verdict: landed.Verdict{State: landed.VerdictOpen,
		Scopes: []landed.Scope{scopeIn("projects/worktrees/obey/x", landed.ScopeOpen, "branch x not merged")}}}
	unlinked := landedItem{item: design, outcome: landedUnlinked, verdict: landed.Verdict{State: landed.VerdictUnlinked}}
	entries, skipped := landedJSONEntries(landedPlan{items: []landedItem{awaiting, unlinked}}, nil)
	if len(entries) != 0 || len(skipped) != 2 {
		t.Fatalf("entries=%+v skipped=%+v", entries, skipped)
	}
	if skipped[0].Reason != wkitem.SkipDesignAwaitsImplementation || !strings.Contains(skipped[0].Detail, "projects/worktrees/obey/x branch x not merged") {
		t.Errorf("awaiting skip = %+v", skipped[0])
	}
	if skipped[1].Reason != wkitem.SkipDesignUnlinked {
		t.Errorf("unlinked skip = %+v", skipped[1])
	}
}

func TestResolveLandedMode_NeverAutomatic(t *testing.T) {
	tests := []struct {
		configured string
		canAsk     bool
		want       string
	}{
		{FreshSweepModeOff, true, FreshSweepModeOff},
		{FreshSweepModePrompt, true, FreshSweepModePrompt},
		{FreshSweepModePrompt, false, FreshSweepModeReport},
		{FreshSweepModeReport, true, FreshSweepModeReport},
		{FreshSweepModeSweep, true, FreshSweepModeReport},
	}
	for _, tt := range tests {
		if got := resolveLandedMode(tt.configured, tt.canAsk); got != tt.want {
			t.Errorf("resolveLandedMode(%q, %v) = %q, want %q", tt.configured, tt.canAsk, got, tt.want)
		}
	}
}

func TestWriteLandedReport_HeldAndImplementedLines(t *testing.T) {
	item := landedTestItem("design-pi", wkitem.WorkflowTypeDesign, nil)
	item.SourceMetadata = map[string]any{"ref": "WI-c698b0"}
	held := landedItem{item: item, outcome: landedHeld, verdict: landed.Verdict{State: landed.VerdictOpen, Scopes: []landed.Scope{
		scopeIn("projects/pi-go-sdk", landed.ScopeSettled, "3 WI-c698b0 commits on origin/main"),
		scopeIn("projects/worktrees/obey/pi-provider", landed.ScopeOpen, "branch pi-provider not merged"),
	}}}
	var buf bytes.Buffer
	if err := writeLandedReport(&buf, landedPlan{items: []landedItem{held}}, true); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"design-pi held: projects/worktrees/obey/pi-provider branch pi-provider not merged",
		"    landed: projects/pi-go-sdk (3 WI-c698b0 commits on origin/main)",
		"    promote anyway: camp workitem promote design-pi --target completed",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("report missing %q:\n%s", want, buf.String())
		}
	}

	ask := landedItem{item: item, outcome: landedAsk, verdict: landed.Verdict{State: landed.VerdictSettled, Scopes: held.verdict.Scopes[:1]}}
	buf.Reset()
	if err := writeLandedReport(&buf, landedPlan{items: []landedItem{ask}}, false); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Errorf("an item about to be asked must not also be listed:\n%s", buf.String())
	}
	if err := writeLandedReport(&buf, landedPlan{items: []landedItem{ask}}, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "is implemented") || !strings.Contains(buf.String(), "    promote: camp workitem promote design-pi --target completed") {
		t.Errorf("report-mode implemented line:\n%s", buf.String())
	}
}

func TestLandedPrompt_TitleAndDescription(t *testing.T) {
	item := landedTestItem("design-pi", wkitem.WorkflowTypeDesign, nil)
	item.Title = "Pi harness Go SDK adapter"
	item.SourceMetadata = map[string]any{"ref": "WI-c698b0"}
	it := landedItem{item: item, runID: "run-20261201T232144Z", verdict: landed.Verdict{State: landed.VerdictSettled, Scopes: []landed.Scope{
		scopeIn("projects/pi-go-sdk", landed.ScopeSettled, "3 WI-c698b0 commits on origin/main"),
		{Link: links.Link{Scope: links.LinkScope{Path: "projects/worktrees/obey/pi-provider"}}, Repo: "projects/obey", State: landed.ScopeSettled, Reason: "branch pi-provider merged 2026-12-04"},
	}}}
	if got := landedPromptTitle(item); got != `Design "Pi harness Go SDK adapter" is implemented. Promote to completed?` {
		t.Errorf("title = %q", got)
	}
	want := strings.Join([]string{
		"ID:        design-pi (WI-c698b0)",
		"Directory: workflow/design/design-pi",
		"Run:       run-20261201T232144Z completed",
		"Landed:    projects/pi-go-sdk  3 WI-c698b0 commits on origin/main",
		"           projects/obey       branch pi-provider merged 2026-12-04",
	}, "\n")
	if got := landedPromptDescription(it); got != want {
		t.Errorf("description:\n%s\nwant:\n%s", got, want)
	}
	idea := wkitem.WorkItem{StableID: "idea-1", Title: "Fix", WorkflowType: wkitem.WorkflowTypeIntent}
	if got := landedPromptTitle(idea); got != `Intent "Fix" is implemented. Move it to done?` {
		t.Errorf("intent title = %q", got)
	}
	if got := landedPromoteCommand(idea); !strings.HasPrefix(got, "camp intent move idea-1 done --reason") {
		t.Errorf("intent promote command = %q", got)
	}
}
