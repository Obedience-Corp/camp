package landed

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type stubReader struct {
	block map[string]bool
	fail  map[string]error
	calls atomic.Int32
}

func (s *stubReader) Read(ctx context.Context, repo string) (RepoFacts, error) {
	s.calls.Add(1)
	if s.block[repo] {
		<-ctx.Done()
		return RepoFacts{}, ctx.Err()
	}
	if err := s.fail[repo]; err != nil {
		return RepoFacts{}, err
	}
	return RepoFacts{DefaultRef: "origin/main"}, nil
}

func TestReadAll_TimeoutIsolatedToItsRepo(t *testing.T) {
	r := &stubReader{block: map[string]bool{"projects/slow": true}}
	started := time.Now()
	facts, err := ReadAll(context.Background(), r, []string{"projects/slow", "projects/a", "projects/b"}, ReadOptions{Timeout: 50 * time.Millisecond, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 2*time.Second {
		t.Fatalf("a slow repo held the pass for %s", time.Since(started))
	}
	if facts["projects/slow"].Err == nil || !strings.Contains(facts["projects/slow"].Err.Error(), "timed out") {
		t.Errorf("slow repo err = %v, want a timeout", facts["projects/slow"].Err)
	}
	for _, repo := range []string{"projects/a", "projects/b"} {
		if facts[repo].Err != nil || facts[repo].DefaultRef != "origin/main" {
			t.Errorf("%s = %+v, want read", repo, facts[repo])
		}
	}
}

func TestReadAll_ReadErrorStaysOnItsRepo(t *testing.T) {
	r := &stubReader{fail: map[string]error{"projects/a": errors.New("no default branch ref")}}
	facts, err := ReadAll(context.Background(), r, []string{"projects/a", "projects/b", "projects/a", ""}, ReadOptions{Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.calls.Load(); got != 2 {
		t.Errorf("read %d times, want each distinct repo once", got)
	}
	if facts["projects/a"].Err == nil || facts["projects/b"].Err != nil {
		t.Errorf("facts = %+v", facts)
	}
}

func TestReadAll_CancelledContextReturnsPromptly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := &stubReader{block: map[string]bool{"projects/a": true, "projects/b": true}}
	done := make(chan error, 1)
	go func() {
		_, err := ReadAll(ctx, r, []string{"projects/a", "projects/b", "projects/c"}, ReadOptions{Workers: 1})
		done <- err
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ReadAll did not return after cancellation")
	}
}

func TestTagRefs(t *testing.T) {
	tests := []struct {
		name, subject, body string
		want                []string
	}{
		{"subject tag", "[obey-campaign:8deed8b4-WI-c698b0] pi: add client", "", []string{"WI-c698b0"}},
		{"squash body bullets", "pi adapter (#565)", "* [obey-campaign:8deed8b4-WI-c698b0] pi: adapter\n\n* [obey-campaign:8deed8b4-WI-0e212d] other\n* [obey-campaign:8deed8b4-WI-c698b0] fix", []string{"WI-c698b0", "WI-0e212d"}},
		{"prose mention is not a tag", "Update README (#9)", "Tracks WI-87f1f0. See [WI-d809ee](https://example)", nil},
		{"untagged", "plain commit", "", nil},
		{"another camp's tag on the same ref is not ours", "[obey-campaign:0ddba11a-WI-c698b0] collision", "* [other:0ddba11a-WI-0e212d] squashed", nil},
		{"only this camp's tags in a mixed squash body", "mixed (#7)", "* [obey-campaign:0ddba11a-WI-0e212d] theirs\n* [obey-campaign:8deed8b4-WI-c698b0] ours", []string{"WI-c698b0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TagRefs("8deed8b4-442e-42eb-837f-15e4f7200572", tt.subject, tt.body); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TagRefs = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTagRefs_CampWithoutIDMatchesNothing(t *testing.T) {
	if got := TagRefs("", "[obey-campaign:8deed8b4-WI-c698b0] work", ""); got != nil {
		t.Errorf("TagRefs with no camp id = %v, want nil", got)
	}
}
