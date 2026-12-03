package links

import (
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const rowWithoutMerge = `version: workitem-links/v1alpha1
links:
  - id: lnk_20261202_6922f8
    workitem_id: design-pi-go-sdk-2026-12-01
    scope:
      kind: worktree
      path: projects/worktrees/obey/pi-provider
      project: projects/obey
    role: primary
    created_at: 2026-12-02T08:26:54Z
    created_by: lancerogers
`

func TestLinkMerged_OlderRowParsesAndReencodesUnchanged(t *testing.T) {
	var reg Links
	if err := yaml.Unmarshal([]byte(rowWithoutMerge), &reg); err != nil {
		t.Fatal(err)
	}
	if reg.Links[0].Merged != nil {
		t.Fatalf("a row without merged: must read as no fact, got %+v", reg.Links[0].Merged)
	}
	out, err := marshalYAML(&reg)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != rowWithoutMerge {
		t.Fatalf("re-encoded row changed:\n%s", out)
	}
}

func TestLinkMerged_RoundTrip(t *testing.T) {
	var reg Links
	if err := yaml.Unmarshal([]byte(rowWithoutMerge), &reg); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 4, 17, 2, 11, 0, time.UTC)
	reg.Links[0].Merged = &LinkMerge{At: at, Branch: "pi-provider", DefaultRef: "origin/main", DefaultSHA: "3f9c0a1e", Via: MergeViaPrune}
	out, err := marshalYAML(&reg)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"merged:", "branch: pi-provider", "default_ref: origin/main", "default_sha: 3f9c0a1e", "via: prune", "at: 2026-12-04T17:02:11Z"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("encoded registry missing %q:\n%s", want, out)
		}
	}
	var back Links
	if err := yaml.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	got := back.Links[0].Merged
	if got == nil || !got.At.Equal(at) || got.Branch != "pi-provider" || got.Via != MergeViaPrune || got.DefaultSHA != "3f9c0a1e" {
		t.Fatalf("merge fact did not round-trip: %+v", got)
	}
}
