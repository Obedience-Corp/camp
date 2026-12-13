//go:build integration

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGo_WorkitemRefJumpsToWorkitemDirectory(t *testing.T) {
	tc := GetSharedContainer(t)
	root := "/campaigns/workitem-ref-nav"
	_, err := tc.InitCampaign(root, "workitem-ref-nav", "product")
	require.NoError(t, err)

	dirItem := root + "/workflow/design/pool-design"
	require.NoError(t, tc.WriteFile(dirItem+"/.workitem",
		"version: v1alpha8\nkind: workitem\nid: design-pool-2026-12-13\ntype: design\ntitle: Pool\nref: WI-a1b2c3\n"))
	require.NoError(t, tc.WriteFile(dirItem+"/notes/deep/README.md", "x\n"))
	require.NoError(t, tc.WriteFile(root+"/workflow/design/single.md",
		"---\nversion: v1alpha8\nkind: workitem\nid: design-single-2026-12-13\ntype: design\ntitle: Single\nref: WI-d4e5f6\n---\n\nbody\n"))
	require.NoError(t, tc.WriteFile(root+"/.campaign/intents/inbox/idea.md",
		"---\nid: idea-2026-12-13\ntitle: Idea\nstatus: inbox\nref: WI-0f0f0f\n---\n\nbody\n"))
	tc.Shell(t, "mkdir -p "+root+"/projects/wi-a1b2c3-lookalike")

	cases := []struct {
		cwd, ref, want string
	}{
		{root, "WI-a1b2c3", dirItem},
		{dirItem + "/notes/deep", "wi-A1B2C3", dirItem},
		{root + "/projects", "WI-d4e5f6", root + "/workflow/design"},
		{dirItem, "WI-0f0f0f", root + "/.campaign/intents/inbox"},
	}
	for _, c := range cases {
		output, err := tc.RunCampInDir(c.cwd, "go", "--print", c.ref)
		require.NoError(t, err, "%s from %s: %s", c.ref, c.cwd, output)
		require.Equal(t, c.want, strings.TrimSpace(output), "%s from %s", c.ref, c.cwd)
	}

	output, err := tc.RunCampInDir(root, "go", "--print", "WI-999999")
	require.Error(t, err, "an unknown ref must not fall back to fuzzy navigation: %s", output)
	require.Contains(t, output, "WI-999999")
	require.NotContains(t, output, "lookalike")

	output, err = tc.RunCampInDir(root, "go", "p", "wi-a1b2c3", "--print")
	require.NoError(t, err, "an explicit category keeps its own search: %s", output)
	require.Equal(t, root+"/projects/wi-a1b2c3-lookalike", strings.TrimSpace(output))
}

func TestGo_WorkitemRefFollowsPromotionIntoDungeons(t *testing.T) {
	tc := GetSharedContainer(t)
	root := setupDungeonCampaign(t, tc, "workitem-ref-dungeon")

	require.NoError(t, tc.WriteFile(root+"/workflow/design/moved-dir/.workitem",
		"version: v1alpha8\nkind: workitem\nid: design-moved-dir-2026-12-13\ntype: design\ntitle: Moved\nref: WI-b0b0b0\n"))
	require.NoError(t, tc.WriteFile(root+"/workflow/design/moved-dir/README.md", "# Moved\n\nContent so promote is not empty.\n"))
	createFileWorkitem(t, tc, root, "design", "moved-file", "design-moved-file-2026-12-13", "WI-c0c0c0")
	tc.GitOutput(t, root, "add", "-A")
	tc.GitOutput(t, root, "commit", "-m", "seed workitems")

	output, err := tc.RunCampInDir(root, "go", "--print", "WI-b0b0b0")
	require.NoError(t, err, "%s", output)
	require.Equal(t, root+"/workflow/design/moved-dir", strings.TrimSpace(output), "active location before promotion")

	for _, ref := range []string{"WI-b0b0b0", "WI-c0c0c0"} {
		output, err = tc.RunCampInDir(root, "workitem", "promote", ref, "--target", "completed")
		require.NoError(t, err, "promote %s: %s", ref, output)
	}
	dirPath, ok := findOneDir(tc, root+"/workflow/design", "moved-dir")
	require.True(t, ok)
	require.Contains(t, dirPath, "/completed/", "promotion must move the directory workitem into the dungeon")
	filePath, ok := findOneFile(tc, root+"/workflow/design", "moved-file.md")
	require.True(t, ok)
	require.Contains(t, filePath, "/completed/", "promotion must move the file workitem into the dungeon")

	for ref, want := range map[string]string{"WI-b0b0b0": dirPath, "wi-C0C0C0": filepath.Dir(filePath)} {
		output, err = tc.RunCampInDir(root+"/projects", "go", "--print", ref)
		require.NoError(t, err, "a promoted workitem must still resolve: %s", output)
		require.Equal(t, want, strings.TrimSpace(output), ref)
	}

	intentDir := root + "/.campaign/intents/.dungeon/archived"
	require.NoError(t, tc.WriteFile(intentDir+"/old-idea.md",
		"---\nid: old-idea-2026-12-13\ntitle: Old\nstatus: archived\nref: WI-d0d0d0\n---\n\nbody\n"))
	resident := root + "/festivals/.dungeon/completed/2026-12-13/rail-item"
	require.NoError(t, tc.WriteFile(resident+"/.workitem",
		"version: v1alpha8\nkind: workitem\nid: design-rail-2026-12-13\ntype: design\ntitle: Rail\nref: WI-e0e0e0\n"))
	festival := root + "/festivals/.dungeon/completed/2026-12-13/shipped-FX0001"
	require.NoError(t, tc.WriteFile(festival+"/fest.yaml", "metadata:\n  id: FX0001\n"))
	require.NoError(t, tc.WriteFile(festival+"/notes/.workitem", "ref: WI-f0f0f0\n"))
	for ref, want := range map[string]string{"WI-d0d0d0": intentDir, "WI-e0e0e0": resident} {
		output, err = tc.RunCampInDir(root, "go", "--print", ref)
		require.NoError(t, err, "%s: %s", ref, output)
		require.Equal(t, want, strings.TrimSpace(output), ref)
	}

	output, err = tc.RunCampInDir(root, "go", "--print", "WI-f0f0f0")
	require.Error(t, err, "files inside a festival are not workitems: %s", output)

	require.NoError(t, tc.WriteFile(root+"/workflow/design/.dungeon/archived/copy/.workitem",
		"version: v1alpha8\nkind: workitem\nid: design-copy-2026-12-13\ntype: design\ntitle: Copy\nref: WI-e0e0e0\n"))
	output, err = tc.RunCampInDir(root, "go", "--print", "WI-e0e0e0")
	require.Error(t, err, "duplicate dungeon refs must not pick one silently: %s", output)
	require.Contains(t, output, "ambiguous")
}

func findOneDir(tc *TestContainer, root, name string) (string, bool) {
	out, _, _ := tc.ExecCommand("find", root, "-name", name, "-type", "d", "-print", "-quit")
	p := strings.TrimSpace(out)
	return p, p != ""
}
