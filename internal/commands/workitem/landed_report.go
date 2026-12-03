package workitem

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/Obedience-Corp/camp/internal/ui"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/landed"
)

// workitemLandedEntry is one landed-pass line in camp workitem sweep --json.
type workitemLandedEntry struct {
	ID       string                `json:"id"`
	Ref      string                `json:"ref,omitempty"`
	Type     string                `json:"type"`
	From     string                `json:"from"`
	Verdict  string                `json:"verdict"`
	Evidence string                `json:"evidence,omitempty"`
	RunID    string                `json:"run_id,omitempty"`
	Scopes   []workitemLandedScope `json:"scopes,omitempty"`
	Promote  string                `json:"promote"`
}

type workitemLandedScope struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	Reason string `json:"reason"`
}

// landedJSONEntries returns the landed entries, and adds each unlinked design
// to skipped under design_unlinked: it is a reported non-move, not evidence.
func landedJSONEntries(plan landedPlan, skipped []workitemSweepSkip) ([]workitemLandedEntry, []workitemSweepSkip) {
	var out []workitemLandedEntry
	for _, it := range plan.items {
		if reason, detail, ok := landedSkip(it); ok {
			skipped = append(skipped, workitemSweepSkip{
				ID: wkitem.LinkWorkitemID(&it.item), Ref: refOfItem(it.item), Type: string(it.item.WorkflowType),
				From: filepath.ToSlash(it.item.RelativePath), Reason: reason, Detail: detail, RunID: it.runID,
			})
			continue
		}
		e := workitemLandedEntry{
			ID: wkitem.LinkWorkitemID(&it.item), Ref: refOfItem(it.item), Type: string(it.item.WorkflowType),
			From: filepath.ToSlash(it.item.RelativePath), Verdict: string(it.verdict.State),
			Evidence: it.verdict.Evidence, RunID: it.runID, Promote: landedPromoteCommand(it.item),
		}
		for _, s := range it.verdict.Scopes {
			e.Scopes = append(e.Scopes, workitemLandedScope{Path: s.Link.Scope.Path, State: string(s.State), Reason: s.Reason})
		}
		out = append(out, e)
	}
	return out, skipped
}

// landedSkip is the reported non-move for designs the landed pass cannot
// offer: none of their linked work has landed, or nothing is linked.
func landedSkip(it landedItem) (string, string, bool) {
	switch it.outcome {
	case landedUnlinked:
		return wkitem.SkipDesignUnlinked, unlinkedDesignDetail(it.item), true
	case landedAwaiting:
		return wkitem.SkipDesignAwaitsImplementation, awaitingDesignDetail(it), true
	}
	return "", "", false
}

func awaitingDesignDetail(it landedItem) string {
	parts := make([]string, 0, len(it.verdict.Scopes))
	for _, s := range it.verdict.Scopes {
		parts = append(parts, s.Link.Scope.Path+" "+s.Reason)
	}
	return "design awaits implementation: " + strings.Join(parts, "; ")
}

func unlinkedDesignDetail(item wkitem.WorkItem) string {
	return "the run completed and no project is linked; link a project or promote: " + landedPromoteCommand(item)
}

// landedPromoteCommand is the copy-pasteable command that does what Promote
// would: an intent moves to done, anything else to dungeon/completed.
func landedPromoteCommand(item wkitem.WorkItem) string {
	if item.WorkflowType == wkitem.WorkflowTypeIntent {
		return fmt.Sprintf("camp intent move %s done --reason %q", wkitem.LinkWorkitemID(&item), landedIntentReason)
	}
	return promoteCommandFor(item)
}

const landedIntentReason = "implementation landed on the default branch"

func landedLabel(item wkitem.WorkItem) string {
	id := wkitem.LinkWorkitemID(&item)
	if ref := refOfItem(item); ref != "" && ref != id {
		return id + " (" + ref + ")"
	}
	return id
}

// writeLandedReport prints every listed item. Held and unlinked items are the
// same in every mode; settled items get a line only when nobody is asked.
func writeLandedReport(out io.Writer, plan landedPlan, includeAsk bool) error {
	for _, it := range plan.items {
		var err error
		switch it.outcome {
		case landedAsk:
			if includeAsk {
				err = writeLandedImplemented(out, it)
			}
		case landedHeld:
			err = writeLandedHeld(out, it)
		case landedUnlinked, landedAwaiting:
			_, detail, _ := landedSkip(it)
			_, err = fmt.Fprintf(out, "%s %s: %s\n", ui.InfoIcon(), wkitem.LinkWorkitemID(&it.item), detail)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func writeLandedImplemented(out io.Writer, it landedItem) error {
	lines := []string{fmt.Sprintf("%s %s is implemented", ui.InfoIcon(), wkitem.LinkWorkitemID(&it.item))}
	lines = append(lines, scopeLines("landed", it.verdict.ScopesIn(landed.ScopeSettled))...)
	lines = append(lines, "    promote: "+landedPromoteCommand(it.item))
	_, err := fmt.Fprintln(out, strings.Join(lines, "\n"))
	return err
}

func writeLandedHeld(out io.Writer, it landedItem) error {
	holding := append(it.verdict.ScopesIn(landed.ScopeOpen), it.verdict.ScopesIn(landed.ScopeUnknown)...)
	if len(holding) == 0 {
		return nil
	}
	first := holding[0]
	lines := []string{fmt.Sprintf("%s %s held: %s %s", ui.InfoIcon(), wkitem.LinkWorkitemID(&it.item), first.Link.Scope.Path, first.Reason)}
	for _, s := range holding[1:] {
		lines = append(lines, fmt.Sprintf("    held: %s %s", s.Link.Scope.Path, s.Reason))
	}
	lines = append(lines, scopeLines("landed", it.verdict.ScopesIn(landed.ScopeSettled))...)
	lines = append(lines, "    promote anyway: "+landedPromoteCommand(it.item))
	_, err := fmt.Fprintln(out, strings.Join(lines, "\n"))
	return err
}

func scopeLines(label string, scopes []landed.Scope) []string {
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		out = append(out, fmt.Sprintf("    %s: %s (%s)", label, s.Link.Scope.Path, s.Reason))
	}
	return out
}
