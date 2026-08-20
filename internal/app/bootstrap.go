package app

import (
	"context"
	"fmt"

	boot "github.com/enzojose/code-grove/internal/bootstrap"
	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/hooks"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

type bootstrapOptions struct {
	only    []string
	dryRun  bool
	jsonOut bool
	quiet   bool
}

func newBootstrapCommand(state *appState) *cobra.Command {
	options := bootstrapOptions{}
	cmd := &cobra.Command{
		Use:   "bootstrap [workspace]",
		Short: "Bootstrap workspace projects",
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
			return runBootstrap(cmd.Context(), state, cfg, ws, options)
		},
	}
	cmd.Flags().StringArrayVar(&options.only, "only", nil, "bootstrap only the named project")
	cmd.Flags().BoolVar(&options.dryRun, "dry-run", false, "show planned actions without executing")
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

func runBootstrap(ctx context.Context, state *appState, cfg config.Config, ws workspace.Workspace, options bootstrapOptions) error {
	git := gitclient.Client{Runner: state.runner}
	result, err := boot.Run(ctx, cfg, state.runner, git, ws.Path, boot.Options{Only: options.only, DryRun: options.dryRun})
	if err != nil {
		return err
	}
	if options.jsonOut {
		if err := printJSON(result); err != nil {
			return err
		}
	} else if !options.quiet {
		printBootstrapResult(result)
	}
	if result.Failures > 0 {
		return fmt.Errorf("workspace bootstrap finished with %d failure(s)", result.Failures)
	}
	if options.dryRun {
		return nil
	}
	for _, project := range result.Projects {
		hookCtx := hooks.Context{
			Workspace: hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: ws.Name},
			Project: hooks.ProjectContext{
				Name:   project.Project.Name,
				Path:   project.Project.Path,
				Source: project.Project.Source,
			},
		}
		if _, err := hooks.Run(ctx, state.runner, cfg, "project.bootstrap", hookCtx, false); err != nil {
			return err
		}
	}
	return nil
}

func printBootstrapResult(result boot.Result) {
	printTitle("Bootstrap Complete")
	printKeyValue("Workspace", result.WorkspacePath)
	for _, project := range result.Projects {
		printSection("Project: " + project.Project.Name)
		for _, copyAction := range project.Copies {
			fmt.Printf("[%s] copy: %s -> %s\n", statusLabel(copyAction.Status), copyAction.From, copyAction.To)
		}
		for _, command := range project.Commands {
			fmt.Printf("[%s] command: %s\n", statusLabel(command.Status), boot.FormatCommand(command))
		}
	}
	printSection("Summary")
	if result.DryRun {
		printKeyValue("Copy actions planned", result.CopiedItems)
		printKeyValue("Commands planned", result.CommandsRun)
	} else {
		printKeyValue("Copied items", result.CopiedItems)
		printKeyValue("Commands run", result.CommandsRun)
	}
	printKeyValue("Failures", result.Failures)
}

func statusLabel(status string) string {
	switch status {
	case "copied", "ran", "ok", "success":
		return "OK"
	case "skipped", "planned", "dry-run", "exists", "missing-source":
		return "SKIP"
	case "failed", "error":
		return "FAIL"
	default:
		return status
	}
}
