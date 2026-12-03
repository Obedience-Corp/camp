package landed

import (
	"os"
	"path/filepath"
	"strings"
)

// ScopeDirs is what is on disk at worktree link paths. Existing names paths
// that are directories. Residue names the subset left behind by a removed
// worktree: a `.git` file whose gitdir target is gone, kept alive only by
// ignored files git did not delete. Keys maps a link path that resolves
// through a symlink to the key its real path has in RepoFacts.Worktrees.
type ScopeDirs struct {
	Existing map[string]bool
	Residue  map[string]bool
	Keys     map[string]string
}

// ProbeScopeDirs reads the directories at campaign-relative paths.
func ProbeScopeDirs(root string, paths []string) ScopeDirs {
	dirs := ScopeDirs{Existing: map[string]bool{}, Residue: map[string]bool{}, Keys: map[string]string{}}
	for _, p := range paths {
		path := CleanPath(p)
		abs := filepath.FromSlash(path)
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(root, abs)
		}
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue
		}
		dirs.Existing[path] = true
		if key := WorktreeKey(root, path); key != path {
			dirs.Keys[path] = key
		}
		if danglingGitFile(abs) {
			dirs.Residue[path] = true
		}
	}
	return dirs
}

// danglingGitFile: dir/.git is a regular file naming a gitdir that does not
// exist. A .git directory (a clone), a live gitdir, or no .git is not residue.
// A relative gitdir is relative to the real directory, not to a symlink.
func danglingGitFile(dir string) bool {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	gitFile := filepath.Join(dir, ".git")
	info, err := os.Lstat(gitFile)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	content, err := os.ReadFile(gitFile)
	if err != nil {
		return false
	}
	target, ok := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir:")
	if target = strings.TrimSpace(target); !ok || target == "" {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(dir, target)
	}
	_, err = os.Stat(target)
	return os.IsNotExist(err)
}

// WorktreeKey is the one key for a worktree location, shared by git's
// worktree list and link paths: the real path, made campaign-relative when it
// is inside the camp. p is absolute or campaign-relative. Symlinks resolve
// even when their target is gone, so a link to a worktree prune just removed
// keys the same as before. With no root, p is only cleaned.
func WorktreeKey(root, p string) string {
	if root == "" {
		return CleanPath(p)
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, filepath.FromSlash(p))
	}
	realRoot, real := realPath(root), realPath(p)
	if rel, err := filepath.Rel(realRoot, real); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return CleanPath(rel)
	}
	return CleanPath(real)
}

// realPath resolves symlinks in p, following a dangling final symlink by its
// recorded target and resolving the existing part of a missing path.
func realPath(p string) string {
	p = filepath.Clean(p)
	for hops := 0; hops < 40; hops++ {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		if info, err := os.Lstat(p); err == nil && info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(p)
			if err != nil {
				return p
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(realPath(filepath.Dir(p)), target)
			}
			p = filepath.Clean(target)
			continue
		}
		parent := filepath.Dir(p)
		if parent == p {
			return p
		}
		return filepath.Join(realPath(parent), filepath.Base(p))
	}
	return p
}
