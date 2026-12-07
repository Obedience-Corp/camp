package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

// Manifest represents the CLI command restriction manifest.
type Manifest struct {
	// Version is an incrementing integer, not a semantic version string.
	// Other JSON surfaces use schema_version strings; this manifest predates
	// that convention and remains an integer contract.
	Version  int            `json:"version"`
	CLI      string         `json:"cli"`
	Commands []CommandEntry `json:"commands"`
	// Aliases maps each alias spelling of a command path to its canonical
	// path, for example "wi list" to "workitem list", so an enforcer can
	// decide an aliased invocation by the canonical entry.
	Aliases map[string]string `json:"aliases,omitempty"`
}

// CommandEntry represents a single command's agent restriction metadata.
type CommandEntry struct {
	Path         string `json:"path"`
	AgentAllowed bool   `json:"agent_allowed"`
	Reason       string `json:"reason,omitempty"`
	Interactive  bool   `json:"interactive,omitempty"`
}

var manifestCmd = &cobra.Command{
	Use:    "__manifest",
	Short:  "Output command manifest for daemon enforcement",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		manifest := Manifest{
			Version:  2,
			CLI:      "camp",
			Commands: []CommandEntry{},
		}
		walkCommands(cmd.Root(), "", &manifest.Commands)
		manifest.Aliases = map[string]string{}
		walkAliases(cmd.Root(), "", manifest.Aliases)
		data, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	},
}

// walkCommands recursively traverses the command tree and collects
// commands that have agent restriction annotations.
func walkCommands(cmd *cobra.Command, prefix string, entries *[]CommandEntry) {
	for _, child := range cmd.Commands() {
		path := child.Name()
		if prefix != "" {
			path = prefix + " " + child.Name()
		}

		// Hidden commands (e.g. deprecated aliases and demoted internal engines)
		// are not advertised in the agent manifest, mirroring their absence from
		// --help.
		if child.Hidden {
			continue
		}

		// Only include commands that have the agent_allowed annotation
		if val, ok := child.Annotations["agent_allowed"]; ok {
			entry := CommandEntry{
				Path:         path,
				AgentAllowed: val == "true",
			}
			if reason, ok := child.Annotations["agent_reason"]; ok {
				entry.Reason = reason
			}
			if interactive, ok := child.Annotations["interactive"]; ok {
				entry.Interactive = interactive == "true"
			}
			*entries = append(*entries, entry)
		}

		// Always recurse into subcommands regardless of parent annotation
		walkCommands(child, path, entries)
	}
}

// walkAliases records, for every visible command with aliases, each alias
// spelling of its path under its canonical parent path. A parent's alias is
// resolved first by the enforcer, so child aliases only need the canonical
// parent prefix.
func walkAliases(cmd *cobra.Command, prefix string, aliases map[string]string) {
	for _, child := range cmd.Commands() {
		if child.Hidden {
			continue
		}
		path := child.Name()
		if prefix != "" {
			path = prefix + " " + child.Name()
		}
		for _, alias := range child.Aliases {
			aliasPath := alias
			if prefix != "" {
				aliasPath = prefix + " " + alias
			}
			aliases[aliasPath] = path
		}
		walkAliases(child, path, aliases)
	}
}

func init() {
	rootCmd.AddCommand(manifestCmd)
}
