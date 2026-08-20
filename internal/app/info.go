package app

import (
	"context"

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
				if handleInteractiveCancel(err) {
					return nil
				}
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
	printTitle("Workspace")
	printKeyValue("Name", info.Workspace.Name)
	printKeyValue("Path", info.Workspace.Path)
	printKeyValue("Metadata", yesNo(info.MetadataExists))
	if info.MetadataExists {
		printKeyValue("Work branch", info.Metadata.WorkBranch)
		if info.Metadata.BaseBranch != nil {
			printKeyValue("Base branch", *info.Metadata.BaseBranch)
		}
		printKeyValue("Bootstrap on add", yesNo(info.Metadata.BootstrapOnAdd))
	}
	printSection("Projects")
	if len(info.Projects) == 0 {
		printKeyValue("Status", "no projects found")
	} else {
		rows := make([][]string, 0, len(info.Projects))
		for _, project := range info.Projects {
			rows = append(rows, []string{project.Name, yesNo(project.IsLinkedWorktree), yesNo(project.Dirty), project.WorkBranch, project.Path})
		}
		printTable([]tableColumn{{Header: "NAME", Width: 24}, {Header: "LINKED", Width: 8}, {Header: "DIRTY", Width: 8}, {Header: "WORK_BRANCH", Width: 22}, {Header: "PATH"}}, rows)
	}
	if len(info.Leftovers) == 0 {
		return
	}
	printSection("Non-worktree Content")
	for _, path := range info.Leftovers {
		printKeyValue("Path", path)
	}
}
