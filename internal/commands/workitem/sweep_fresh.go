package workitem

import (
	"context"
	"io"
	"time"

	"github.com/spf13/cobra"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/triage"
	"github.com/Obedience-Corp/camp/internal/ui"
	"github.com/Obedience-Corp/camp/internal/ui/interaction"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
)

func reportWorkitemSweep(ctx context.Context, cmd *cobra.Command, opts sweepOptions, work *sweepWork, plan landedPlan, result *workitemSweepResult) error {
	if opts.JSON {
		fillSweepPlan(work.root, work.actionable, result)
		return emitSweepResult(cmd, result, true)
	}
	if opts.DryRun {
		fillSweepPlan(work.root, work.actionable, result)
		if err := emitSweepResultWithNotice(ctx, cmd, work, result); err != nil {
			return err
		}
	} else if err := emitSweepReport(ctx, cmd.OutOrStdout(), work); err != nil {
		return err
	}
	return writeLandedReport(cmd.OutOrStdout(), plan, true)
}

// sweepLandedMode: the command honors merged_workitems off, asks only with
// --prompt on a terminal, and otherwise reports. It never promotes on its own.
func sweepLandedMode(ctx context.Context, opts sweepOptions, terminal bool) (string, error) {
	configured, err := configuredLandedMode(ctx)
	if err != nil {
		return "", err
	}
	if configured == FreshSweepModeOff {
		return FreshSweepModeOff, nil
	}
	return resolveLandedMode(FreshSweepModePrompt, opts.Prompt && terminal && !opts.JSON && !opts.DryRun), nil
}

// RunFreshSweep runs the tier-1 workitem sweep and then the landed pass for
// camp fresh, from one discovery. runsMode is completed_runs: "prompt" asks
// per workitem on a terminal and reports otherwise, "report" prints the banner
// and reasons, "sweep" promotes automatically, "off" skips tier 1.
// landedMode is merged_workitems: "prompt" or "report" (never automatic), or
// "off", which reads no git at all. When both are off nothing is discovered.
func RunFreshSweep(ctx context.Context, out io.Writer, runsMode, landedMode string) error {
	canAsk := ui.IsTerminal() || interaction.Available(ctx)
	runsMode = resolveSweepMode(runsMode, canAsk, false, false)
	landedMode = resolveLandedMode(landedMode, canAsk)
	if runsMode == FreshSweepModeOff && landedMode == FreshSweepModeOff {
		return nil
	}

	work, err := resolveSweepWork(ctx, runsMode, landedMode != FreshSweepModeOff)
	if err != nil {
		return err
	}
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	cmd.SetOut(out)
	cmd.SetErr(out)

	var runsErr error
	if runsMode != FreshSweepModeOff {
		var cancelled bool
		cancelled, runsErr = runFreshTierOne(ctx, cmd, work, runsMode)
		landedMode = askUnlessCancelled(landedMode, cancelled)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	plan, err := planLandedFor(ctx, work, landedMode)
	if err == nil {
		err = runLandedPass(ctx, cmd, work.cfg, work.root, plan, landedMode)
	}
	if runsErr != nil {
		return runsErr
	}
	return err
}

// runFreshTierOne reports whether the person cancelled a prompt.
func runFreshTierOne(ctx context.Context, cmd *cobra.Command, work *sweepWork, mode string) (bool, error) {
	out := cmd.OutOrStdout()
	if len(work.actionable) == 0 && len(work.skipped) == 0 {
		// Nothing to sweep, but camp fresh is still a high-traffic surface:
		// print the stale-triage notice when there is one.
		return false, triage.WriteBanner(ctx, out, work.root, time.Now())
	}
	switch mode {
	case FreshSweepModeReport:
		return false, emitSweepReport(ctx, out, work)
	case FreshSweepModePrompt:
		return runSweepPrompt(ctx, cmd, work)
	}

	result := newSweepResult(false, len(work.actionable))
	fillSweepSkips(work, &result)
	sweepErr := executeSweepCandidates(ctx, cmd, work.cfg, work.root, work.actionable, &result)
	if err := emitSweepResult(cmd, &result, false); err != nil {
		return false, err
	}
	if sweepErr != nil {
		return false, sweepErr
	}
	if result.Failed > 0 {
		return false, camperrors.Newf("%d workitem(s) failed to sweep", result.Failed)
	}
	return false, nil
}

// askUnlessCancelled lists instead of asking once someone pressed Ctrl+C.
func askUnlessCancelled(mode string, cancelled bool) string {
	if cancelled && mode == FreshSweepModePrompt {
		return FreshSweepModeReport
	}
	return mode
}

func designsAwaitingLanded(designs []wkitem.SweepCandidate) []wkitem.SweepSkip {
	out := make([]wkitem.SweepSkip, 0, len(designs))
	for _, d := range designs {
		out = append(out, wkitem.SweepSkip{
			Item:   d.Item,
			Reason: wkitem.SkipDesignAwaitsImplementation,
			Detail: "a design is done when its linked work lands, and merged_workitems is off; run " + promoteCommandFor(d.Item) + " once it is built",
			RunID:  d.RunID,
		})
	}
	return out
}
