package workitem

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
	"github.com/Obedience-Corp/camp/internal/paths"
	"gopkg.in/yaml.v3"
)

// DungeonedRef is a workitem found inside a dungeon by its ref.
type DungeonedRef struct {
	Path string
	Kind ItemKind
}

// FindDungeonedRef locates a workitem by ref inside the workflow, festival, and
// intent dungeons, which Discover deliberately skips. It walks only those
// trees, never projects/, and stops descending at each directory workitem or
// festival so a retired item's contents are not scanned. It returns nil when
// no dungeoned workitem carries ref.
func FindDungeonedRef(ctx context.Context, resolver *paths.Resolver, ref string) (*DungeonedRef, error) {
	var found []DungeonedRef
	for _, root := range []string{resolver.Workflow(), resolver.Festivals(), resolver.Intents()} {
		if err := walkDungeonsForRef(ctx, root, ref, &found); err != nil {
			return nil, err
		}
	}
	switch len(found) {
	case 0:
		return nil, nil
	case 1:
		return &found[0], nil
	}
	locations := make([]string, 0, len(found))
	for _, f := range found {
		locations = append(locations, f.Path)
	}
	sort.Strings(locations)
	return nil, camperrors.Newf("workitem %s is ambiguous across dungeons: %s", ref, strings.Join(locations, ", "))
}

func walkDungeonsForRef(ctx context.Context, root, ref string, found *[]DungeonedRef) error {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root && os.IsNotExist(err) {
				return fs.SkipAll
			}
			return nil //nolint:nilerr // an unreadable subtree only hides items in it
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil //nolint:nilerr // unreachable for paths under root
		}
		inDungeon := InDungeonPath(rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			if path == root {
				return nil
			}
			if hasFile(path, MetadataFilename) {
				if inDungeon && strings.EqualFold(refOfYAML(readFile(filepath.Join(path, MetadataFilename))), ref) {
					*found = append(*found, DungeonedRef{Path: path, Kind: ItemKindDirectory})
				}
				return fs.SkipDir
			}
			if hasFile(path, "fest.yaml") {
				return fs.SkipDir
			}
			return nil
		}
		if !inDungeon || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		block, ok := readFrontmatterBlock(path, frontmatterMaxHead)
		if ok && strings.EqualFold(refOfYAML(block), ref) {
			*found = append(*found, DungeonedRef{Path: path, Kind: ItemKindFile})
		}
		return nil
	})
	if err != nil {
		return camperrors.Wrapf(err, "scanning dungeons under %s", root)
	}
	return nil
}

func hasFile(dir, name string) bool {
	info, err := os.Stat(filepath.Join(dir, name))
	return err == nil && !info.IsDir()
}

func readFile(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}

func refOfYAML(block []byte) string {
	if len(block) == 0 || !strings.Contains(string(block), "ref:") {
		return ""
	}
	var doc struct {
		Ref string `yaml:"ref"`
	}
	if err := yaml.Unmarshal(block, &doc); err != nil {
		return ""
	}
	return strings.TrimSpace(doc.Ref)
}
