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
	} else {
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
	fmt.Printf("\nBootstrap complete.\n")
	fmt.Printf("Workspace: %s\n", result.WorkspacePath)
	for _, project := range result.Projects {
		fmt.Printf("\nProject: %s\n", project.Project.Name)
		for _, copyAction := range project.Copies {
			fmt.Printf("copy-%s: %s -> %s\n", copyAction.Status, copyAction.From, copyAction.To)
		}
		for _, command := range project.Commands {
			fmt.Printf("command-%s: %s\n", command.Status, boot.FormatCommand(command))
		}
	}
	if result.DryRun {
		fmt.Printf("\nCopy actions planned: %d\n", result.CopiedItems)
		fmt.Printf("Commands planned: %d\n", result.CommandsRun)
	} else {
		fmt.Printf("\nCopied items: %d\n", result.CopiedItems)
		fmt.Printf("Commands run: %d\n", result.CommandsRun)
	}
	fmt.Printf("Failures: %d\n", result.Failures)
}
