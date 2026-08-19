package safety

import (
	"fmt"
	"path/filepath"
	"strings"
)

func ValidateWorkspaceName(name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsRune(name, filepath.Separator) {
		return fmt.Errorf("invalid workspace name: %s", name)
	}
	return nil
}

func IsWithinOrEqual(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	if child == parent {
		return true
	}
	return strings.HasPrefix(child, parent+string(filepath.Separator))
}

func IsDirectChild(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	if !IsWithinOrEqual(parent, child) || child == parent {
		return false
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !strings.ContainsRune(rel, filepath.Separator)
}
