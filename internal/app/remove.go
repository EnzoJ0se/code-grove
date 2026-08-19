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
		confirmed, err := prompter.Confirm("Confirm workspace removal?", false)
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println("Cancelled.")
			return nil
		}
	}
	deleteLeftovers := false
	if len(plan.Leftovers) > 0 {
		if cfg.Safety.ConfirmLeftoverDeletion {
			confirmed, err := prompter.Confirm("Delete remaining non-worktree content?", false)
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
	fmt.Printf("\nRemove workspace plan:\n")
	fmt.Printf("Workspace: %s\n", plan.Workspace.Path)
	fmt.Printf("%-24s %-8s %-24s %s\n", "PROJECT", "DIRTY", "ACTION", "PATH")
	fmt.Printf("%-24s %-8s %-24s %s\n", "-------", "-----", "------", "----")
	for _, item := range plan.Projects {
		fmt.Printf("%-24s %-8t %-24s %s\n", item.Project.Name, item.Project.Dirty, item.Action, item.Project.Path)
	}
	if len(plan.Leftovers) > 0 {
		fmt.Println("\nRemaining non-worktree content:")
		for _, path := range plan.Leftovers {
			fmt.Printf("- %s\n", path)
		}
	}
}

func printRemoveResult(result workspace.RemoveWorkspaceResult) {
	fmt.Printf("\nWorkspace removal complete.\n")
	fmt.Printf("Workspace: %s\n", result.Plan.Workspace.Path)
	fmt.Printf("Removed worktrees: %d\n", result.RemovedWorktrees)
	fmt.Printf("Skipped: %d\n", result.Skipped)
	fmt.Printf("Failed:  %d\n", result.Failed)
	if result.RemovedWorkspace {
		fmt.Println("Workspace removed: true")
		return
	}
	fmt.Println("Workspace removed: false")
	if len(result.Remaining) > 0 {
		fmt.Println("Remaining content:")
		for _, path := range result.Remaining {
			fmt.Printf("- %s\n", path)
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
