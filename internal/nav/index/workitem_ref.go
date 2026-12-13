package index

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/nav"
	"github.com/Obedience-Corp/camp/internal/workitem"
	"github.com/Obedience-Corp/camp/internal/workitem/selector"
)

var workitemRefPattern = regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(workitem.RefPrefix) + `[0-9a-f]{6}$`)

// resolveWorkitemRef resolves a WI-<hex> ref to its workitem's directory, or
// to the containing directory for a single-file workitem. An unknown ref is an
// error, never a fuzzy fallback to an unrelated target.
func resolveWorkitemRef(ctx context.Context, opts ResolveOptions) (*ResolveResult, error) {
	if opts.Category != "" && opts.Category != nav.CategoryAll {
		return nil, nil
	}
	query := strings.TrimSpace(opts.Query)
	if !workitemRefPattern.MatchString(query) {
		return nil, nil
	}
	wi, err := selector.Resolve(ctx, opts.CampaignRoot, query, selector.ResolveOptions{ReadOnly: true})
	if err != nil {
		return nil, camperrors.Wrapf(err, "resolving workitem %s", query)
	}
	path := wi.AbsPath(opts.CampaignRoot)
	if wi.ItemKind == workitem.ItemKindFile {
		path = filepath.Dir(path)
	}
	target := &Target{Name: filepath.Base(path), Path: path, Category: nav.CategoryAll}
	return &ResolveResult{Path: target.Path, Name: target.Name,
		Category: target.Category, Exact: true, Target: target}, nil
}
