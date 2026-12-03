//go:build container_fs

package fresh

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type tipRepo struct {
	t    *testing.T
	repo string
	run  func(args ...string)
}

func newTipRepo(t *testing.T) tipRepo {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	run := gitRunner(t, filepath.Dir(repo))
	run("init", "-q", "-b", "main", repo)
	r := tipRepo{t: t, repo: repo, run: gitRunner(t, repo)}
	r.run("config", "commit.gpgsign", "false")
	r.commit("README.md", "initial")
	return r
}

func (r tipRepo) commit(file, msg string) {
	r.t.Helper()
	writeFile(r.t, r.repo, file, msg+"\n")
	r.run("add", ".")
	r.run("commit", "-q", "-m", msg)
}

func (r tipRepo) sha(ref string) string {
	r.t.Helper()
	out, err := exec.Command("git", "-C", r.repo, "rev-parse", ref+"^{commit}").Output()
	if err != nil {
		r.t.Fatalf("rev-parse %s: %v", ref, err)
	}
	return strings.TrimSpace(string(out))
}

func TestLocalBranchTips_BranchNamedLikeATag(t *testing.T) {
	r := newTipRepo(t)
	r.run("tag", "dup", "main")
	r.run("checkout", "-q", "-b", "dup")
	r.commit("dup.txt", "dup work")
	r.run("checkout", "-q", "main")

	tips, err := localBranchTips(context.Background(), r.repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := tips["dup"].SHA; got != r.sha("refs/heads/dup") {
		t.Errorf("tips[dup] = %q, want the branch tip %s (tips %v)", got, r.sha("refs/heads/dup"), tips)
	}
	if _, ok := tips["heads/dup"]; ok {
		t.Error("the branch is keyed by its disambiguated short name")
	}
	if tips["dup"].Committed.IsZero() {
		t.Error("the tip's committer date was not read")
	}
}

func TestUniqueTip(t *testing.T) {
	r := newTipRepo(t)
	ctx := context.Background()

	r.run("checkout", "-q", "-b", "feat-a")
	r.commit("a1.txt", "a1")
	r.run("branch", "idle", "feat-a")
	r.run("checkout", "-q", "-b", "child", "feat-a")
	r.commit("c1.txt", "c1")
	r.run("checkout", "-q", "main")
	prePull := []string{r.sha("main")}

	if uniqueTip(ctx, r.repo, "idle", r.sha("idle"), "main", prePull) {
		t.Error("idle shares feat-a's tip, so its tip is not its own")
	}
	if uniqueTip(ctx, r.repo, "feat-a", r.sha("feat-a"), "main", prePull) {
		t.Error("child stacks on feat-a's tip, so it is not unique")
	}
	if !uniqueTip(ctx, r.repo, "child", r.sha("child"), "main", prePull) {
		t.Error("child's own commit is unique")
	}

	r.run("checkout", "-q", "-b", "landed")
	r.commit("landed.txt", "landed work")
	r.run("checkout", "-q", "main")
	r.run("merge", "-q", "--no-ff", "-m", "merge landed", "landed")
	r.run("checkout", "-q", "-b", "wip")
	r.commit("wip.txt", "wip")
	r.run("checkout", "-q", "main")
	if !uniqueTip(ctx, r.repo, "landed", r.sha("landed"), "main", []string{r.sha("main")}) {
		t.Error("a branch cut from main after the merge contains the tip only through main")
	}
}
