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

type removeOptions struct {
	yes     bool
	jsonOut bool
}

func newRemoveCommand(state *appState) *cobra.Command {
	options := removeOptions{}
	cmd := &cobra.Command{
		Use:     "remove [workspace]",
		Aliases: []string{"rm"},
		Short:   "Remove a workspace",
		Args:    cobra.MaximumNArgs(1),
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
			return runRemove(cmd.Context(), state, cfg, prompter, ws, options)
		},
	}
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation after safety checks pass")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

func runRemove(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, options removeOptions) error {
	git := gitclient.Client{Runner: state.runner}
	plan, err := workspace.BuildRemoveWorkspacePlan(ctx, cfg, git, ws)
	if err != nil {
		return err
	}
	if !options.jsonOut {
		printRemovePlan(plan)
	}
	if hasBlockedRemoveWorkspaceItems(plan) {
		return fmt.Errorf("workspace removal blocked by safety checks")
	}
	if cfg.Safety.RequireConfirmation && !options.yes {
		confirmed, err := prompter.Confirm(fmt.Sprintf("Remove workspace %q at %s?", ws.Name, ws.Path), false)
		if err != nil {
			return err
		}
		if !confirmed {
			printCancelled()
			return nil
		}
	}
	deleteLeftovers := false
	if len(plan.Leftovers) > 0 {
		if cfg.Safety.ConfirmLeftoverDeletion {
			confirmed, err := prompter.Confirm(fmt.Sprintf("Delete remaining non-worktree content in %q?", ws.Name), false)
			if err != nil {
				return err
			}
			deleteLeftovers = confirmed
		} else {
			deleteLeftovers = true
		}
	}
	hookCtx := hooks.Context{Workspace: hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: ws.Name}}
	if _, err := hooks.Run(ctx, state.runner, cfg, "workspace.removing", hookCtx, false); err != nil {
		return err
	}
	result := workspace.ExecuteRemoveWorkspacePlan(ctx, git, plan, deleteLeftovers)
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else {
		printRemoveResult(result)
	}
	if result.Failed > 0 {
		return fmt.Errorf("workspace removal finished with %d failure(s)", result.Failed)
	}
	if result.RemovedWorkspace {
		_, err = hooks.Run(ctx, state.runner, cfg, "workspace.removed", hookCtx, false)
		return err
	}
	return nil
}

func printRemovePlan(plan workspace.RemoveWorkspacePlan) {
	printTitle("Remove Workspace Plan")
	printSection("Workspace")
	printKeyValue("Name", plan.Workspace.Name)
	printKeyValue("Path", plan.Workspace.Path)
	printSection("Projects")
	rows := make([][]string, 0, len(plan.Projects))
	for _, item := range plan.Projects {
		rows = append(rows, []string{item.Project.Name, yesNo(item.Project.Dirty), string(item.Action), item.Project.Path})
	}
	if len(rows) == 0 {
		printKeyValue("Status", "no linked worktree projects found")
	} else {
		printTable([]tableColumn{{Header: "PROJECT", Width: 24}, {Header: "DIRTY", Width: 8}, {Header: "ACTION", Width: 24}, {Header: "PATH"}}, rows)
	}
	if len(plan.Leftovers) > 0 {
		printSection("Remaining Non-worktree Content")
		for _, path := range plan.Leftovers {
			printKeyValue("Path", path)
		}
	}
}

func printRemoveResult(result workspace.RemoveWorkspaceResult) {
	printTitle("Workspace Removal Complete")
	printKeyValue("Workspace", result.Plan.Workspace.Path)
	printKeyValue("Removed worktrees", result.RemovedWorktrees)
	printKeyValue("Skipped", result.Skipped)
	printKeyValue("Failed", result.Failed)
	printKeyValue("Workspace removed", yesNo(result.RemovedWorkspace))
	if result.RemovedWorkspace {
		return
	}
	if len(result.Remaining) > 0 {
		printSection("Remaining Content")
		for _, path := range result.Remaining {
			printKeyValue("Path", path)
		}
	}
}

func hasBlockedRemoveWorkspaceItems(plan workspace.RemoveWorkspacePlan) bool {
	for _, item := range plan.Projects {
		if item.Action == workspace.RemoveWorkspaceActionBlockedDirty || item.Action == workspace.RemoveWorkspaceActionError {
			return true
		}
	}
	return false
}
