package git

import (
	"context"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
)

// ErrNoDefaultRef means no origin/HEAD, origin/main, origin/master, main, or
// master resolves locally.
var ErrNoDefaultRef = camperrors.New("no default branch ref")

// LocalDefaultRef returns the full default ref (origin/main, or local main
// when there is no remote-tracking ref) from local refs only. It never
// fetches and never runs `git remote set-head --auto`.
func LocalDefaultRef(ctx context.Context, repoPath string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var candidates []string
	if branch := symbolicRefOriginHead(ctx, repoPath); branch != "" {
		candidates = append(candidates, "origin/"+branch)
	}
	candidates = append(candidates, "origin/main", "origin/master", "main", "master")
	for _, ref := range candidates {
		if _, err := Output(ctx, repoPath, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			return ref, nil
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	return "", ErrNoDefaultRef
}
