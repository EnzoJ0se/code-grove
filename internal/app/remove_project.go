package app

import (
	"context"
	"fmt"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/hooks"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

type removeProjectOptions struct {
	projectNames []string
	yes          bool
	jsonOut      bool
}

func newRemoveProjectCommand(state *appState) *cobra.Command {
	options := removeProjectOptions{}
	cmd := &cobra.Command{
		Use:   "remove-project [workspace]",
		Short: "Remove projects from a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			ws, err := resolveWorkspaceArg(cmd.Context(), cfg, args)
			if err != nil {
				if handleInteractiveCancel(err) {
					return nil
				}
				return err
			}
			prompter, err := prompterForConfig(cfg)
			if err != nil {
				return err
			}
			return runRemoveProject(cmd.Context(), state, cfg, prompter, ws, options)
		},
	}
	cmd.Flags().StringArrayVar(&options.projectNames, "project", nil, "remove project by name without selecting interactively")
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation after safety checks pass")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

func runRemoveProject(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, options removeProjectOptions) error {
	names := options.projectNames
	git := gitclient.Client{Runner: state.runner}
	if len(names) == 0 {
		selected, err := selectRemoveProjects(ctx, git, prompter, ws)
		if err != nil {
			if handleInteractiveCancel(err) {
				return nil
			}
			return err
		}
		names = selected
	}
	if len(names) == 0 {
		return fmt.Errorf("no projects selected; select at least one linked worktree or use --project <name>")
	}
	plan, err := workspace.BuildRemoveProjectPlan(ctx, cfg, git, ws, names)
	if err != nil {
		return err
	}
	if !options.jsonOut {
		printRemoveProjectPlan(plan)
	}
	if hasBlockedRemoveProjectItems(plan) {
		return fmt.Errorf("remove-project blocked by safety checks")
	}
	if cfg.Safety.RequireConfirmation && !options.yes {
		confirmed, err := prompter.Confirm(fmt.Sprintf("Remove %d project(s) from workspace %q?", len(plan.Items), plan.Workspace.Name), false)
		if err != nil {
			return err
		}
		if !confirmed {
			printCancelled()
			return nil
		}
	}
	for _, item := range plan.Items {
		if item.Action != workspace.RemoveProjectActionRemove {
			continue
		}
		if _, err := hooks.Run(ctx, state.runner, cfg, "project.removing", removeProjectHookContext(plan.Workspace, item.Project), false); err != nil {
			return err
		}
	}
	result := workspace.ExecuteRemoveProjectPlan(ctx, git, plan)
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else {
		printRemoveProjectResult(result)
	}
	if result.Failed > 0 {
		return fmt.Errorf("project removal finished with %d failure(s)", result.Failed)
	}
	for _, project := range result.RemovedProjects {
		if _, err := hooks.Run(ctx, state.runner, cfg, "project.removed", removeProjectHookContext(plan.Workspace, project), false); err != nil {
			return err
		}
	}
	return nil
}

func selectRemoveProjects(ctx context.Context, git gitclient.Client, prompter interactive.Prompter, ws workspace.Workspace) ([]string, error) {
	info, err := workspace.Inspect(ctx, git, ws)
	if err != nil {
		return nil, err
	}
	options := []interactive.Option{}
	for _, project := range info.Projects {
		if !project.IsLinkedWorktree {
			continue
		}
		options = append(options, interactive.Option{Label: removableProjectOptionLabel(project), Value: project.Name})
	}
	if len(options) == 0 {
		return nil, fmt.Errorf("no linked worktree projects found in workspace %q", ws.Name)
	}
	selected, err := prompter.MultiSelect(ctx, "Select projects to remove", options)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(selected))
	for _, option := range selected {
		names = append(names, option.Value)
	}
	return names, nil
}

func printRemoveProjectPlan(plan workspace.RemoveProjectPlan) {
	printTitle("Remove Project Plan")
	printSection("Workspace")
	printKeyValue("Name", plan.Workspace.Name)
	printKeyValue("Path", plan.Workspace.Path)
	printSection("Projects")
	rows := make([][]string, 0, len(plan.Items))
	for _, item := range plan.Items {
		rows = append(rows, []string{item.Project.Name, yesNo(item.Project.Dirty), string(item.Action), item.Project.Path})
	}
	printTable([]tableColumn{{Header: "PROJECT", Width: 24}, {Header: "DIRTY", Width: 8}, {Header: "ACTION", Width: 24}, {Header: "PATH"}}, rows)
}

func printRemoveProjectResult(result workspace.RemoveProjectResult) {
	printTitle("Project Removal Complete")
	printKeyValue("Workspace", result.Plan.Workspace.Path)
	printKeyValue("Removed", result.Removed)
	printKeyValue("Skipped", result.Skipped)
	printKeyValue("Failed", result.Failed)
}

func hasBlockedRemoveProjectItems(plan workspace.RemoveProjectPlan) bool {
	for _, item := range plan.Items {
		if item.Action == workspace.RemoveProjectActionBlockedDirty || item.Action == workspace.RemoveProjectActionError || item.Action == workspace.RemoveProjectActionSkipNotLinked {
			return true
		}
	}
	return false
}

func removeProjectHookContext(ws workspace.Workspace, project workspace.ProjectInfo) hooks.Context {
	return hooks.Context{
		Workspace: hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: project.WorkBranch, BaseBranch: project.BaseBranch},
		Project: hooks.ProjectContext{
			Name:       project.Name,
			Path:       project.Path,
			Source:     project.Source,
			BaseBranch: project.BaseBranch,
			WorkBranch: project.WorkBranch,
		},
	}
}
