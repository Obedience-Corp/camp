//go:build integration

package integration

import (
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
