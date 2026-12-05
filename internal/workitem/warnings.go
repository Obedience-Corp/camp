package workitem

import (
	"fmt"
	"strings"
)

// WarningUnknownGroup is the warning code for a --group filter value that
// names no workitem group in the camp.
const WarningUnknownGroup = "unknown_group"

// Warning reports a non-fatal observation about a request. The result is
// still what the filters produced; warnings only explain surprising results.
type Warning struct {
	Code       string `json:"code"`
	Value      string `json:"value"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

var groupByKeys = []string{"attention_stage", "group", "type", "category"}

// UnknownGroupWarnings returns one warning per requested group that is not in
// known. A known group that currently matches no items is not reported, and
// neither is the empty value, which the filter treats as "ungrouped".
func UnknownGroupWarnings(requested, known []string) []Warning {
	knownSet := make(map[string]bool, len(known))
	for _, g := range known {
		knownSet[g] = true
	}
	var knownText string
	if len(known) == 0 {
		knownText = "this camp has no workitem groups"
	} else {
		knownText = "known groups: " + strings.Join(known, ", ")
	}
	var warnings []Warning
	seen := map[string]bool{}
	for _, value := range requested {
		if value == "" || knownSet[value] || seen[value] {
			continue
		}
		seen[value] = true
		w := Warning{
			Code:    WarningUnknownGroup,
			Value:   value,
			Message: fmt.Sprintf("--group %q matches no workitem group; %s", value, knownText),
		}
		for _, key := range groupByKeys {
			if value == key {
				w.Suggestion = "--group-by " + value
				break
			}
		}
		warnings = append(warnings, w)
	}
	return warnings
}

// FormatWarning renders a warning as a single stderr line.
func FormatWarning(w Warning) string {
	line := "warning: " + w.Message
	if w.Suggestion != "" {
		line += fmt.Sprintf("; did you mean `%s`? (--group filters by group name, --group-by groups the output)", w.Suggestion)
	}
	return line
}
