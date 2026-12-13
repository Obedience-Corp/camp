package index

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Obedience-Corp/camp/internal/config"
	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/nav"
	"github.com/Obedience-Corp/camp/internal/paths"
	"github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/selector"
)

var workitemRefPattern = regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(workitem.RefPrefix) + `[0-9a-f]{6}$`)

// resolveWorkitemRef resolves a WI-<hex> ref to its workitem's directory, or
// to the containing directory for a single-file workitem. Active workitems are
// matched first; a ref that has been promoted or moved into a dungeon is found
// there. An unknown ref is an error, never a fuzzy fallback.
func resolveWorkitemRef(ctx context.Context, opts ResolveOptions) (*ResolveResult, error) {
	if opts.Category != "" && opts.Category != nav.CategoryAll {
		return nil, nil
	}
	query := strings.TrimSpace(opts.Query)
	if !workitemRefPattern.MatchString(query) {
		return nil, nil
	}
	wi, err := selector.Resolve(ctx, opts.CampaignRoot, query, selector.ResolveOptions{ReadOnly: true})
	if err == nil {
		return workitemRefResult(wi.AbsPath(opts.CampaignRoot), wi.ItemKind), nil
	}
	if !errors.Is(err, selector.ErrSelectorNotFound) {
		return nil, camperrors.Wrapf(err, "resolving workitem %s", query)
	}
	cfg, cfgErr := config.ReadCampaignConfig(ctx, opts.CampaignRoot)
	if cfgErr != nil {
		return nil, camperrors.Wrap(cfgErr, "load camp config")
	}
	dungeoned, findErr := workitem.FindDungeonedRef(ctx, paths.NewResolverFromConfig(opts.CampaignRoot, cfg), query)
	if findErr != nil {
		return nil, findErr
	}
	if dungeoned == nil {
		return nil, camperrors.Wrapf(err, "resolving workitem %s (searched active workitems and dungeons)", query)
	}
	return workitemRefResult(dungeoned.Path, dungeoned.Kind), nil
}

func workitemRefResult(path string, kind workitem.ItemKind) *ResolveResult {
	if kind == workitem.ItemKindFile {
		path = filepath.Dir(path)
	}
	target := &Target{Name: filepath.Base(path), Path: path, Category: nav.CategoryAll}
	return &ResolveResult{Path: target.Path, Name: target.Name,
		Category: target.Category, Exact: true, Target: target}
}
