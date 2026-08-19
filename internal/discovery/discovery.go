package discovery

import (
	"os"
	"path/filepath"
	"sort"
)

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func Discover(roots []string, maxDepth int) ([]Project, error) {
	seen := map[string]Project{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		if err := walkRoot(root, maxDepth, seen); err != nil {
			return nil, err
		}
	}

	projects := make([]Project, 0, len(seen))
	for _, project := range seen {
		projects = append(projects, project)
	}
	sort.Slice(projects, func(i, j int) bool {
		if projects[i].Name == projects[j].Name {
			return projects[i].Path < projects[j].Path
		}
		return projects[i].Name < projects[j].Name
	})
	return projects, nil
}

func walkRoot(root string, maxDepth int, seen map[string]Project) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		depth := len(filepath.SplitList(rel))
		if rel != "." {
			depth = 1
			for _, r := range rel {
				if r == filepath.Separator {
					depth++
				}
			}
		}
		if maxDepth > 0 && depth > maxDepth {
			return filepath.SkipDir
		}
		if d.Name() == ".git" {
			repo := filepath.Dir(path)
			seen[repo] = Project{Name: filepath.Base(repo), Path: repo}
			return filepath.SkipDir
		}
		return nil
	})
}
