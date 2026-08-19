package app

import (
	"context"
	"fmt"

	"github.com/enzojose/code-grove/internal/config"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/workspace"
	"github.com/spf13/cobra"
)

type infoOptions struct {
	jsonOut bool
}

func newInfoCommand(state *appState) *cobra.Command {
	options := infoOptions{}
	cmd := &cobra.Command{
		Use:   "info [workspace]",
		Short: "Show workspace info",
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
			return runInfo(cmd.Context(), state, ws, options)
		},
	}
	cmd.Flags().BoolVar(&options.jsonOut, "json", false, "print result as JSON")
	return cmd
}

func runInfo(ctx context.Context, state *appState, ws workspace.Workspace, options infoOptions) error {
	info, err := workspace.Inspect(ctx, gitclient.Client{Runner: state.runner}, ws)
	if err != nil {
		return err
	}
	if options.jsonOut {
		return printJSON(info)
	}
	printInfo(info)
	return nil
}

func printInfo(info workspace.WorkspaceInfo) {
	fmt.Printf("Workspace: %s\n", info.Workspace.Name)
	fmt.Printf("Path: %s\n", info.Workspace.Path)
	fmt.Printf("Metadata: %t\n", info.MetadataExists)
	if info.MetadataExists {
		fmt.Printf("Work branch: %s\n", info.Metadata.WorkBranch)
		if info.Metadata.BaseBranch != nil {
			fmt.Printf("Base branch: %s\n", *info.Metadata.BaseBranch)
		}
		fmt.Printf("Bootstrap on add: %t\n", info.Metadata.BootstrapOnAdd)
	}
	fmt.Println("\nProjects:")
	fmt.Printf("%-24s %-8s %-8s %-22s %s\n", "NAME", "LINKED", "DIRTY", "WORK_BRANCH", "PATH")
	fmt.Printf("%-24s %-8s %-8s %-22s %s\n", "----", "------", "-----", "-----------", "----")
	for _, project := range info.Projects {
		fmt.Printf("%-24s %-8t %-8t %-22s %s\n", project.Name, project.IsLinkedWorktree, project.Dirty, project.WorkBranch, project.Path)
	}
	if len(info.Leftovers) > 0 {
		fmt.Println("\nNon-worktree content:")
		for _, path := range info.Leftovers {
			fmt.Printf("- %s\n", path)
		}
	}
}
