package fresh

import (
	"context"
	"fmt"
	"os"

	"github.com/Obedience-Corp/camp/internal/commands/workitem"
	"github.com/Obedience-Corp/camp/internal/config"
	"github.com/Obedience-Corp/camp/internal/ui"
)

// runCampaignWorkitemSweep runs the tier-1 workitem sweep and the landed pass
// exactly once per camp fresh invocation, at the campaign root, after every
// project cycle has recorded its merge facts. It is called from the top-level
// fresh handlers (single-project RunE and runFreshBatch), never from
// executeFresh, so an item is asked about once however many of its branches
// were pruned.
//
// completed_runs drives tier 1 ("off" skips it); merged_workitems drives the
// landed pass ("off" reads no git). A dry-run fresh downgrades both to report.
// A failure is reported and never fails the fresh run, hence no return value.
func runCampaignWorkitemSweep(ctx context.Context, cfg *config.FreshConfig, dryRun bool) {
	runs, landed := cfg.ResolveFreshCompletedRuns(), cfg.ResolveFreshMergedWorkitems()
	if dryRun {
		runs, landed = reportUnlessOff(runs), reportUnlessOff(landed)
	}
	if err := workitem.RunFreshSweep(ctx, os.Stdout, runs, landed); err != nil {
		fmt.Fprintf(os.Stderr, "%s workitem sweep reported an issue (fresh continues): %v\n", ui.WarningIcon(), err)
	}
}

func reportUnlessOff(mode string) string {
	if mode == workitem.FreshSweepModeOff {
		return mode
	}
	return workitem.FreshSweepModeReport
}
