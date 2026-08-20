package git

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/enzojose/code-grove/internal/run"
)

type Client struct {
	Runner run.Runner
}

func (c Client) IsWorkTree(ctx context.Context, dir string) bool {
	ok, err := c.CheckWorkTree(ctx, dir)
	return err == nil && ok
}

func (c Client) CheckWorkTree(ctx context.Context, dir string) (bool, error) {
	out, err := c.runner().Output(ctx, dir, "git", "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

func (c Client) IsDirty(ctx context.Context, dir string) (bool, error) {
	out, err := c.runner().Output(ctx, dir, "git", "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) != "", nil
}

func (c Client) BranchExists(ctx context.Context, repo string, branch string) bool {
	return c.runner().Run(ctx, repo, "git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch) == nil
}

func (c Client) RemoteBranchExists(ctx context.Context, repo string, remote string, branch string) bool {
	return c.runner().Run(ctx, repo, "git", "ls-remote", "--exit-code", "--heads", remote, branch) == nil
}

func (c Client) BaseBranchExists(ctx context.Context, repo string, remote string, branch string) bool {
	return c.BranchExists(ctx, repo, branch) || c.RemoteBranchExists(ctx, repo, remote, branch)
}

func (c Client) DetectBaseBranch(ctx context.Context, repo string, remote string, priority []string) string {
	for _, branch := range priority {
		if c.BaseBranchExists(ctx, repo, remote, branch) {
			return branch
		}
	}
	return ""
}

func (c Client) BaseRef(ctx context.Context, repo string, remote string, branch string) string {
	if c.BranchExists(ctx, repo, branch) {
		return branch
	}
	if c.RemoteBranchExists(ctx, repo, remote, branch) {
		return remote + "/" + branch
	}
	return branch
}

func (c Client) AddWorktree(ctx context.Context, repo string, destination string, branch string) error {
	return c.runner().Run(ctx, repo, "git", "worktree", "add", destination, branch)
}

func (c Client) AddWorktreeNewBranch(ctx context.Context, repo string, destination string, branch string, baseRef string) error {
	return c.runner().Run(ctx, repo, "git", "worktree", "add", "-b", branch, destination, baseRef)
}

func (c Client) RemoveWorktree(ctx context.Context, repo string, path string) error {
	return c.runner().Run(ctx, repo, "git", "worktree", "remove", path)
}

func (c Client) PullFFOnlyPrune(ctx context.Context, repo string) error {
	out, err := c.runner().Output(ctx, repo, "git", "pull", "--ff-only", "--prune")
	if err == nil {
		return nil
	}
	message := strings.TrimSpace(string(out))
	if message == "" {
		return err
	}
	return fmt.Errorf("%s: %w", message, err)
}

func (c Client) CommonDir(ctx context.Context, dir string) (string, error) {
	out, err := c.runner().Output(ctx, dir, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c Client) BaseProjectDir(ctx context.Context, dir string) (string, error) {
	commonDir, err := c.CommonDir(ctx, dir)
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Clean(commonDir)), nil
}

func (c Client) runner() run.Runner {
	if c.Runner == nil {
		return run.ExecRunner{}
	}
	return c.Runner
}
