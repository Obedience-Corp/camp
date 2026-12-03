package landed

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	camperrors "github.com/Obedience-Corp/camp/internal/errors"
)

type ReadOptions struct {
	Timeout time.Duration
	Workers int
}

// ReadAll reads each repository once with bounded parallelism. A per-repo
// failure or timeout lands in that repo's Err; only cancellation of ctx
// itself is returned.
func ReadAll(ctx context.Context, reader FactsReader, repos []string, opts ReadOptions) (map[string]RepoFacts, error) {
	repos = uniqueSorted(repos)
	out := make(map[string]RepoFacts, len(repos))
	if len(repos) == 0 {
		return out, ctx.Err()
	}
	workers := min(max(opts.Workers, 1), len(repos))
	jobs := make(chan string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for repo := range jobs {
				facts := readOne(ctx, reader, repo, opts.Timeout)
				mu.Lock()
				out[repo] = facts
				mu.Unlock()
			}
		})
	}
	for _, repo := range repos {
		select {
		case jobs <- repo:
		case <-ctx.Done():
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func readOne(ctx context.Context, reader FactsReader, repo string, timeout time.Duration) RepoFacts {
	if err := ctx.Err(); err != nil {
		return RepoFacts{Err: err}
	}
	rctx, cancel := ctx, context.CancelFunc(func() {})
	if timeout > 0 {
		rctx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()
	facts, err := reader.Read(rctx, repo)
	switch {
	case ctx.Err() != nil:
		return RepoFacts{Err: ctx.Err()}
	case errors.Is(rctx.Err(), context.DeadlineExceeded):
		return RepoFacts{Err: camperrors.Newf("git read timed out after %s", timeout)}
	case err != nil:
		return RepoFacts{Err: err}
	}
	return facts
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
