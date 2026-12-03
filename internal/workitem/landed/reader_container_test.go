//go:build container_fs

package landed

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Obedience-Corp/camp/internal/git"
)

const (
	tagDirect = "WI-c0ffee"
	tagSquash = "WI-5a5a5a"
	tagOpen   = "WI-0be11e"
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
	facts, err := GitReader{Root: fx.root}.Read(context.Background(), "projects/sdk")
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
}

func TestGitReader_RemovedWorktreeIsNotListed(t *testing.T) {
	fx := setupReaderFixture(t)
	if err := os.RemoveAll(filepath.Join(fx.root, "projects", "worktrees", "sdk", "more")); err != nil {
		t.Fatal(err)
	}
	facts, err := GitReader{Root: fx.root}.Read(context.Background(), "projects/sdk")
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
	if _, err := (GitReader{Root: fx.root}).Read(ctx, "trunk-only"); !errors.Is(err, git.ErrNoDefaultRef) {
		t.Errorf("Read must report the missing ref rather than guess, got %v", err)
	}
}

func TestGitReader_CancelledContext(t *testing.T) {
	fx := setupReaderFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	_, err := GitReader{Root: fx.root}.Read(ctx, "projects/sdk")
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
	reader := slowRepoReader{inner: GitReader{Root: fx.root}, slow: "projects/stuck"}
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

	facts, err := GitReader{Root: fx.root}.Read(context.Background(), "projects/sdk")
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

	facts, err := GitReader{Root: fx.root}.Read(context.Background(), "projects/sdk")
	if err != nil {
		t.Fatal(err)
	}
	if got := facts.Unlanded[tagPushed]; !reflect.DeepEqual(got, []string{"origin/pushed-only"}) {
		t.Errorf("unlanded = %v, want [origin/pushed-only]", got)
	}
	for ref, branches := range facts.Unlanded {
		for _, b := range branches {
			if b == "origin/HEAD" || b == "origin/main" {
				t.Errorf("%s reported on %s, which is the default branch", ref, b)
			}
		}
	}
}
