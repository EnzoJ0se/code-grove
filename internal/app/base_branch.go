package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/metadata"
	"github.com/enzojose/code-grove/internal/workspace"
)

func resolveCreateBaseOverride(ctx context.Context, cfg config.Config, prompter interactive.Prompter, baseOverride string, shouldPrompt bool) (string, error) {
	if baseOverride != "" || !shouldPrompt || !cfg.Interactive.Enabled {
		return baseOverride, nil
	}
	selected, err := prompter.Select(ctx, "Base Branch", []interactive.Option{
		{Label: "Auto-detect per project", Value: "auto"},
		{Label: "Use one branch for all selected projects", Value: "custom"},
		{Label: "Cancel", Value: "cancel"},
	})
	if err != nil {
		return "", err
	}
	switch selected.Value {
	case "auto":
		return "", nil
	case "custom":
		return promptBaseBranch(prompter)
	case "cancel":
		return "", interactive.ErrCancelled
	default:
		return "", fmt.Errorf("unsupported base branch option: %s", selected.Value)
	}
}

func resolveAddPlanOptions(ctx context.Context, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, baseOverride string, shouldPrompt bool) (workspace.AddPlanOptions, error) {
	if baseOverride != "" {
		return workspace.AddPlanOptions{BaseBranch: baseOverride, Mode: workspace.AddBaseBranchCustom}, nil
	}
	if !shouldPrompt || !cfg.Interactive.Enabled {
		return workspace.AddPlanOptions{Mode: workspace.AddBaseBranchWorkspace}, nil
	}
	meta, exists, err := metadata.Read(ws.Path)
	if err != nil {
		return workspace.AddPlanOptions{}, err
	}
	options := []interactive.Option{}
	if exists && meta.BaseBranch != nil && *meta.BaseBranch != "" {
		options = append(options, interactive.Option{Label: "Use workspace base branch: " + *meta.BaseBranch, Value: "workspace"})
	}
	options = append(options,
		interactive.Option{Label: "Auto-detect per project", Value: "auto"},
		interactive.Option{Label: "Use one branch for selected projects", Value: "custom"},
		interactive.Option{Label: "Cancel", Value: "cancel"},
	)
	selected, err := prompter.Select(ctx, "Base Branch", options)
	if err != nil {
		return workspace.AddPlanOptions{}, err
	}
	switch selected.Value {
	case "workspace":
		return workspace.AddPlanOptions{Mode: workspace.AddBaseBranchWorkspace}, nil
	case "auto":
		return workspace.AddPlanOptions{Mode: workspace.AddBaseBranchAutoDetect}, nil
	case "custom":
		branch, err := promptBaseBranch(prompter)
		if err != nil {
			return workspace.AddPlanOptions{}, err
		}
		return workspace.AddPlanOptions{BaseBranch: branch, Mode: workspace.AddBaseBranchCustom}, nil
	case "cancel":
		return workspace.AddPlanOptions{}, interactive.ErrCancelled
	default:
		return workspace.AddPlanOptions{}, fmt.Errorf("unsupported base branch option: %s", selected.Value)
	}
}

func promptBaseBranch(prompter interactive.Prompter) (string, error) {
	branch, err := prompter.Input("Base branch")
	if err != nil {
		return "", err
	}
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return "", interactive.ErrCancelled
	}
	return branch, nil
}
