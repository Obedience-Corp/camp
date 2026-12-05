package workitem

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestUnknownGroupWarnings(t *testing.T) {
	tests := []struct {
		name      string
		requested []string
		known     []string
		want      []Warning
	}{
		{name: "group-by key gets suggestion", requested: []string{"type"}, known: nil,
			want: []Warning{{Code: "unknown_group", Value: "type", Message: `--group "type" matches no workitem group; this camp has no workitem groups`, Suggestion: "--group-by type"}}},
		{name: "plain unknown has no suggestion", requested: []string{"nope"}, known: []string{"alpha", "beta"},
			want: []Warning{{Code: "unknown_group", Value: "nope", Message: `--group "nope" matches no workitem group; known groups: alpha, beta`}}},
		{name: "known group is silent", requested: []string{"alpha"}, known: []string{"alpha"}},
		{name: "mix reports only unknown", requested: []string{"alpha", "category"}, known: []string{"alpha"},
			want: []Warning{{Code: "unknown_group", Value: "category", Message: `--group "category" matches no workitem group; known groups: alpha`, Suggestion: "--group-by category"}}},
		{name: "duplicates reported once", requested: []string{"x", "x"}, known: nil,
			want: []Warning{{Code: "unknown_group", Value: "x", Message: `--group "x" matches no workitem group; this camp has no workitem groups`}}},
		{name: "no request", requested: nil, known: []string{"alpha"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UnknownGroupWarnings(tt.requested, tt.known)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestFormatWarning(t *testing.T) {
	plain := FormatWarning(Warning{Message: "m"})
	if plain != "warning: m" {
		t.Errorf("plain = %q", plain)
	}
	hint := FormatWarning(Warning{Message: "m", Suggestion: "--group-by type"})
	if !strings.Contains(hint, "did you mean `--group-by type`?") {
		t.Errorf("hint = %q", hint)
	}
}

func TestPayload_WarningsOmittedWhenEmpty(t *testing.T) {
	data, err := json.Marshal(NewPayload("/tmp", nil))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["warnings"]; ok {
		t.Error("warnings must be omitted when empty")
	}

	p := NewPayload("/tmp", nil)
	p.Warnings = UnknownGroupWarnings([]string{"type"}, nil)
	data, _ = json.Marshal(p)
	raw = map[string]json.RawMessage{}
	_ = json.Unmarshal(data, &raw)
	var got []map[string]string
	if err := json.Unmarshal(raw["warnings"], &got); err != nil {
		t.Fatalf("warnings: %v", err)
	}
	if len(got) != 1 || got[0]["code"] != "unknown_group" || got[0]["value"] != "type" || got[0]["suggestion"] != "--group-by type" || got[0]["message"] == "" {
		t.Errorf("warnings = %#v", got)
	}
}

func TestUnknownGroupWarnings_EmptyValueMatchesFilter(t *testing.T) {
	items := []WorkItem{{Group: "alpha"}, {Group: ""}, {Group: ""}}
	opts := FilterOptions{Groups: []string{""}, ShowParked: true}
	if got := FilterAdvanced(items, opts); len(got) != 2 {
		t.Fatalf("filter on empty group returned %d items, want the 2 ungrouped", len(got))
	}
	if got := UnknownGroupWarnings(opts.Groups, GroupVocabulary(items)); len(got) != 0 {
		t.Errorf("empty --group value selects ungrouped items and must not warn, got %#v", got)
	}
}
