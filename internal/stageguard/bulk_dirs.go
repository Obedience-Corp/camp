package stageguard

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path"
	"sort"
	"strings"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
)

// maxBulkBreakdown caps each informational list of clean directories: the
// breakdown when no set of them clears the bulk guard, and the folders left
// out of a set that does.
const maxBulkBreakdown = 5

// describeBulkPrefix records whether a bulk violation's prefix already holds
// tracked files and, when it does, which wholly untracked directories under
// it the user could ignore or declare instead.
//
// The prefix is where the heaviest-prefix climb stopped, not a statement that
// the whole directory is new. New files spread across several folders, none
// at the limit alone, stop the climb at their tracked parent; advising the
// user to ignore or declare that parent would hide or split tracked work.
//
// A failure to read the index leaves the violation as detectBulk built it.
// The block still stands; only the folder advice is less specific.
func describeBulkPrefix(ctx context.Context, repoPath string, v *GuardViolation, untracked []Candidate, minCount int) error {
	tracked, err := trackedUnder(ctx, repoPath, v.CommonPrefix)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nil
	}
	if len(tracked) == 0 {
		return nil
	}
	v.PrefixTracked = true
	v.CleanDirs, v.OtherCleanDirs, v.CleanDirsClear = planCleanDirs(untracked, v.CommonPrefix, trackedDirSet(tracked), minCount)
	return nil
}

// trackedUnder lists the tracked paths beneath prefix.
func trackedUnder(ctx context.Context, repoPath, prefix string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoPath, "ls-files", "-z", "--", ":(literal)"+prefix)
	cmd.Env = gitEnv(os.Environ())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, camperrors.Wrapf(err, "git ls-files %s in %s: %s",
			prefix, repoPath, strings.TrimSpace(stderr.String()))
	}
	var paths []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// trackedDirSet returns every directory that holds a tracked path at any
// depth.
func trackedDirSet(paths []string) map[string]bool {
	dirs := make(map[string]bool)
	for _, p := range paths {
		for dir := path.Dir(p); dir != "." && dir != "/"; dir = path.Dir(dir) {
			if dirs[dir] {
				break
			}
			dirs[dir] = true
		}
	}
	return dirs
}

// planCleanDirs groups the untracked candidates under prefix by their
// shallowest ancestor holding no tracked files, and picks the fewest of
// those directories whose removal lets the batch pass the bulk guard. The
// clean directories left out of that set are returned heaviest by bytes
// first, so a render folder that would still be committed is named rather
// than hidden in a count.
//
// Files whose own directory holds tracked files belong to no clean
// directory: they sit beside tracked work and are the small scattered
// additions a mixed directory is supposed to commit.
//
// Whether the guard passes is decided by rerunning the guard's own test on
// what remains, not by subtracting from the prefix count, because clearing a
// deep prefix can still leave a shallower ancestor over the limit.
func planCleanDirs(untracked []Candidate, prefix string, trackedDirs map[string]bool, minCount int) (dirs, others []DirTally, clear bool) {
	owner := make([]string, len(untracked))
	tallies := make(map[string]*DirTally)
	for i, c := range untracked {
		if !underPrefix(c.Path, prefix) {
			continue
		}
		dir, ok := cleanAncestor(c.Path, prefix, trackedDirs)
		if !ok {
			continue
		}
		owner[i] = dir
		tally, seen := tallies[dir]
		if !seen {
			tally = &DirTally{Path: dir}
			tallies[dir] = tally
		}
		tally.Count++
		tally.Bytes += c.Size
	}
	if len(tallies) == 0 {
		return nil, nil, false
	}

	sorted := make([]DirTally, 0, len(tallies))
	for _, tally := range tallies {
		sorted = append(sorted, *tally)
	}
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.Bytes != b.Bytes {
			return a.Bytes > b.Bytes
		}
		return a.Path < b.Path
	})

	clears := func(k int) bool {
		removed := make(map[string]bool, k)
		for _, tally := range sorted[:k] {
			removed[tally.Path] = true
		}
		remaining := make([]Candidate, 0, len(untracked))
		for i, c := range untracked {
			if !removed[owner[i]] {
				remaining = append(remaining, c)
			}
		}
		return !bulkFires(remaining, minCount)
	}

	if !clears(len(sorted)) {
		return sorted[:min(len(sorted), maxBulkBreakdown)], nil, false
	}
	// Removing more directories never raises any directory's count, so the
	// smallest clearing prefix of the heaviest-first list can be bisected.
	k := sort.Search(len(sorted), func(n int) bool { return clears(n + 1) }) + 1
	others = append([]DirTally(nil), sorted[k:]...)
	sort.Slice(others, func(i, j int) bool {
		a, b := others[i], others[j]
		if a.Bytes != b.Bytes {
			return a.Bytes > b.Bytes
		}
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Path < b.Path
	})
	return sorted[:k], others[:min(len(others), maxBulkBreakdown)], true
}

// cleanAncestor returns the shallowest directory below prefix, on the way to
// p, that holds no tracked files.
func cleanAncestor(p, prefix string, trackedDirs map[string]bool) (string, bool) {
	rest := strings.TrimPrefix(p, prefix+"/")
	dir := prefix
	for {
		i := strings.IndexByte(rest, '/')
		if i < 0 {
			return "", false
		}
		dir += "/" + rest[:i]
		if !trackedDirs[dir] {
			return dir, true
		}
		rest = rest[i+1:]
	}
}

// bulkFires is detectBulk's trigger on an already untracked-only batch.
func bulkFires(untracked []Candidate, minCount int) bool {
	if len(untracked) < minCount {
		return false
	}
	prefix, _, _ := heaviestPrefix(untracked, minCount)
	return prefix != ""
}

// untrackedOnly returns the candidates git does not yet track.
func untrackedOnly(candidates []Candidate) []Candidate {
	untracked := make([]Candidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Untracked {
			untracked = append(untracked, candidate)
		}
	}
	return untracked
}
