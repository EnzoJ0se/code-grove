package workspace

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
)

func TestExecutePullBasesPlanPullsCleanProjects(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 1 || result.Skipped != 0 || result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	want := [][]string{{"/repo/backend", "git", "pull", "--ff-only", "--prune"}}
	if !reflect.DeepEqual(runner.commands, want) {
		t.Fatalf("commands = %#v, want %#v", runner.commands, want)
	}
}

func TestExecutePullBasesPlanSkipsDirtyProjects(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true}, dirty: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 0 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(runner.commands) != 0 {
		t.Fatalf("pull should not run for dirty project: %#v", runner.commands)
	}
	if result.Items[0].Detail != "dirty worktree" {
		t.Fatalf("unexpected detail: %#v", result.Items[0])
	}
}

func TestExecutePullBasesPlanContinuesAfterFailure(t *testing.T) {
	runner := &pullBasesRunner{worktrees: map[string]bool{"/repo/backend": true, "/repo/frontend": true}, failPull: map[string]bool{"/repo/backend": true}}
	plan := BuildPullBasesPlan([]discovery.Project{{Name: "backend", Path: "/repo/backend"}, {Name: "frontend", Path: "/repo/frontend"}})

	result := ExecutePullBasesPlan(context.Background(), gitclient.Client{Runner: runner}, plan)

	if result.Updated != 1 || result.Skipped != 0 || result.Failed != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(runner.commands) != 2 {
		t.Fatalf("expected both pulls to be attempted, got %#v", runner.commands)
	}
}

type pullBasesRunner struct {
	worktrees map[string]bool
	dirty     map[string]bool
	failPull  map[string]bool
	commands  [][]string
}

func (r *pullBasesRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	return nil
}

func (r *pullBasesRunner) Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	if name == "git" && len(args) == 2 && args[0] == "rev-parse" && args[1] == "--is-inside-work-tree" {
		if r.worktrees[dir] {
			return []byte("true"), nil
		}
		return nil, errors.New("not a worktree")
	}
	if name == "git" && len(args) == 2 && args[0] == "status" && args[1] == "--porcelain" {
		if r.dirty[dir] {
			return []byte(" M file.go"), nil
		}
		return []byte(""), nil
	}
	if name == "git" && len(args) == 3 && args[0] == "pull" && args[1] == "--ff-only" && args[2] == "--prune" {
		r.commands = append(r.commands, append([]string{dir, name}, args...))
		if r.failPull[dir] {
			return nil, errors.New("not fast-forward")
		}
		return []byte("Already up to date."), nil
	}
	return nil, errors.New("not implemented")
}
