package cmdutil

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/stageguard"
	"github.com/Obedience-Corp/camp/internal/ui"
)

// RenderGuardRefusal writes the full report for a guard refusal, in place of
// the one-line error a caller would otherwise print.
//
// A refusal is the one moment the package spends the user's attention, so it
// has to pay for it: what was found, where, that nothing was staged, and the
// three ways out. A bare "staging refused" would leave the user to discover
// all of that themselves.
//
// It reports whether it rendered, so the caller can suppress the ordinary
// error print rather than showing both.
func RenderGuardRefusal(out io.Writer, err error, commandName string) bool {
	var blocked *git.GuardBlockedError
	if !errors.As(err, &blocked) {
		return false
	}
	switch blocked.Kind {
	case stageguard.Bulk:
		renderBulkRefusal(out, blocked, commandName)
	case stageguard.NestedRepo:
		renderNestedRepoRefusal(out, blocked, commandName)
	default:
		renderLargeFileRefusal(out, blocked, commandName)
	}
	return true
}

// renderNestedRepoRefusal writes the report for commit.guards.nested_repos set
// to block, where nothing was staged at all.
func renderNestedRepoRefusal(out io.Writer, blocked *git.GuardBlockedError, commandName string) {
	_, _ = fmt.Fprintf(out, "Error: %s not declared in .gitmodules would be committed\n\n",
		pluralRepos(len(blocked.Violations)))
	for _, v := range blocked.Violations {
		head := v.Head
		if head == "" {
			head = "no commits"
		}
		_, _ = fmt.Fprintf(out, "  %s   %s\n", v.Path, head)
	}
	_, _ = fmt.Fprintf(out, "\nNothing was staged. commit.guards.nested_repos is set to block:\n\n")
	for _, v := range blocked.Violations {
		_, _ = fmt.Fprintf(out, "  make it a submodule   git submodule add <url> %s\n", v.Path)
	}
	_, _ = fmt.Fprintf(out, "  keep it out of git    echo '<path>/' >> .gitignore\n")
	_, _ = fmt.Fprintf(out, "  commit it anyway      %s --commit-nested -m \"...\"\n", commandName)
	_, _ = fmt.Fprintf(out, "  exclude and continue  camp settings set local.commit.guards.nested_repos exclude\n")
}

func pluralRepos(n int) string {
	if n == 1 {
		return "1 nested git repository"
	}
	return ui.FormatCount(n) + " nested git repositories"
}

func renderLargeFileRefusal(out io.Writer, blocked *git.GuardBlockedError, commandName string) {
	_, _ = fmt.Fprintf(out, "Error: %s over the %s limit would be committed\n\n",
		pluralFiles(len(blocked.Violations)), ui.FormatBytes(blocked.Limits.MaxFileSize))
	for _, v := range blocked.Violations {
		_, _ = fmt.Fprintf(out, "  %s   %s\n", v.Path, ui.FormatBytes(v.Size))
	}
	_, _ = fmt.Fprintf(out, "\nNothing was staged. commit.guards.large_files is set to block:\n\n")
	for _, v := range blocked.Violations {
		_, _ = fmt.Fprintf(out, "  keep and sync it    camp artifacts add %s\n",
			filepath.ToSlash(filepath.Dir(v.Path)))
	}
	_, _ = fmt.Fprintf(out, "  commit it anyway    %s --commit-large -m \"...\"\n", commandName)
	_, _ = fmt.Fprintf(out, "  handle it for me    camp settings set local.commit.guards.large_files auto\n")
}

func pluralFiles(n int) string {
	if n == 1 {
		return "1 file"
	}
	return ui.FormatCount(n) + " files"
}
