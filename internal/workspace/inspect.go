package workspace

import (
	"context"
	"os"
	"path/filepath"
	"sort"

	gitclient "github.com/enzojose/code-grove/internal/git"
	"github.com/enzojose/code-grove/internal/metadata"
)

type ProjectInfo struct {
	Name             string `json:"name"`
	Path             string `json:"path"`
	Source           string `json:"source,omitempty"`
	BaseBranch       string `json:"baseBranch,omitempty"`
	WorkBranch       string `json:"workBranch,omitempty"`
	IsGit            bool   `json:"isGit"`
	IsLinkedWorktree bool   `json:"isLinkedWorktree"`
	Dirty            bool   `json:"dirty"`
	Error            string `json:"error,omitempty"`
}

type WorkspaceInfo struct {
	Workspace      Workspace          `json:"workspace"`
	Metadata       metadata.Workspace `json:"metadata"`
	MetadataExists bool               `json:"metadataExists"`
	Projects       []ProjectInfo      `json:"projects"`
	Leftovers      []string           `json:"leftovers"`
}

func Inspect(ctx context.Context, git gitclient.Client, ws Workspace) (WorkspaceInfo, error) {
	meta, metaExists, err := metadata.Read(ws.Path)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	projects, leftovers, err := InspectProjectChildren(ctx, git, ws.Path, meta)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	return WorkspaceInfo{Workspace: ws, Metadata: meta, MetadataExists: metaExists, Projects: projects, Leftovers: leftovers}, nil
}

func InspectProjectChildren(ctx context.Context, git gitclient.Client, workspacePath string, meta metadata.Workspace) ([]ProjectInfo, []string, error) {
	entries, err := os.ReadDir(workspacePath)
	if err != nil {
		return nil, nil, err
	}
	byName := map[string]metadata.Project{}
	for _, project := range meta.Projects {
		byName[project.Name] = project
	}
	projects := []ProjectInfo{}
	leftovers := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if name == ".workspace" {
			continue
		}
		path := filepath.Join(workspacePath, name)
		if !entry.IsDir() {
			leftovers = append(leftovers, path)
			continue
		}
		info := ProjectInfo{Name: name, Path: path}
		if metaProject, ok := byName[name]; ok {
			info.Source = metaProject.Source
			info.BaseBranch = metaProject.BaseBranch
			info.WorkBranch = metaProject.WorkBranch
		}
		if !git.IsWorkTree(ctx, path) {
			leftovers = append(leftovers, path)
			continue
		}
		info.IsGit = true
		source, err := git.BaseProjectDir(ctx, path)
		if err != nil {
			info.Error = err.Error()
		} else {
			info.Source = source
			info.IsLinkedWorktree = !samePath(source, path)
		}
		dirty, err := git.IsDirty(ctx, path)
		if err != nil {
			info.Error = err.Error()
		} else {
			info.Dirty = dirty
		}
		projects = append(projects, info)
		if !info.IsLinkedWorktree {
			leftovers = append(leftovers, path)
		}
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Name < projects[j].Name })
	sort.Strings(leftovers)
	return projects, leftovers, nil
}

func ValidateWorkspaceTarget(workspacesRoot string, ws Workspace, onlyDirectChildren bool) error {
	root, err := filepath.Abs(workspacesRoot)
	if err != nil {
		return err
	}
	path, err := filepath.Abs(ws.Path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return &PathError{Path: path, Message: "refusing to remove symlink workspace"}
	}
	if onlyDirectChildren {
		if !isDirectChild(root, path) {
			return &PathError{Path: path, Message: "workspace must be a direct child of workspaces root"}
		}
		return nil
	}
	if !isWithinOrEqual(root, path) || root == path {
		return &PathError{Path: path, Message: "workspace must be inside workspaces root"}
	}
	return nil
}

type PathError struct {
	Path    string
	Message string
}

func (e *PathError) Error() string {
	return e.Message + ": " + e.Path
}

func isWithinOrEqual(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	if child == parent {
		return true
	}
	return len(child) > len(parent) && child[:len(parent)] == parent && child[len(parent)] == filepath.Separator
}

func isDirectChild(parent, child string) bool {
	if !isWithinOrEqual(parent, child) || filepath.Clean(parent) == filepath.Clean(child) {
		return false
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil || rel == "." || rel == ".." {
		return false
	}
	return filepath.Dir(rel) == "."
}

func samePath(a, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	if aErr == nil && bErr == nil {
		return os.SameFile(aInfo, bInfo)
	}
	aAbs, aErr := filepath.Abs(a)
	if aErr != nil {
		aAbs = a
	}
	bAbs, bErr := filepath.Abs(b)
	if bErr != nil {
		bAbs = b
	}
	return filepath.Clean(aAbs) == filepath.Clean(bAbs)
}
