package cmdutil

import (
	"fmt"
	"io"
	"strings"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/stageguard"
	"github.com/Obedience-Corp/camp/internal/ui"
)

// Remedies a bulk refusal can offer, named for `camp commit --json`.
const (
	BulkRemedyGitignore   = "gitignore"
	BulkRemedyDeclare     = "artifacts_add"
	BulkRemedyCommitLarge = "commit_large"
	BulkRemedyGuardOff    = "bulk_guard_off"
)

// BulkAdvice is what a bulk refusal tells the user to do, kept as data so the
// text report and `camp commit --json` name the same folders and remedies.
type BulkAdvice struct {
	// Violation is the heaviest bulk finding in the refusal.
	Violation stageguard.GuardViolation
	// Files and Bytes total every bulk finding in the refusal.
	Files int
	Bytes int64
	// Targets are the directories the gitignore and declare remedies name.
	// Empty when no directory can be ignored or declared without hiding
	// tracked work or leaving the commit blocked.
	Targets []string
	// Declare is true when `camp artifacts add` is offered for Targets. It is
	// withheld when a target sits inside an already declared root, because a
	// second declaration there would nest one root inside another.
	Declare bool
}

// NewBulkAdvice decides the remedies for a bulk refusal.
func NewBulkAdvice(repoPath string, violations []stageguard.GuardViolation) BulkAdvice {
	var advice BulkAdvice
	for _, v := range violations {
		advice.Files += v.Count
		advice.Bytes += v.TotalBytes
		if v.Count > advice.Violation.Count {
			advice.Violation = v
		}
	}
	worst := advice.Violation
	switch {
	case !worst.PrefixTracked:
		advice.Targets = []string{worst.CommonPrefix}
		advice.Declare = true
	case worst.CleanDirsClear:
		declared := git.DeclaredArtifactRoots(repoPath)
		advice.Declare = true
		for _, dir := range worst.CleanDirs {
			advice.Targets = append(advice.Targets, dir.Path)
			if insideAnyRoot(dir.Path, declared) {
				advice.Declare = false
			}
		}
	}
	return advice
}

// Remedies lists the remedies the report offers, in the order it prints them.
func (a BulkAdvice) Remedies() []string {
	var remedies []string
	if len(a.Targets) > 0 {
		remedies = append(remedies, BulkRemedyGitignore)
		if a.Declare {
			remedies = append(remedies, BulkRemedyDeclare)
		}
	}
	return append(remedies, BulkRemedyCommitLarge, BulkRemedyGuardOff)
}

func insideAnyRoot(dir string, roots []string) bool {
	for _, root := range roots {
		if dir == root || strings.HasPrefix(dir, root+"/") {
			return true
		}
	}
	return false
}

func renderBulkRefusal(out io.Writer, blocked *git.GuardBlockedError, commandName string) {
	advice := NewBulkAdvice(blocked.RepoPath, blocked.Violations)
	worst := advice.Violation

	_, _ = fmt.Fprintf(out, "Error: %s untracked files (%s) would be committed\n\n",
		ui.FormatCount(advice.Files), ui.FormatBytes(advice.Bytes))
	if worst.PrefixTracked {
		_, _ = fmt.Fprintf(out, "  %s/   %s files, %s, beside files git already tracks\n\n",
			worst.CommonPrefix, ui.FormatCount(worst.Count), ui.FormatBytes(worst.TotalBytes))
		renderCleanDirs(out, advice)
	} else {
		_, _ = fmt.Fprintf(out, "  %s/   %s files, %s\n\n",
			worst.CommonPrefix, ui.FormatCount(worst.Count), ui.FormatBytes(worst.TotalBytes))
	}

	if len(advice.Targets) == 0 {
		_, _ = fmt.Fprintf(out, "Nothing was staged. Ignoring or declaring %s/ would hide or split its tracked files:\n\n",
			worst.CommonPrefix)
	} else {
		_, _ = fmt.Fprintf(out, "Nothing was staged. Camp does not guess on bulk directories:\n\n")
	}
	// The remedies interpolate detected paths. No directory name is hardcoded
	// anywhere in the logic or the copy: size and shape decide, never a name
	// camp was taught to recognize.
	ignoreLabel, declareLabel := "gitignore it", "keep and sync it"
	if len(advice.Targets) > 1 {
		ignoreLabel, declareLabel = "gitignore them", "keep and sync them"
	}
	for i, target := range advice.Targets {
		_, _ = fmt.Fprintf(out, "  %-18s  echo '%s/' >> .gitignore\n", firstOnly(i, ignoreLabel), target)
	}
	if advice.Declare {
		for i, target := range advice.Targets {
			_, _ = fmt.Fprintf(out, "  %-18s  camp artifacts add %s\n", firstOnly(i, declareLabel), quotePath(target))
		}
	}
	_, _ = fmt.Fprintf(out, "  commit it anyway    %s --commit-large -m \"...\"\n", commandName)
	_, _ = fmt.Fprintf(out, "  turn the guard off  camp settings set local.commit.guards.bulk off\n")
}

// renderCleanDirs lists the folders under a tracked prefix that hold no
// tracked files, and says whether setting them aside clears the guard.
func renderCleanDirs(out io.Writer, advice BulkAdvice) {
	worst := advice.Violation
	if len(worst.CleanDirs) == 0 {
		_, _ = fmt.Fprintf(out, "  Every folder holding these files also holds tracked files.\n\n")
		return
	}
	width := 0
	for _, dirs := range [][]stageguard.DirTally{worst.CleanDirs, worst.OtherCleanDirs} {
		for _, dir := range dirs {
			width = max(width, len(dir.Path)+1)
		}
	}
	_, _ = fmt.Fprintf(out, "  Folders with nothing tracked:\n")
	moved := 0
	for _, dir := range worst.CleanDirs {
		moved += dir.Count
		renderDirTally(out, dir, width)
	}
	if !worst.CleanDirsClear {
		_, _ = fmt.Fprintf(out, "  Setting every such folder aside would still leave the commit over the limit.\n\n")
		return
	}
	_, _ = fmt.Fprintf(out, "  The other %s new files under %s/ stay under the limit and would be committed.\n",
		ui.FormatCount(worst.Count-moved), worst.CommonPrefix)
	if len(worst.OtherCleanDirs) > 0 {
		_, _ = fmt.Fprintf(out, "  These among them are also new with nothing tracked, and are committed unless you set them aside too:\n")
		for _, dir := range worst.OtherCleanDirs {
			renderDirTally(out, dir, width)
		}
	}
	_, _ = fmt.Fprintln(out)
}

func renderDirTally(out io.Writer, dir stageguard.DirTally, width int) {
	_, _ = fmt.Fprintf(out, "    %-*s   %s files, %s\n",
		width, dir.Path+"/", ui.FormatCount(dir.Count), ui.FormatBytes(dir.Bytes))
}

func firstOnly(i int, label string) string {
	if i == 0 {
		return label
	}
	return ""
}
