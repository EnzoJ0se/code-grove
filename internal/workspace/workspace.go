package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type Workspace struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func List(root string) ([]Workspace, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	workspaces := make([]Workspace, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		workspaces = append(workspaces, Workspace{
			Name: name,
			Path: filepath.Join(root, name),
		})
	}
	sort.Slice(workspaces, func(i, j int) bool { return workspaces[i].Name < workspaces[j].Name })
	return workspaces, nil
}

func Resolve(root string, nameOrPath string) (Workspace, error) {
	if nameOrPath == "" {
		return Workspace{}, fmt.Errorf("workspace name is required")
	}

	path := nameOrPath
	if !filepath.IsAbs(nameOrPath) {
		path = filepath.Join(root, nameOrPath)
	}
	info, err := os.Stat(path)
	if err != nil {
		return Workspace{}, err
	}
	if !info.IsDir() {
		return Workspace{}, fmt.Errorf("workspace is not a directory: %s", path)
	}
	return Workspace{Name: filepath.Base(path), Path: path}, nil
}

func SanitizeName(input string) string {
	input = strings.ToLower(strings.TrimSpace(input))
	var out strings.Builder
	lastDash := false
	for _, r := range input {
		valid := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_'
		if valid {
			out.WriteRune(r)
			lastDash = false
			continue
		}
		if r == '-' || r == '/' || unicode.IsSpace(r) || !valid {
			if !lastDash {
				out.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(out.String(), "-")
}
