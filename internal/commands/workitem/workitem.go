package workitem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/Obedience-Corp/camp/internal/config"
	"github.com/Obedience-Corp/camp/internal/editor"
	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/jsoncontract"
	"github.com/Obedience-Corp/camp/internal/paths"
	"github.com/Obedience-Corp/camp/internal/pathutil"
	"github.com/Obedience-Corp/camp/internal/tokens"
	wkitem "github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/links"
	"github.com/Obedience-Corp/camp/internal/workitem/priority"
	wktui "github.com/Obedience-Corp/camp/internal/workitem/tui"
)

// NewWorkitemCommand creates the camp workitem command.
func NewWorkitemCommand() *cobra.Command {
	var (
		flagJSON            bool
		flagList            bool
		flagPrint           bool
		flagPathOutput      string
		flagTypes           []string
		flagCategories      []string
		flagStatuses        []string
		flagStages          []string
		flagAttentionStages []string
		flagGroups          []string
		flagGroupBy         string
		flagShowParked      bool
		flagLimit           int
		flagQuery           string
		flagTokenModel      string
		flagNoTokens        bool
	)

	cmd := &cobra.Command{
		Use:     "workitem",
		Aliases: []string{"wi", "workitems"},
		Short:   "View active camp work items",
		Long: `View active camp work items.

Launches an interactive dashboard on a TTY. Non-interactive callers must pass
--json, --list, or --print.

Examples:
  camp workitem                       # interactive dashboard
  camp workitem --json --type design  # JSON, filtered by type
  camp workitem --list                # compact grouped list
  camp workitem --print               # print a path for shell integration`,
		Annotations: map[string]string{
			"agent_allowed": "true",
			"agent_reason":  "Supports --json for non-interactive output",
		},
		// No positionals: otherwise unknown words (e.g. the removed
		// `current` subcommand) fall through as args and silently list.
		Args: jsoncontract.Args(wkitem.SchemaVersion, func() bool { return flagJSON }, cobra.NoArgs),
		RunE: jsoncontract.RunE(wkitem.SchemaVersion, func() bool { return flagJSON }, func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			if err := validateFlags(flagJSON, flagList, flagPrint, flagPathOutput, flagTypes, flagCategories, flagStages, flagAttentionStages, flagGroups, flagGroupBy); err != nil {
				return err
			}
			if err := validateDisplayStatuses(flagStatuses); err != nil {
				return err
			}
			warnDeprecatedStatus(cmd, flagStatuses)

			interactive := isInteractive()
			if needsExplicitOutputMode(interactive, flagJSON, flagList, flagPrint, flagPathOutput) {
				return camperrors.New("non-interactive use requires --json, --list, or --print flag")
			}

			state, err := discoverWorkitems(ctx)
			if err != nil {
				return err
			}
			filters := wkitem.FilterOptions{
				Types:           flagTypes,
				Categories:      flagCategories,
				Statuses:        flagStatuses,
				LifecycleStages: flagStages,
				AttentionStages: flagAttentionStages,
				Groups:          flagGroups,
				Query:           flagQuery,
				ShowParked:      flagShowParked,
			}

			displayGroupBy := flagGroupBy
			if flagList && !cmd.Flags().Changed("group-by") {
				displayGroupBy = "group"
			}

			// Interactive TUI: pass the full discovery set + editable prefilters
			// (same contract as `camp workitem list`). Do not pre-slice allItems.
			if interactive && !flagList && !flagJSON {
				return runTUIWithFilters(ctx, state, filters, flagPrint, flagPathOutput)
			}

			items := wkitem.FilterAdvanced(state.items, filters)
			if flagLimit > 0 && flagLimit < len(items) {
				items = items[:flagLimit]
			}

			switch {
			case flagList:
				groupFilterWarnings(cmd, state, flagGroups, false)
				annotateTokens(ctx, state.campaignRoot, items, flagTokenModel, flagNoTokens)
				return outputList(cmd.OutOrStdout(), items, displayGroupBy, triageNoticeLine(ctx, state.campaignRoot))
			case flagJSON:
				annotateTokens(ctx, state.campaignRoot, items, flagTokenModel, flagNoTokens)
				return outputJSON(state.campaignRoot, state.cfg, state.registry, items, displayGroupBy, groupFilterWarnings(cmd, state, flagGroups, true))
			default:
				// Non-interactive --print/--path-output: output first item path directly.
				if len(items) == 0 {
					return camperrors.Newf("no work items found")
				}
				return outputSelectedPath(items[0], flagPrint, flagPathOutput)
			}
		}),
	}
	cmd.SetFlagErrorFunc(jsoncontract.FlagErrorFunc(wkitem.SchemaVersion, func() bool { return flagJSON }))

	cmd.Flags().BoolVar(&flagJSON, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&flagList, "list", false, "Output a compact grouped list")
	cmd.Flags().BoolVar(&flagPrint, "print", false, "Print path only")
	cmd.Flags().StringVar(&flagPathOutput, "path-output", "", "Write selected relative path to file")
	_ = cmd.Flags().MarkHidden("path-output")
	cmd.Flags().StringArrayVar(&flagTypes, "type", nil, "Filter by workflow type")
	cmd.Flags().StringArrayVar(&flagCategories, "category", nil, "Filter by workflow category")
	cmd.Flags().StringArrayVar(&flagStatuses, "status", nil, "Deprecated: use --stage and/or --attention-stage")
	cmd.Flags().StringArrayVar(&flagStages, "stage", nil, "Filter by lifecycle stage")
	cmd.Flags().StringArrayVar(&flagAttentionStages, "attention-stage", nil, "Filter by attention stage")
	cmd.Flags().StringArrayVar(&flagGroups, "group", nil, "Filter by workitem group")
	cmd.Flags().StringVar(&flagGroupBy, "group-by", "attention_stage", "Group sections")
	cmd.Flags().BoolVar(&flagShowParked, "show-parked", false, "Include parked workitems")
	cmd.Flags().IntVar(&flagLimit, "limit", 0, "Maximum items to return")
	cmd.Flags().StringVar(&flagQuery, "query", "", "Filter by search query")
	cmd.Flags().StringVar(&flagTokenModel, "token-model", tokens.DefaultModel, "Tokenizer model for token counts")
	cmd.Flags().BoolVar(&flagNoTokens, "no-tokens", false, "Skip token count annotation")

	cmd.AddCommand(newCreateCommand())
	cmd.AddCommand(newAdoptCommand())
	cmd.AddCommand(newLinkCommand())
	cmd.AddCommand(newUnlinkCommand())
	cmd.AddCommand(newLinksCommand())
	cmd.AddCommand(newWorktreeCommand())
	cmd.AddCommand(newResolveCommand())
	cmd.AddCommand(newIDCommand())
	cmd.AddCommand(newPriorityCommand())
	cmd.AddCommand(newStageCommand())
	cmd.AddCommand(newGroupCommand())
	cmd.AddCommand(newPromoteCommand())
	cmd.AddCommand(newDemoteCommand())
	cmd.AddCommand(newSweepCommand())
	cmd.AddCommand(newCompletionCommand())
	cmd.AddCommand(newRenameCommand())
	cmd.AddCommand(newConvertCommand())
	cmd.AddCommand(newDoctorCommand())
	cmd.AddCommand(newValidateCommand())
	cmd.AddCommand(newRepairCommand())
	cmd.AddCommand(newSplitCommand())
	cmd.AddCommand(newCommitCommand())
	cmd.AddCommand(newCommitsCommand())
	cmd.AddCommand(newListCommand())

	return cmd
}

type discoveredWorkitems struct {
	cfg          *config.CampaignConfig
	campaignRoot string
	resolver     *paths.Resolver
	items        []wkitem.WorkItem
	registry     *links.Links
	store        *priority.Store
	storePath    string
}

func discoverWorkitems(ctx context.Context) (*discoveredWorkitems, error) {
	cfg, campaignRoot, err := config.LoadCampaignConfigFromCwd(ctx)
	if err != nil {
		return nil, camperrors.Wrap(err, "not in a camp directory")
	}
	campaignRoot, err = pathutil.ResolveRoot(campaignRoot)
	if err != nil {
		return nil, camperrors.Wrap(err, "resolving camp root")
	}
	resolver := paths.NewResolverFromConfig(campaignRoot, cfg)
	items, err := wkitem.Discover(ctx, campaignRoot, resolver)
	if err != nil {
		return nil, camperrors.Wrap(err, "discovering work items")
	}
	items = wkitem.ApplyWorkflowCategories(items, cfg.WorkflowCategoryForType)
	storePath := priority.StorePath(campaignRoot)
	store, err := priority.Load(storePath)
	if err != nil {
		return nil, camperrors.Wrap(err, "loading priority store")
	}
	items = priority.Apply(store, items)
	wkitem.Sort(items)
	registry := loadLinkRegistryForDisplay(ctx, campaignRoot)
	annotateProjectLinks(scopeLayout(cfg), registry, items)
	return &discoveredWorkitems{
		cfg: cfg, campaignRoot: campaignRoot, resolver: resolver,
		items: items, registry: registry, store: store, storePath: storePath,
	}, nil
}

// loadLinkRegistryForDisplay reads links.yaml for read-only annotation. A
// malformed registry must not hard-fail a listing that was registry-independent
// before the annotation existed, so it warns and returns nil, mirroring
// doctor's continue posture.
func loadLinkRegistryForDisplay(ctx context.Context, campaignRoot string) *links.Links {
	registry, err := links.Load(ctx, campaignRoot)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr,
			"warning: could not read links.yaml (%v); showing projects without link annotation; run `camp workitem doctor --fix`\n", err)
		return nil
	}
	return registry
}

// annotateTokens counts tokens for each work item's primary document using
// the tcount tokenizer and sets TokenCount on the item. When noTokens is true
// or the counter cannot be initialized, annotation is skipped silently: the
// listing remains correct, only the token_count field/column is absent.
func annotateTokens(ctx context.Context, campaignRoot string, items []wkitem.WorkItem, model string, noTokens bool) {
	if noTokens || len(items) == 0 {
		return
	}
	counter, err := tokens.NewCounter(model, campaignRoot)
	if err != nil {
		return
	}
	tokens.AnnotateItems(ctx, counter, campaignRoot, items)
	_ = counter.SaveCache()
}

func outputSelectedPath(item wkitem.WorkItem, printOnly bool, pathOutput string) error {
	path := selectedJumpPath(item)
	if pathOutput != "" {
		return os.WriteFile(pathOutput, []byte(path), 0o600)
	}
	if printOnly {
		fmt.Println(path)
		return nil
	}
	fmt.Printf("cd %s\n", path)
	return nil
}

type selectedAction string

const (
	selectedActionJumpDirectory selectedAction = "jump_directory"
	selectedActionOpenEditor    selectedAction = "open_editor"
)

func selectedDefaultAction(item wkitem.WorkItem) selectedAction {
	if item.ItemKind == wkitem.ItemKindFile {
		return selectedActionOpenEditor
	}
	return selectedActionJumpDirectory
}

func selectedJumpPath(item wkitem.WorkItem) string {
	if item.ItemKind == wkitem.ItemKindFile {
		return filepath.Dir(item.RelativePath)
	}
	return item.RelativePath
}

func selectedOpenPath(item wkitem.WorkItem, campaignRoot string) string {
	if item.PrimaryDoc != "" {
		return item.AbsPrimaryDoc(campaignRoot)
	}
	if item.RelativePath != "" {
		return item.AbsPath(campaignRoot)
	}
	return ""
}

func runSelectedAction(ctx context.Context, item wkitem.WorkItem, printOnly bool, pathOutput string, campaignRoot string) error {
	if printOnly {
		return outputSelectedPath(item, true, "")
	}
	if selectedDefaultAction(item) == selectedActionOpenEditor {
		return openSelectedItem(ctx, item, campaignRoot)
	}
	return outputSelectedPath(item, false, pathOutput)
}

func openSelectedItem(ctx context.Context, item wkitem.WorkItem, campaignRoot string) error {
	path := selectedOpenPath(item, campaignRoot)
	if path == "" {
		return camperrors.Newf("selected work item has no path to open")
	}
	editorName := editor.GetEditor(ctx)
	cmd := editor.BuildEditorCommand(ctx, editorName, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return camperrors.Wrap(err, "opening selected work item")
	}
	return nil
}

// needsExplicitOutputMode reports whether an invocation has no way to present
// results: no terminal for the TUI and no explicit non-interactive output mode.
func needsExplicitOutputMode(interactive, jsonMode, listMode, printMode bool, pathOutput string) bool {
	return !interactive && !jsonMode && !listMode && !printMode && pathOutput == ""
}

func isInteractive() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func validateFlags(jsonMode, listMode, printMode bool, pathOutput string, types, categories, stages, attentionStages, groups []string, groupBy string) error {
	for _, t := range types {
		if err := validateSlug(t); err != nil {
			return camperrors.NewValidation("type",
				fmt.Sprintf("invalid --type value %q: must be a path-safe workflow type (no '/', '\\', whitespace, or control chars; no leading '.' or '-'; max 80 chars)", t), nil)
		}
	}
	for _, c := range categories {
		if err := validateSlug(c); err != nil {
			return camperrors.NewValidation("category",
				fmt.Sprintf("invalid --category value %q: must be a path-safe workflow category (no '/', '\\', whitespace, or control chars; no leading '.' or '-'; max 80 chars)", c), nil)
		}
	}
	for _, s := range stages {
		if !wkitem.IsValidStageForTypes(wkitem.LifecycleStage(s), types) {
			return camperrors.NewValidation("stage",
				fmt.Sprintf("unknown --stage value: %q (valid stages depend on --type; built-in stages: none, inbox, ready, active, planning, ritual, chains)", s), nil)
		}
	}
	for _, s := range attentionStages {
		if !isValidAttentionStage(s) {
			return camperrors.NewValidation("attention_stage",
				fmt.Sprintf("unknown --attention-stage value: %q (valid: current, next, active, parked)", s), nil)
		}
	}
	for _, group := range groups {
		if !priority.ValidGroup(group) {
			return camperrors.NewValidation("group",
				fmt.Sprintf("invalid --group value %q: must be lowercase letters, numbers, dash, or underscore; no leading dash or dot; max 80 chars", group), nil)
		}
	}
	switch groupBy {
	case "", "attention_stage", "group", "type", "category":
	default:
		return camperrors.NewValidation("group_by",
			fmt.Sprintf("unknown --group-by value %q (valid: attention_stage, group, type, category)", groupBy), nil)
	}
	if jsonMode && printMode {
		return camperrors.NewValidation("output_mode", "--json and --print are mutually exclusive", nil)
	}
	if jsonMode && listMode {
		return camperrors.NewValidation("output_mode", "--json and --list are mutually exclusive", nil)
	}
	if listMode && printMode {
		return camperrors.NewValidation("output_mode", "--list and --print are mutually exclusive", nil)
	}
	if jsonMode && pathOutput != "" {
		return camperrors.NewValidation("output_mode", "--json and --path-output are mutually exclusive", nil)
	}
	if listMode && pathOutput != "" {
		return camperrors.NewValidation("output_mode", "--list and --path-output are mutually exclusive", nil)
	}
	if printMode && pathOutput != "" {
		return camperrors.NewValidation("output_mode", "--print and --path-output are mutually exclusive", nil)
	}
	return nil
}

func validateDisplayStatuses(statuses []string) error {
	for _, status := range statuses {
		if !wkitem.IsDisplayStatus(status) {
			return camperrors.NewValidation("status",
				fmt.Sprintf("unknown --status value %q (valid: %s)", status, strings.Join(wkitem.DisplayStatusVocabulary(), ", ")), nil)
		}
	}
	return nil
}

// warnDeprecatedStatus writes a deprecation notice to stderr when --status is
// used. It does not alter behavior: --status still filters exactly as before,
// and --json output is unchanged. The notice names the replacement flags so a
// user or agent knows which of the two real axes (lifecycle stage or attention
// stage) to use instead of the ambiguous union.
// groupFilterWarnings reports --group values that match no group among all
// discovered items, and prints them to stderr unless the caller emits JSON.
func groupFilterWarnings(cmd *cobra.Command, state *discoveredWorkitems, groups []string, jsonOut bool) []wkitem.Warning {
	warnings := wkitem.UnknownGroupWarnings(groups, wkitem.GroupVocabulary(state.items))
	if !jsonOut {
		for _, w := range warnings {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), wkitem.FormatWarning(w))
		}
	}
	return warnings
}

func warnDeprecatedStatus(cmd *cobra.Command, statuses []string) {
	if len(statuses) == 0 {
		return
	}
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(),
		"warning: --status is deprecated and will be removed in a future release; use --stage (lifecycle) and/or --attention-stage instead.")
}

func outputJSON(campaignRoot string, cfg *config.CampaignConfig, registry *links.Links, items []wkitem.WorkItem, groupBy string, warnings []wkitem.Warning) error {
	// Annotate each item's projects: with its primary designation from
	// links.yaml, and append the projects it reaches only through a link, so
	// the JSON projects field is the merged view. Both --json call sites
	// (list.go, workitem.go) route through here. The registry comes from
	// discovery, which already warned and passed nil if it could not be read;
	// mergeProjectRefs treats a nil registry as no primaries.
	for i := range items {
		items[i].ProjectRefs = mergeProjectRefs(campaignRoot, items[i], registry)
	}
	payload := wkitem.NewPayloadWithGrouping(campaignRoot, items, groupBy)
	payload.CategoryVocabulary = categoryVocabulary(cfg)
	payload.Warnings = warnings
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func categoryVocabulary(cfg *config.CampaignConfig) []wkitem.CategoryVocabEntry {
	cats := cfg.WorkflowCategories()
	keys := cfg.OrderedWorkflowCategoryKeys()
	out := make([]wkitem.CategoryVocabEntry, 0, len(keys))
	for _, k := range keys {
		c := cats[k]
		out = append(out, wkitem.CategoryVocabEntry{Key: k, Label: c.Label, Description: c.Description})
	}
	return out
}

func runTUIWithFilters(ctx context.Context, state *discoveredWorkitems, filters wkitem.FilterOptions, printOnly bool, pathOutput string) error {
	if len(state.items) == 0 {
		return camperrors.Newf("no work items found")
	}
	model := wktui.New(ctx, state.items, state.campaignRoot, state.resolver, state.store, state.storePath, filters.ShowParked)
	model.SetCategoryResolver(state.cfg.WorkflowCategoryForType)
	model.SetInitialFilters(filters)
	model.SetTriageBanner(triageNoticeLine(ctx, state.campaignRoot))
	p := tea.NewProgram(model, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return camperrors.Wrap(err, "TUI error")
	}
	m, ok := result.(wktui.Model)
	if !ok || m.Selected == nil {
		return nil
	}
	return runSelectedAction(ctx, *m.Selected, printOnly, pathOutput, state.campaignRoot)
}
