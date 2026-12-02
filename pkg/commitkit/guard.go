package commitkit

import (
	"context"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/stageguard"
)

// The staging guard's public surface, re-exported for consumers outside this
// module. fest is a separate module and cannot import camp's internal/
// packages, so this file is the contract it codes against; only the
// implementation lives behind it.
//
// Almost none of this needs calling. The guard runs inside git.Stage, which
// every camp staging path funnels through, and it resolves its own thresholds
// from repoPath. A consumer that stages through Stage, StageAll, StageFiles,
// or CommitAll therefore inherits the guard from a camp version bump with no
// code change at all. What is here is for the cases that want to look before
// staging, or to render violations their own way.
//
// The queue's own contract lives next door in drain.go. Same shape and same
// reason: Stage, StageAll, StageFiles, and Commit already wait for camp's
// deferred commits, so a consumer inherits the ordering guarantee from a
// version bump; DrainJobs is exported for the callers that want to wait
// explicitly, or to see the timeout.

// GuardLimits is the staging policy for one repository: per-file size
// threshold, bulk trigger, allowlist, and the mode of each guard.
//
// It is an alias rather than a distinct type, so the values a consumer builds
// and the values the guard returns are the same type and camp never converts
// between them.
type GuardLimits = stageguard.GuardLimits

// GuardViolation is one finding from the guard: an over-threshold file, a
// tracked file that grew past the threshold, or a bulk directory.
//
// Violations are data, not an error string to parse. Camp's CLI renders them
// one way and a consumer is free to render them another; both switch on Kind
// rather than matching text.
type GuardViolation = stageguard.GuardViolation

// DirTally is one directory's share of a Bulk violation, as listed in its
// CleanDirs.
type DirTally = stageguard.DirTally

// ViolationKind distinguishes which guard produced a violation. Each kind
// carries a different remedy, so consumers switch on it to decide what to say.
type ViolationKind = stageguard.ViolationKind

// The violation kinds a consumer can encounter.
const (
	// OverThreshold is an untracked file above the size threshold. At a
	// campaign root camp declares an artifact root for it and excludes it;
	// inside a project camp excludes it and asks, because an artifact root
	// would keep the bytes off the project's remote.
	OverThreshold = stageguard.OverThreshold
	// Bulk is many untracked files under one directory. It blocks: camp
	// cannot tell a vendor tree that wants gitignore from a photo library
	// that wants an artifact root.
	Bulk = stageguard.Bulk
	// TrackedGrowth is a tracked file whose new content crossed the
	// threshold. It is always reported and never excluded, because splitting
	// one file's history between git and an artifact root is never correct.
	TrackedGrowth = stageguard.TrackedGrowth
	// NestedRepo is an untracked directory that is itself a git repository
	// and is not declared in .gitmodules. It is excluded: staging it records
	// a submodule reference with no url, which makes every later `git
	// submodule` call in the repository and its clones fail.
	NestedRepo = stageguard.NestedRepo
)

// StageOutcome is what the guard did during a staging operation: which files it
// kept out of the index, which it staged but flagged, and whether it was able to
// run at all.
//
// A consumer that stages through StageAll or StageFiles gets the protection but
// not this, which is the silent half: camp excludes a file, the commit succeeds,
// and nothing in the consumer's output says a file the user expected is not in
// it. Use StageAllWithOutcome or StageFilesWithOutcome to see it, and render it
// however suits the consumer.
type StageOutcome = git.StageOutcome

// GuardBlockedError reports that the guard refused a staging operation.
//
// Exported so a consumer can distinguish a refusal from an ordinary git failure
// with errors.As rather than by matching message text. It carries the
// violations as typed data for the same reason.
type GuardBlockedError = git.GuardBlockedError

// StageOptions carries per-invocation overrides of the guard's decision.
//
// CommitLarge is the consumer-facing "no, this file belongs in git": camp's
// own commit command threads --commit-large through this same override, and a
// consumer's equivalent flag arrives here via StageAllWithOptions. An alias
// for the same reason as every type above: the override a consumer builds is
// the override the guard reads, with no conversion between them.
type StageOptions = git.StageOptions

// Mode is a guard's configured behavior.
type Mode = stageguard.Mode

// The guard modes. ModeAuto applies to the large-file guard only; the bulk
// guard accepts ModeBlock or ModeOff, since there is no inference camp could
// make on its behalf. ModeExclude applies to the nested-repository guard only,
// where excluding is already the complete remedy and nothing is declared.
const (
	ModeAuto    = stageguard.ModeAuto
	ModeExclude = stageguard.ModeExclude
	ModeBlock   = stageguard.ModeBlock
	ModeOff     = stageguard.ModeOff
)

// CheckStaging reports what a stage-everything operation in repoPath would add
// that the guard would act on. It is stat-only: nothing is opened or hashed.
//
// This is a preflight call, and ordinary staging does not need it. Stage,
// StageAll, and StageFiles already run the guard internally with limits
// resolved from repoPath, so a consumer that only wants the protection should
// call nothing. Use CheckStaging to ask "what would happen here" without
// staging, or to render the findings before deciding.
//
// The limits passed here override the ones resolution would produce for
// repoPath. To ask under the repository's own configured policy, get them from
// ResolveLimits first.
func CheckStaging(ctx context.Context, repoPath string, limits GuardLimits) ([]GuardViolation, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return git.CheckStaging(ctx, repoPath, limits)
}

// ResolveLimits loads the guard policy that applies to repoPath, merging
// campaign and per-project configuration over camp's shipped defaults. Outside
// a campaign it returns the project-scope defaults, since a bare git repo is
// closer to a project than to a campaign root.
//
// Pair it with CheckStaging to preflight under the repository's real policy.
func ResolveLimits(ctx context.Context, repoPath string) (GuardLimits, error) {
	if ctx.Err() != nil {
		return GuardLimits{}, ctx.Err()
	}
	return stageguard.ResolveLimits(ctx, repoPath)
}
