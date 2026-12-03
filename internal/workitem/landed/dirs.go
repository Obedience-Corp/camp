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
		abs := filepath.Join(root, filepath.FromSlash(path))
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue
		}
		dirs.Existing[path] = true
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			if key := campaignRel(root, real); key != path {
				dirs.Keys[path] = key
			}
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
