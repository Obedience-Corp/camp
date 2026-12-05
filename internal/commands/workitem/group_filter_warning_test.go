package workitem

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
)

func TestGroupFilterWarnings(t *testing.T) {
	state := &discoveredWorkitems{items: []wkitem.WorkItem{{Group: "alpha"}, {}}}

	t.Run("text mode prints to stderr with suggestion", func(t *testing.T) {
		cmd := &cobra.Command{}
		var errBuf bytes.Buffer
		cmd.SetErr(&errBuf)
		got := groupFilterWarnings(cmd, state, []string{"type", "alpha"}, false)
		if len(got) != 1 || got[0].Value != "type" {
			t.Fatalf("warnings = %#v", got)
		}
		out := errBuf.String()
		for _, want := range []string{`warning: --group "type" matches no workitem group`, "known groups: alpha", "did you mean `--group-by type`?"} {
			if !strings.Contains(out, want) {
				t.Errorf("stderr %q missing %q", out, want)
			}
		}
	})

	t.Run("json mode keeps stderr quiet", func(t *testing.T) {
		cmd := &cobra.Command{}
		var errBuf bytes.Buffer
		cmd.SetErr(&errBuf)
		got := groupFilterWarnings(cmd, state, []string{"nope"}, true)
		if len(got) != 1 || errBuf.Len() != 0 {
			t.Errorf("warnings=%#v stderr=%q", got, errBuf.String())
		}
	})

	t.Run("known group is silent", func(t *testing.T) {
		cmd := &cobra.Command{}
		var errBuf bytes.Buffer
		cmd.SetErr(&errBuf)
		if got := groupFilterWarnings(cmd, state, []string{"alpha"}, false); len(got) != 0 || errBuf.Len() != 0 {
			t.Errorf("warnings=%#v stderr=%q", got, errBuf.String())
		}
	})
}
