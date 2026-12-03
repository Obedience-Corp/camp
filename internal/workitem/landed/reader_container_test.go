//go:build container_fs

package landed

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Obedience-Corp/camp/internal/git"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
)

const (
	testCampaignID = "8deed8b4-442e-42eb-837f-15e4f7200572"
	tagDirect      = "WI-c0ffee"
	tagSquash      = "WI-5a5a5a"
	tagOpen        = "WI-0be11e"
)

type readerFixture struct {
	root string
	repo string
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func commitFile(t *testing.T, dir, name, msg string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(msg+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", msg)
}

func tagged(ref, subject string) string {
	return "[obey-campaign:8deed8b4-" + ref + "] " + subject
}

func setupReaderFixture(t *testing.T) readerFixture {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "origin.git")
	repo := filepath.Join(root, "projects", "sdk")
	gitIn(t, root, "init", "-q", "--bare", "-b", "main", origin)
	gitIn(t, root, "clone", "-q", origin, repo)
	gitIn(t, repo, "config", "commit.gpgsign", "false")
	gitIn(t, repo, "symbolic-ref", "HEAD", "refs/heads/main")
	commitFile(t, repo, "README.md", "initial")
	commitFile(t, repo, "direct.txt", tagged(tagDirect, "sdk: direct work"))
	commitFile(t, repo, "squash.txt", "sdk adapter (#565)\n\n* "+tagged(tagSquash, "adapter")+"\n* "+tagged(tagSquash, "adapter fix"))
	commitFile(t, repo, "prose.txt", "docs (#9)\n\nTracks WI-87f1f0.")

	wts := filepath.Join(root, "projects", "worktrees", "sdk")
	done := filepath.Join(wts, "done")
	gitIn(t, repo, "worktree", "add", "-q", "-b", "done", done)
	commitFile(t, done, "done.txt", "work on done")
	gitIn(t, repo, "merge", "-q", "--no-ff", "-m", "merge done", "done")

	more := filepath.Join(wts, "more")
	gitIn(t, repo, "worktree", "add", "-q", "-b", "feat/more", more)
	commitFile(t, more, "more.txt", tagged(tagOpen, "more work"))

	gitIn(t, repo, "worktree", "add", "-q", "-b", "fresh-start", filepath.Join(wts, "fresh-start"))
	gitIn(t, repo, "push", "-q", "origin", "main")
	gitIn(t, repo, "fetch", "-q", "origin")
	gitIn(t, repo, "remote", "set-head", "origin", "main")
	return readerFixture{root: root, repo: repo}
}

func TestGitReader_LandedUnlandedAndWorktrees(t *testing.T) {
	fx := setupReaderFixture(t)
	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if facts.DefaultRef != "origin/main" {
		t.Errorf("default ref = %q", facts.DefaultRef)
	}
	if got := facts.Landed[tagDirect]; got.Count != 1 || got.SHA == "" || got.Date.IsZero() {
		t.Errorf("direct commit not landed: %+v", got)
	}
	if got := facts.Landed[tagSquash]; got.Count != 1 {
		t.Errorf("squash body tags should land as one commit: %+v", got)
	}
	if _, ok := facts.Landed["WI-87f1f0"]; ok {
		t.Error("a prose mention of a ref must not count as a tag")
	}
	if _, ok := facts.Landed[tagOpen]; ok {
		t.Error("an unmerged branch's tag must not read as landed")
	}
	if got := facts.Unlanded[tagOpen]; !reflect.DeepEqual(got, []string{"feat/more"}) {
		t.Errorf("unlanded = %v, want [feat/more]", got)
	}
	wt := func(name string) WorktreeTip { return facts.Worktrees["projects/worktrees/sdk/"+name] }
	if tip := wt("done"); !tip.MergedIntoDefault {
		t.Errorf("done worktree = %+v, want merged", tip)
	}
	if tip := wt("more"); tip.MergedIntoDefault || tip.Branch != "feat/more" {
		t.Errorf("more worktree = %+v, want unmerged feat/more", tip)
	}
	if tip := wt("fresh-start"); !tip.MergedIntoDefault || tip.Branch != "fresh-start" {
		t.Errorf("fresh-start worktree = %+v, want an ancestor tip", tip)
	}
	if !facts.Unmerged["feat/more"] || facts.Unmerged["done"] || facts.Unmerged["fresh-start"] || facts.Unmerged["main"] {
		t.Errorf("unmerged = %v, want only feat/more", facts.Unmerged)
	}
}

func TestGitReader_RemovedWorktreeIsNotListed(t *testing.T) {
	fx := setupReaderFixture(t)
	if err := os.RemoveAll(filepath.Join(fx.root, "projects", "worktrees", "sdk", "more")); err != nil {
		t.Fatal(err)
	}
	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := facts.Worktrees["projects/worktrees/sdk/more"]; ok {
		t.Error("a prunable worktree whose directory is gone must not read as live")
	}
}

func TestLocalDefaultRef_FallbacksAndMissing(t *testing.T) {
	fx := setupReaderFixture(t)
	ctx := context.Background()
	gitIn(t, fx.repo, "remote", "set-head", "origin", "--delete")
	if ref, err := git.LocalDefaultRef(ctx, fx.repo); err != nil || ref != "origin/main" {
		t.Errorf("without origin/HEAD: ref=%q err=%v, want origin/main", ref, err)
	}

	bare := filepath.Join(fx.root, "trunk-only")
	gitIn(t, fx.root, "init", "-q", "-b", "trunk", bare)
	gitIn(t, bare, "config", "commit.gpgsign", "false")
	commitFile(t, bare, "a.txt", "trunk work")
	if ref, err := git.LocalDefaultRef(ctx, bare); !errors.Is(err, git.ErrNoDefaultRef) {
		t.Errorf("no default ref: ref=%q err=%v, want ErrNoDefaultRef", ref, err)
	}
	if _, err := (GitReader{Root: fx.root, CampaignID: testCampaignID}).Read(ctx, "trunk-only"); !errors.Is(err, git.ErrNoDefaultRef) {
		t.Errorf("Read must report the missing ref rather than guess, got %v", err)
	}
}

func TestGitReader_CancelledContext(t *testing.T) {
	fx := setupReaderFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	_, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(ctx, "projects/sdk")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if time.Since(started) > time.Second {
		t.Fatalf("cancelled read took %s", time.Since(started))
	}
}

type slowRepoReader struct {
	inner FactsReader
	slow  string
}

func (r slowRepoReader) Read(ctx context.Context, repo string) (RepoFacts, error) {
	if repo == r.slow {
		<-ctx.Done()
		return RepoFacts{}, ctx.Err()
	}
	return r.inner.Read(ctx, repo)
}

func TestReadAll_TimeoutLeavesOtherRealReposRead(t *testing.T) {
	fx := setupReaderFixture(t)
	reader := slowRepoReader{inner: GitReader{Root: fx.root, CampaignID: testCampaignID}, slow: "projects/stuck"}
	facts, err := ReadAll(context.Background(), reader, []string{"projects/stuck", "projects/sdk"}, ReadOptions{Timeout: 2 * time.Second, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	if facts["projects/stuck"].Err == nil {
		t.Error("the stuck repo should carry a timeout")
	}
	if facts["projects/sdk"].Err != nil || facts["projects/sdk"].Landed[tagDirect].Count != 1 {
		t.Errorf("the healthy repo should still read: %+v", facts["projects/sdk"])
	}
}

func TestGitReader_NeverTouchesTheRemote(t *testing.T) {
	fx := setupReaderFixture(t)
	marker := filepath.Join(fx.root, "remote-contacted")
	gitIn(t, fx.repo, "remote", "set-url", "origin", "ext::sh -c touch% "+marker+"% &&% exit% 1")
	gitIn(t, fx.repo, "remote", "set-head", "origin", "--delete")
	t.Setenv("GIT_ALLOW_PROTOCOL", "ext")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")

	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if facts.DefaultRef != "origin/main" || facts.Landed[tagDirect].Count != 1 {
		t.Errorf("facts = %+v", facts)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the reader contacted the remote")
	}
	cmd := exec.Command("git", "-C", fx.repo, "ls-remote", "origin")
	_ = cmd.Run()
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the marker remote is not wired, so the no-network assertion proves nothing: %v", err)
	}
}

func TestGitReader_PushedBranchWithoutLocalRefIsUnlanded(t *testing.T) {
	fx := setupReaderFixture(t)
	const tagPushed = "WI-9a9a9a"
	gitIn(t, fx.repo, "checkout", "-q", "-b", "pushed-only")
	commitFile(t, fx.repo, "pushed.txt", tagged(tagPushed, "pushed work"))
	gitIn(t, fx.repo, "push", "-q", "origin", "pushed-only")
	gitIn(t, fx.repo, "checkout", "-q", "main")
	gitIn(t, fx.repo, "branch", "-q", "-D", "pushed-only")
	gitIn(t, fx.repo, "fetch", "-q", "origin")

	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if got := facts.Unlanded[tagPushed]; !reflect.DeepEqual(got, []string{"origin/pushed-only"}) {
		t.Errorf("unlanded = %v, want [origin/pushed-only]", got)
	}
	if !facts.Unmerged["origin/pushed-only"] || facts.Unmerged["origin/main"] {
		t.Errorf("unmerged = %v, want origin/pushed-only and not origin/main", facts.Unmerged)
	}
	for ref, branches := range facts.Unlanded {
		for _, b := range branches {
			if b == "origin/HEAD" || b == "origin/main" {
				t.Errorf("%s reported on %s, which is the default branch", ref, b)
			}
		}
	}
}

func TestGitReader_OtherCampTagsDoNotCount(t *testing.T) {
	fx := setupReaderFixture(t)
	const shared = "WI-5ba7ed"
	commitFile(t, fx.repo, "theirs.txt", "[obey-campaign:0ddba11a-"+shared+"] another camp's work")
	gitIn(t, fx.repo, "push", "-q", "origin", "main")
	gitIn(t, fx.repo, "fetch", "-q", "origin")

	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := facts.Landed[shared]; ok {
		t.Errorf("another camp's tag on a colliding ref counted as landed: %+v", got)
	}
	if facts.Landed[tagDirect].Count != 1 {
		t.Errorf("this camp's tag must still count: %+v", facts.Landed[tagDirect])
	}
}

// A direct (non-symbolic) origin/HEAD falls back to origin/main as the default
// ref and must not report its commits as an unmerged origin/HEAD branch.
func TestGitReader_DirectOriginHEADIsNotABranch(t *testing.T) {
	fx := setupReaderFixture(t)
	const tagStray = "WI-57a7e0"
	gitIn(t, fx.repo, "checkout", "-q", "--detach")
	commitFile(t, fx.repo, "stray.txt", tagged(tagStray, "stray work"))
	stray := strings.TrimSpace(gitIn(t, fx.repo, "rev-parse", "HEAD"))
	gitIn(t, fx.repo, "checkout", "-q", "main")
	gitIn(t, fx.repo, "remote", "set-head", "origin", "--delete")
	gitIn(t, fx.repo, "update-ref", "--no-deref", "refs/remotes/origin/HEAD", stray)

	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if facts.DefaultRef != "origin/main" {
		t.Fatalf("default ref = %q, want origin/main", facts.DefaultRef)
	}
	if got := facts.Unlanded[tagStray]; len(got) != 0 {
		t.Errorf("origin/HEAD read as a branch: unlanded = %v", got)
	}
	if facts.Unmerged["origin/HEAD"] {
		t.Error("origin/HEAD read as an unmerged branch")
	}
}

// git dropped a worktree, but its ignored caches survived with a .git file
// whose gitdir is gone. That directory is a removed worktree, not a
// non-checkout, so landed tags settle it.
func TestGitReader_RemovedWorktreeResidueReadsAsRemoved(t *testing.T) {
	fx := setupReaderFixture(t)
	wts := filepath.Join(fx.root, "projects", "worktrees", "sdk")
	old := filepath.Join(wts, "old")
	gitIn(t, fx.repo, "worktree", "add", "-q", "-b", "old", old)
	if err := os.MkdirAll(filepath.Join(old, ".golangci-cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, ".golangci-cache", "x"), []byte("cache"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(fx.repo, ".git", "worktrees", "old")); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(wts, "plain")
	clone := filepath.Join(wts, "clone")
	live := filepath.Join(wts, "live-gitfile")
	for _, d := range []string{plain, live} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, fx.root, "init", "-q", clone)
	if err := os.WriteFile(filepath.Join(live, ".git"), []byte("gitdir: "+filepath.Join(fx.repo, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if _, listed := facts.Worktrees["projects/worktrees/sdk/old"]; listed {
		t.Fatal("git still lists the removed worktree; the fixture proves nothing")
	}
	rel := func(name string) string { return "projects/worktrees/sdk/" + name }
	dirs := ProbeScopeDirs(fx.root, []string{rel("old"), rel("plain"), rel("clone"), rel("live-gitfile"), rel("missing")})
	if !dirs.Residue[rel("old")] || len(dirs.Residue) != 1 {
		t.Errorf("residue = %v, want only the removed worktree", dirs.Residue)
	}
	if !dirs.Existing[rel("old")] || !dirs.Existing[rel("plain")] || !dirs.Existing[rel("clone")] || dirs.Existing[rel("missing")] {
		t.Errorf("existing = %v", dirs.Existing)
	}

	link := links.Link{ID: "l1", Role: links.RolePrimary, Scope: links.LinkScope{Kind: links.ScopeWorktree, Path: rel("old"), Project: "projects/sdk"}}
	v := Classify(Input{
		Aliases: map[string]bool{tagDirect: true}, Links: []links.Link{link},
		Facts: map[string]RepoFacts{"projects/sdk": facts}, ExistingDirs: dirs.Existing, WorktreeResidue: dirs.Residue,
	})
	if v.State != VerdictSettled || v.Scopes[0].Reason != "worktree removed; 1 "+tagDirect+" commit on origin/main" {
		t.Errorf("verdict = %s %+v, want settled as a removed worktree", v.State, v.Scopes)
	}
}

// linkOutsideWorktree adds a worktree at a real path outside the camp and
// links projects/worktrees/sdk/<name> to it, as a camp whose worktrees live on
// another volume does. With relative set, the worktree's .git names its gitdir
// relative to the real location, as `git worktree add --relative-paths` does.
func linkOutsideWorktree(t *testing.T, fx readerFixture, name string, relative bool) string {
	t.Helper()
	outside, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(outside, name)
	gitIn(t, fx.repo, "worktree", "add", "-q", "-b", name, real)
	commitFile(t, real, name+".txt", "untagged work on "+name)
	if relative {
		admin := strings.TrimSpace(gitIn(t, real, "rev-parse", "--absolute-git-dir"))
		rel, err := filepath.Rel(real, admin)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(real, ".git"), []byte("gitdir: "+rel+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, real, "status", "--short")
	}
	link := filepath.Join(fx.root, "projects", "worktrees", "sdk", name)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	return "projects/worktrees/sdk/" + name
}

func classifyLinked(t *testing.T, fx readerFixture, path string) (ScopeDirs, Verdict) {
	t.Helper()
	facts, err := GitReader{Root: fx.root, CampaignID: testCampaignID}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	dirs := ProbeScopeDirs(fx.root, []string{path})
	link := links.Link{ID: "l1", Role: links.RolePrimary, Scope: links.LinkScope{Kind: links.ScopeWorktree, Path: path, Project: "projects/sdk"}}
	v := Classify(Input{
		Aliases: map[string]bool{tagDirect: true}, Links: []links.Link{link},
		Facts:        map[string]RepoFacts{"projects/sdk": facts},
		ExistingDirs: dirs.Existing, WorktreeResidue: dirs.Residue, WorktreeKeys: dirs.Keys,
	})
	return dirs, v
}

func TestGitReader_SymlinkedRelativeWorktreeIsLive(t *testing.T) {
	fx := setupReaderFixture(t)
	path := linkOutsideWorktree(t, fx, "symrel", true)
	dirs, v := classifyLinked(t, fx, path)
	if dirs.Residue[path] {
		t.Error("a live worktree with a relative gitdir read as residue")
	}
	if v.State != VerdictOpen || v.Scopes[0].Reason != "branch symrel not merged" {
		t.Errorf("verdict = %s %+v, want open as a live unmerged worktree", v.State, v.Scopes)
	}
}

func TestGitReader_SymlinkedAbsoluteWorktreeIsLive(t *testing.T) {
	fx := setupReaderFixture(t)
	path := linkOutsideWorktree(t, fx, "symabs", false)
	dirs, v := classifyLinked(t, fx, path)
	if dirs.Residue[path] {
		t.Error("a live worktree read as residue")
	}
	if v.State != VerdictOpen || v.Scopes[0].Reason != "branch symabs not merged" {
		t.Errorf("verdict = %s %+v, want open as a live unmerged worktree", v.State, v.Scopes)
	}
}

// A relative symlink target resolves from the symlink's real directory: a/gone
// -> ../b inside a -> real/a means real/b, not the camp's unrelated b.
func TestWorktreeKey_RelativeTargetFromRealParent(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"real/a", "b"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "real", "a"), filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../b", filepath.Join(root, "real", "a", "gone")); err != nil {
		t.Fatal(err)
	}
	if got := WorktreeKey(root, "a/gone"); got != "real/b" {
		t.Errorf("WorktreeKey(a/gone) = %q, want real/b", got)
	}
}

// An absolute link path names its directory as-is; an existing directory
// outside the camp is there (a non-checkout), not gone.
func TestProbeScopeDirs_AbsolutePathOutsideCamp(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	path := CleanPath(outside)
	dirs := ProbeScopeDirs(root, []string{path})
	if !dirs.Existing[path] {
		t.Errorf("existing = %v, want %s", dirs.Existing, path)
	}
	if dirs.Residue[path] {
		t.Error("a directory without .git is not residue")
	}
}

// An uninitialized submodule is an empty directory inside the camp repo. Git
// would answer from the camp root, whose own tagged commits must not read as
// the project's landed work.
func TestGitReader_UninitializedSubmoduleIsNotReadFromTheCampRepo(t *testing.T) {
	root := t.TempDir()
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "commit.gpgsign", "false")
	commitFile(t, root, "design.md", tagged(tagDirect, "write the design doc"))
	sdk := filepath.Join(root, "projects", "sdk")
	if err := os.MkdirAll(sdk, 0o755); err != nil {
		t.Fatal(err)
	}
	reader := GitReader{Root: root, CampaignID: testCampaignID}
	if _, err := reader.Read(context.Background(), "projects/sdk"); err == nil || !strings.Contains(err.Error(), "not a git checkout") {
		t.Fatalf("Read of an empty directory inside the camp repo: err = %v, want not a git checkout", err)
	}
	if _, _, err := LandedRefs(context.Background(), sdk, testCampaignID); err == nil {
		t.Fatal("LandedRefs of an empty directory inside the camp repo must fail")
	}

	facts, err := ReadAll(context.Background(), reader, []string{"projects/sdk"}, ReadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v := Classify(Input{
		Aliases: map[string]bool{tagDirect: true},
		Links:   []links.Link{{ID: "l1", Scope: links.LinkScope{Kind: links.ScopeProject, Path: "projects/sdk"}, Role: links.RolePrimary}},
		Facts:   facts,
	})
	if v.State != VerdictUnknown {
		t.Fatalf("verdict = %s (%+v), want unknown", v.State, v.Scopes)
	}
}
