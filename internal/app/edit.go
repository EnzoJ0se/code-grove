package app

import (
	"context"
	"fmt"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

type editOptions struct {
	yes         bool
	noBootstrap bool
}

func newEditCommand(state *appState) *cobra.Command {
	options := editOptions{}
	cmd := &cobra.Command{
		Use:   "edit [workspace]",
		Short: "Edit a workspace",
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
			return runEdit(cmd.Context(), state, cfg, prompter, ws, options)
		},
	}
	cmd.Flags().BoolVar(&options.yes, "yes", false, "skip confirmation for supported edit actions")
	cmd.Flags().BoolVar(&options.noBootstrap, "no-bootstrap", false, "disable bootstrap for supported edit actions")
	return cmd
}

func runEdit(ctx context.Context, state *appState, cfg config.Config, prompter interactive.Prompter, ws workspace.Workspace, options editOptions) error {
	selected, err := prompter.Select(ctx, "Edit "+ws.Name, []interactive.Option{
		{Label: "Add projects", Value: "add"},
		{Label: "Remove projects", Value: "remove-project"},
		{Label: "Bootstrap projects", Value: "bootstrap"},
		{Label: "Show info", Value: "info"},
		{Label: "Back", Value: "back"},
	})
	if err != nil || selected.Value == "back" {
		if handleInteractiveCancel(err) {
			return nil
		}
		return nil
	}
	switch selected.Value {
	case "add":
		return runAdd(ctx, state, cfg, prompter, ws, addOptions{yes: options.yes, noBootstrap: options.noBootstrap})
	case "remove-project":
		return runRemoveProject(ctx, state, cfg, prompter, ws, removeProjectOptions{yes: options.yes})
	case "bootstrap":
		return runBootstrap(ctx, state, cfg, ws, bootstrapOptions{})
	case "info":
		return runInfo(ctx, state, ws, infoOptions{})
	default:
		return fmt.Errorf("unsupported edit action: %s", selected.Value)
	}
}
