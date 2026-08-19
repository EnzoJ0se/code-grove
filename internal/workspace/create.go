package workspace

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/enzojose/code-grove/internal/config"
	"github.com/enzojose/code-grove/internal/discovery"
	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
	"github.com/enzojose/code-grove/internal/safety"
)

type CreateAction string

const (
	CreateBranchAction      CreateAction = "create-branch"
	ReuseBranchAction       CreateAction = "reuse-branch"
	SkipNoBaseAction        CreateAction = "skip-no-base"
	SkipBranchExistsAction  CreateAction = "skip-branch-exists"
	SkipBranchMissingAction CreateAction = "skip-branch-missing"
	SkipDestExistsAction    CreateAction = "skip-dest-exists"
)

type CreatePlanItem struct {
	Project     discovery.Project `json:"project"`
	BaseBranch  string            `json:"baseBranch"`
	WorkBranch  string            `json:"workBranch"`
	Action      CreateAction      `json:"action"`
	Destination string            `json:"destination"`
}

type CreatePlan struct {
	WorkspaceName string           `json:"workspaceName"`
	WorkspacePath string           `json:"workspacePath"`
	WorkBranch    string           `json:"workBranch"`
	Items         []CreatePlanItem `json:"items"`
}

type CreateResult struct {
	Plan            CreatePlan         `json:"plan"`
	Created         int                `json:"created"`
	Skipped         int                `json:"skipped"`
	Failed          int                `json:"failed"`
	CreatedProjects []metadata.Project `json:"createdProjects"`
	Errors          []string           `json:"errors,omitempty"`
}

func BuildCreatePlan(ctx context.Context, cfg config.Config, git gitclient.Client, workspaceName string, projects []discovery.Project, baseOverride string) (CreatePlan, error) {
	workspaceName = SanitizeName(workspaceName)
	if err := safety.ValidateWorkspaceName(workspaceName); err != nil {
		return CreatePlan{}, err
	}
	workBranch := renderBranchName(cfg.Git.BranchNameTemplate, workspaceName)
	plan := CreatePlan{
		WorkspaceName: workspaceName,
		WorkspacePath: filepath.Join(cfg.WorkspacesRoot, workspaceName),
		WorkBranch:    workBranch,
		Items:         make([]CreatePlanItem, 0, len(projects)),
	}
	for _, project := range projects {
		baseBranch := baseOverride
		if baseBranch == "" {
			baseBranch = git.DetectBaseBranch(ctx, project.Path, cfg.Git.RemoteName, cfg.Git.BaseBranchPriority)
		}
		destination := filepath.Join(plan.WorkspacePath, project.Name)
		item := CreatePlanItem{
			Project:     project,
			BaseBranch:  baseBranch,
			WorkBranch:  workBranch,
			Destination: destination,
		}
		if baseBranch == "" || !git.BaseBranchExists(ctx, project.Path, cfg.Git.RemoteName, baseBranch) {
			item.Action = SkipNoBaseAction
		} else if _, err := os.Stat(destination); err == nil {
			item.Action = SkipDestExistsAction
		} else if git.BranchExists(ctx, project.Path, workBranch) && cfg.Git.ReuseExistingBranch {
			item.Action = ReuseBranchAction
		} else if git.BranchExists(ctx, project.Path, workBranch) {
			item.Action = SkipBranchExistsAction
		} else if cfg.Git.CreateBranchIfMissing {
			item.Action = CreateBranchAction
		} else {
			item.Action = SkipBranchMissingAction
		}
		plan.Items = append(plan.Items, item)
	}
	return plan, nil
}

func ExecuteCreatePlan(ctx context.Context, cfg config.Config, git gitclient.Client, plan CreatePlan) CreateResult {
	result := CreateResult{Plan: plan}
	_ = os.MkdirAll(plan.WorkspacePath, 0o755)
	projects := make([]metadata.Project, 0, len(plan.Items))
	for _, item := range plan.Items {
		switch item.Action {
		case SkipNoBaseAction, SkipDestExistsAction, SkipBranchExistsAction, SkipBranchMissingAction:
			result.Skipped++
			continue
		case ReuseBranchAction:
			if err := git.AddWorktree(ctx, item.Project.Path, item.Destination, item.WorkBranch); err != nil {
				result.Failed++
				continue
			}
		case CreateBranchAction:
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
		projects = append(projects, project)
		result.CreatedProjects = append(result.CreatedProjects, project)
	}
	baseBranch := commonBaseBranch(plan.Items)
	_, exists, err := metadata.Read(plan.WorkspacePath)
	if err != nil {
		result.Failed++
		result.Errors = append(result.Errors, err.Error())
	} else if !exists {
		meta := metadata.Workspace{
			Version:        1,
			WorkspaceName:  plan.WorkspaceName,
			WorkBranch:     plan.WorkBranch,
			BaseBranch:     baseBranch,
			BootstrapOnAdd: cfg.Bootstrap.OnAdd,
			CreatedAt:      time.Now().Format("2006-01-02T15:04:05-0700"),
			Projects:       projects,
		}
		if err := metadata.Write(plan.WorkspacePath, meta); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, err.Error())
		}
	}
	if _, err := WriteWorkspaceAgentsFile(cfg, plan.WorkspacePath); err != nil {
		result.Failed++
		result.Errors = append(result.Errors, err.Error())
	}
	return result
}

func renderBranchName(template string, workspaceName string) string {
	if template == "" {
		return workspaceName
	}
	return strings.ReplaceAll(template, "{{ workspace.name }}", workspaceName)
}

func commonBaseBranch(items []CreatePlanItem) *string {
	var common string
	for _, item := range items {
		if item.Action == SkipNoBaseAction || item.Action == SkipDestExistsAction || item.Action == SkipBranchExistsAction || item.Action == SkipBranchMissingAction || item.BaseBranch == "" {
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
