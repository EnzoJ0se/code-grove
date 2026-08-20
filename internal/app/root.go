package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	"github.com/enzojose/code-grove/internal/hooks"
	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/run"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

type appState struct {
	configPath string
	runner     run.Runner
}

func NewRootCommand() *cobra.Command {
	state := &appState{runner: run.ExecRunner{}}
	cmd := &cobra.Command{
		Use:   "codegrove",
		Short: "Manage Git worktrees and development workspaces",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMenu(cmd.Context(), state)
		},
	}
	cmd.PersistentFlags().StringVar(&state.configPath, "config", "", "config file path")
	cmd.AddCommand(newInitCommand(state))
	cmd.AddCommand(newConfigCommand(state))
	cmd.AddCommand(newListCommand(state))
	cmd.AddCommand(newDiscoverCommand(state))
	cmd.AddCommand(newCreateCommand(state))
	cmd.AddCommand(newOpenCommand(state))
	cmd.AddCommand(newEditCommand(state))
	cmd.AddCommand(newAddCommand(state))
	cmd.AddCommand(newPullBasesCommand(state))
	cmd.AddCommand(newRemoveProjectCommand(state))
	cmd.AddCommand(newBootstrapCommand(state))
	cmd.AddCommand(newRemoveCommand(state))
	cmd.AddCommand(newInfoCommand(state))
	cmd.AddCommand(newMenuCommand(state))
	cmd.AddCommand(newHookCommand(state))
	return cmd
}

func newInitCommand(state *appState) *cobra.Command {
	var printOnly bool
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create or print the default config",
		RunE: func(cmd *cobra.Command, args []string) error {
			if printOnly {
				data, err := config.DefaultYAML()
				if err != nil {
					return err
				}
				fmt.Print(string(data))
				return nil
			}
			path := state.configPath
			if path == "" {
				var err error
				path, err = config.DefaultPath()
				if err != nil {
					return err
				}
			}
			if err := config.WriteDefault(path, force); err != nil {
				return err
			}
			fmt.Printf("Config written: %s\n", path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&printOnly, "print", false, "print default config")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing config")
	return cmd
}

func newConfigCommand(state *appState) *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Manage config"}
	cmd.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print config path",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := state.configPath
			if path == "" {
				var err error
				path, err = config.DefaultPath()
				if err != nil {
					return err
				}
			}
			fmt.Println(path)
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "show",
		Short: "Show loaded config with defaults",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			data, err := yaml.Marshal(cfg)
			if err != nil {
				return err
			}
			fmt.Print(string(data))
			return nil
		},
	})
	return cmd
}

func newListCommand(state *appState) *cobra.Command {
	var jsonOut bool
	var pathOnly bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List workspaces",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			items, err := workspace.List(cfg.WorkspacesRoot)
			if err != nil {
				return err
			}
			if jsonOut {
				return printJSON(items)
			}
			if pathOnly {
				for _, item := range items {
					fmt.Println(item.Path)
				}
				return nil
			}
			printWorkspaceList(items)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "print JSON")
	cmd.Flags().BoolVar(&pathOnly, "path", false, "print only workspace paths")
	return cmd
}

func newDiscoverCommand(state *appState) *cobra.Command {
	var jsonOut bool
	var roots []string
	var depth int
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Discover Git projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			if len(roots) > 0 {
				cfg.ProjectSearchRoots = roots
				for i, root := range cfg.ProjectSearchRoots {
					expanded, err := config.ExpandPath(root)
					if err != nil {
						return err
					}
					cfg.ProjectSearchRoots[i] = expanded
				}
			}
			if depth > 0 {
				cfg.ProjectSearchDepth = depth
			}
			items, err := discovery.Discover(cfg.ProjectSearchRoots, cfg.ProjectSearchDepth)
			if err != nil {
				return err
			}
			if jsonOut {
				return printJSON(items)
			}
			for _, item := range items {
				fmt.Printf("%s\t%s\n", item.Name, item.Path)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "print JSON")
	cmd.Flags().StringArrayVar(&roots, "root", nil, "override project search root")
	cmd.Flags().IntVar(&depth, "depth", 0, "override search depth")
	return cmd
}

func newOpenCommand(state *appState) *cobra.Command {
	var printPath bool
	var noHooks bool
	cmd := &cobra.Command{
		Use:   "open [workspace]",
		Short: "Open a workspace through hooks",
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
			if printPath || noHooks || len(cfg.Hooks["workspace.opened"]) == 0 {
				fmt.Println(ws.Path)
				return nil
			}
			_, err = hooks.Run(cmd.Context(), state.runner, cfg, "workspace.opened", hooks.Context{Workspace: hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: ws.Name}}, false)
			return err
		},
	}
	cmd.Flags().BoolVar(&printPath, "print-path", false, "print workspace path without running hooks")
	cmd.Flags().BoolVar(&noHooks, "no-hooks", false, "skip hooks and print path")
	return cmd
}

func newMenuCommand(state *appState) *cobra.Command {
	return &cobra.Command{
		Use:   "menu",
		Short: "Open interactive menu",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMenu(cmd.Context(), state)
		},
	}
}

func newHookCommand(state *appState) *cobra.Command {
	hookCmd := &cobra.Command{Use: "hook", Short: "Run hooks"}
	var projectName string
	var dryRun bool
	runCmd := &cobra.Command{
		Use:   "run <event> [workspace]",
		Short: "Run configured hooks",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(state.configPath)
			if err != nil {
				return err
			}
			event := args[0]
			hookCtx := hooks.Context{}
			if len(args) == 2 {
				ws, err := workspace.Resolve(cfg.WorkspacesRoot, args[1])
				if err != nil {
					return err
				}
				hookCtx.Workspace = hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: ws.Name}
			}
			if projectName != "" {
				hookCtx.Project.Name = projectName
			}
			rendered, err := hooks.Run(cmd.Context(), state.runner, cfg, event, hookCtx, dryRun)
			if err != nil {
				return err
			}
			if dryRun || len(rendered) == 0 {
				for _, hook := range rendered {
					fmt.Println(hooks.Format(hook))
				}
			}
			return nil
		},
	}
	runCmd.Flags().StringVar(&projectName, "project", "", "project context name")
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "print rendered hooks without executing")
	hookCmd.AddCommand(runCmd)
	return hookCmd
}

func runMenu(ctx context.Context, state *appState) error {
	cfg, err := config.Load(state.configPath)
	if err != nil {
		return err
	}
	if !cfg.Interactive.Enabled {
		return fmt.Errorf("interactive mode is disabled")
	}
	prompter, err := prompterForConfig(cfg)
	if err != nil {
		return err
	}
	option, err := prompter.Select(ctx, "CodeGrove", mainMenuOptions())
	if err != nil {
		if handleInteractiveCancel(err) {
			return nil
		}
		return err
	}
	if option.Value == "exit" {
		return nil
	}
	switch option.Value {
	case "create":
		return runCreate(ctx, state, cfg, prompter, "", createOptions{})
	case "pull-bases":
		return runPullBases(ctx, state, cfg, prompter, pullBasesOptions{})
	case "open":
		ws, err := selectWorkspace(ctx, cfg, prompter)
		if err != nil {
			if handleInteractiveCancel(err) {
				return nil
			}
			return err
		}
		if len(cfg.Hooks["workspace.opened"]) == 0 {
			fmt.Println(ws.Path)
			return nil
		}
		_, err = hooks.Run(ctx, state.runner, cfg, "workspace.opened", hooks.Context{Workspace: hooks.WorkspaceContext{Name: ws.Name, Path: ws.Path, Branch: ws.Name}}, false)
		return err
	case "list":
		items, err := workspace.List(cfg.WorkspacesRoot)
		if err != nil {
			return err
		}
		printWorkspaceList(items)
		return nil
	case "edit":
		ws, err := selectWorkspace(ctx, cfg, prompter)
		if err != nil {
			if handleInteractiveCancel(err) {
				return nil
			}
			return err
		}
		return runEdit(ctx, state, cfg, prompter, ws, editOptions{})
	case "bootstrap":
		ws, err := selectWorkspace(ctx, cfg, prompter)
		if err != nil {
			if handleInteractiveCancel(err) {
				return nil
			}
			return err
		}
		return runBootstrap(ctx, state, cfg, ws, bootstrapOptions{})
	case "remove":
		ws, err := selectWorkspace(ctx, cfg, prompter)
		if err != nil {
			if handleInteractiveCancel(err) {
				return nil
			}
			return err
		}
		return runRemove(ctx, state, cfg, prompter, ws, removeOptions{})
	default:
		return fmt.Errorf("%s is planned but not implemented yet", option.Label)
	}
}

func mainMenuOptions() []interactive.Option {
	return []interactive.Option{
		{Label: "Open workspace", Value: "open"},
		{Label: "Create workspace", Value: "create"},
		{Label: "Pull base projects", Value: "pull-bases"},
		{Label: "Edit workspace", Value: "edit"},
		{Label: "Bootstrap workspace", Value: "bootstrap"},
		{Label: "Remove workspace", Value: "remove"},
		{Label: "List workspaces", Value: "list"},
		{Label: "Exit", Value: "exit"},
	}
}

func resolveWorkspaceArg(ctx context.Context, cfg config.Config, args []string) (workspace.Workspace, error) {
	if len(args) == 1 {
		return workspace.Resolve(cfg.WorkspacesRoot, args[0])
	}
	if !cfg.Interactive.Enabled {
		return workspace.Workspace{}, fmt.Errorf("interactive mode is disabled")
	}
	prompter, err := prompterForConfig(cfg)
	if err != nil {
		return workspace.Workspace{}, err
	}
	return selectWorkspace(ctx, cfg, prompter)
}

func prompterForConfig(cfg config.Config) (interactive.Prompter, error) {
	return interactive.NewPrompter(cfg.Interactive.Selector)
}

func selectWorkspace(ctx context.Context, cfg config.Config, prompter interactive.Prompter) (workspace.Workspace, error) {
	items, err := workspace.List(cfg.WorkspacesRoot)
	if err != nil {
		return workspace.Workspace{}, err
	}
	if len(items) == 0 {
		return workspace.Workspace{}, fmt.Errorf("no workspaces found; create one with: codegrove create <name>")
	}
	options := make([]interactive.Option, 0, len(items))
	for _, item := range items {
		options = append(options, interactive.Option{Label: workspaceOptionLabel(item), Value: item.Path})
	}
	option, err := prompter.Select(ctx, "Select workspace", options)
	if err != nil {
		return workspace.Workspace{}, err
	}
	return workspace.Resolve(cfg.WorkspacesRoot, option.Value)
}

func printJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
