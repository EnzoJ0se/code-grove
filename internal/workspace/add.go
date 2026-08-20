package workspace

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

type AddAction string

const (
	AddCreateBranchAction      AddAction = "create-branch"
	AddReuseBranchAction       AddAction = "reuse-branch"
	AddSkipNoBaseAction        AddAction = "skip-no-base"
	AddSkipBranchExistsAction  AddAction = "skip-branch-exists"
	AddSkipBranchMissingAction AddAction = "skip-branch-missing"
	AddSkipDestExistsAction    AddAction = "skip-dest-exists"
)

type AddPlanItem struct {
	Project     discovery.Project `json:"project"`
	BaseBranch  string            `json:"baseBranch"`
	WorkBranch  string            `json:"workBranch"`
	Action      AddAction         `json:"action"`
	Destination string            `json:"destination"`
}

type AddPlan struct {
	WorkspaceName string        `json:"workspaceName"`
	WorkspacePath string        `json:"workspacePath"`
	WorkBranch    string        `json:"workBranch"`
	Items         []AddPlanItem `json:"items"`
}

type AddBaseBranchMode string

const (
	AddBaseBranchWorkspace  AddBaseBranchMode = "workspace"
	AddBaseBranchAutoDetect AddBaseBranchMode = "auto-detect"
	AddBaseBranchCustom     AddBaseBranchMode = "custom"
)

type AddPlanOptions struct {
	BaseBranch string
	Mode       AddBaseBranchMode
}

type AddResult struct {
	Plan          AddPlan            `json:"plan"`
	Created       int                `json:"created"`
	Skipped       int                `json:"skipped"`
	Failed        int                `json:"failed"`
	AddedProjects []metadata.Project `json:"addedProjects"`
}

func BuildAddPlan(ctx context.Context, cfg config.Config, git gitclient.Client, ws Workspace, projects []discovery.Project, baseOverride string) (AddPlan, error) {
	mode := AddBaseBranchWorkspace
	if baseOverride != "" {
		mode = AddBaseBranchCustom
	}
	return BuildAddPlanWithOptions(ctx, cfg, git, ws, projects, AddPlanOptions{BaseBranch: baseOverride, Mode: mode})
}

func BuildAddPlanWithOptions(ctx context.Context, cfg config.Config, git gitclient.Client, ws Workspace, projects []discovery.Project, options AddPlanOptions) (AddPlan, error) {
	meta, exists, err := metadata.Read(ws.Path)
	if err != nil {
		return AddPlan{}, err
	}
	workBranch := ws.Name
	if exists && meta.WorkBranch != "" {
		workBranch = meta.WorkBranch
	}
	preferredBase := ""
	if exists && meta.BaseBranch != nil {
		preferredBase = *meta.BaseBranch
	}

	plan := AddPlan{
		WorkspaceName: ws.Name,
		WorkspacePath: ws.Path,
		WorkBranch:    workBranch,
		Items:         make([]AddPlanItem, 0, len(projects)),
	}
	for _, project := range projects {
		baseBranch := options.BaseBranch
		if baseBranch == "" && options.Mode == AddBaseBranchWorkspace {
			baseBranch = preferredBase
		}
		if (baseBranch == "" || !git.BaseBranchExists(ctx, project.Path, cfg.Git.RemoteName, baseBranch)) && options.Mode != AddBaseBranchCustom {
			baseBranch = git.DetectBaseBranch(ctx, project.Path, cfg.Git.RemoteName, cfg.Git.BaseBranchPriority)
		}

		destination := filepath.Join(ws.Path, project.Name)
		item := AddPlanItem{
			Project:     project,
			BaseBranch:  baseBranch,
			WorkBranch:  workBranch,
			Destination: destination,
		}
		if baseBranch == "" || !git.BaseBranchExists(ctx, project.Path, cfg.Git.RemoteName, baseBranch) {
			item.Action = AddSkipNoBaseAction
		} else if _, err := os.Stat(destination); err == nil {
			item.Action = AddSkipDestExistsAction
		} else if git.BranchExists(ctx, project.Path, workBranch) && cfg.Git.ReuseExistingBranch {
			item.Action = AddReuseBranchAction
		} else if git.BranchExists(ctx, project.Path, workBranch) {
			item.Action = AddSkipBranchExistsAction
		} else if cfg.Git.CreateBranchIfMissing {
			item.Action = AddCreateBranchAction
		} else {
			item.Action = AddSkipBranchMissingAction
		}
		plan.Items = append(plan.Items, item)
	}
	return plan, nil
}

func ExecuteAddPlan(ctx context.Context, cfg config.Config, git gitclient.Client, plan AddPlan) AddResult {
	result := AddResult{Plan: plan}
	for _, item := range plan.Items {
		switch item.Action {
		case AddSkipNoBaseAction, AddSkipDestExistsAction, AddSkipBranchExistsAction, AddSkipBranchMissingAction:
			result.Skipped++
			continue
		case AddReuseBranchAction:
			if err := git.AddWorktree(ctx, item.Project.Path, item.Destination, item.WorkBranch); err != nil {
				result.Failed++
				continue
			}
		case AddCreateBranchAction:
			baseRef := git.BaseRef(ctx, item.Project.Path, cfg.Git.RemoteName, item.BaseBranch)
			if err := git.AddWorktreeNewBranch(ctx, item.Project.Path, item.Destination, item.WorkBranch, baseRef); err != nil {
				result.Failed++
				continue
			}
		}
		result.Created++
		project := metadata.Project{
			Name:       item.Project.Name,
			Source:     item.Project.Path,
			Path:       item.Destination,
			BaseBranch: item.BaseBranch,
			WorkBranch: item.WorkBranch,
		}
		result.AddedProjects = append(result.AddedProjects, project)
	}
	if err := updateAddMetadata(cfg, plan, result.AddedProjects); err != nil {
		result.Failed++
	}
	return result
}

func updateAddMetadata(cfg config.Config, plan AddPlan, added []metadata.Project) error {
	meta, exists, err := metadata.Read(plan.WorkspacePath)
	if err != nil {
		return err
	}
	if !exists {
		baseBranch := commonAddBaseBranch(plan.Items)
		meta = metadata.Workspace{
			Version:        1,
			WorkspaceName:  plan.WorkspaceName,
			WorkBranch:     plan.WorkBranch,
			BaseBranch:     baseBranch,
			BootstrapOnAdd: cfg.Bootstrap.OnAdd,
			CreatedAt:      time.Now().Format("2006-01-02T15:04:05-0700"),
		}
	}
	known := map[string]bool{}
	for _, project := range meta.Projects {
		known[project.Name] = true
	}
	for _, project := range added {
		if known[project.Name] {
			continue
		}
		meta.Projects = append(meta.Projects, project)
	}
	return metadata.Write(plan.WorkspacePath, meta)
}

func commonAddBaseBranch(items []AddPlanItem) *string {
	var common string
	for _, item := range items {
		if item.Action == AddSkipNoBaseAction || item.Action == AddSkipDestExistsAction || item.Action == AddSkipBranchExistsAction || item.Action == AddSkipBranchMissingAction || item.BaseBranch == "" {
			continue
		}
		if common == "" {
			common = item.BaseBranch
			continue
		}
		if common != item.BaseBranch {
			return nil
		}
	}
	if common == "" {
		return nil
	}
	return &common
}

func ExistingProjectNames(workspacePath string) (map[string]bool, error) {
	entries, err := os.ReadDir(workspacePath)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			names[entry.Name()] = true
		}
	}
	return names, nil
}

func EffectiveBootstrapOnAdd(cfg config.Config, workspacePath string) (bool, error) {
	meta, exists, err := metadata.Read(workspacePath)
	if err != nil {
		return false, err
	}
	if exists {
		return meta.BootstrapOnAdd, nil
	}
	return cfg.Bootstrap.OnAdd, nil
}
