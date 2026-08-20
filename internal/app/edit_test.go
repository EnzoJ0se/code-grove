package app

import (
	"context"
	"strings"
	"testing"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/run"
	"github.com/enzojose/code-grove/internal/workspace"
)

func TestRunEditBack(t *testing.T) {
	err := runEdit(context.Background(), &appState{runner: run.ExecRunner{}}, config.Defaults(), fakePrompter{selectValue: "back"}, workspace.Workspace{Name: "task", Path: t.TempDir()}, editOptions{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunEditRemoveProjectDelegates(t *testing.T) {
	err := runEdit(context.Background(), &appState{runner: run.ExecRunner{}}, config.Defaults(), fakePrompter{selectValue: "remove-project"}, workspace.Workspace{Name: "task", Path: t.TempDir()}, editOptions{})
	if err == nil || !strings.Contains(err.Error(), "no linked worktree projects found") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type fakePrompter struct {
	selectValue  string
	inputValue   string
	multiValues  []string
	confirmValue bool
}

func (f fakePrompter) Select(ctx context.Context, prompt string, options []interactive.Option) (interactive.Option, error) {
	for _, option := range options {
		if option.Value == f.selectValue {
			return option, nil
		}
	}
	return interactive.Option{}, nil
}

func (f fakePrompter) MultiSelect(ctx context.Context, prompt string, options []interactive.Option) ([]interactive.Option, error) {
	selected := make([]interactive.Option, 0, len(f.multiValues))
	for _, value := range f.multiValues {
		for _, option := range options {
			if option.Value == value {
				selected = append(selected, option)
				break
			}
		}
	}
	return selected, nil
}

func (f fakePrompter) Input(prompt string) (string, error) {
	return f.inputValue, nil
}

func (f fakePrompter) Confirm(prompt string, defaultValue bool) (bool, error) {
	if f.confirmValue {
		return true, nil
	}
	return defaultValue, nil
}
