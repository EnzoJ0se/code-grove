package bootstrap

import "os"
import "path/filepath"

type When struct {
	Files        []string
	MissingFiles []string
}

func Matches(projectDir string, when When) bool {
	for _, file := range when.Files {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
			return false
		}
	}
	for _, file := range when.MissingFiles {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err == nil {
			return false
		}
	}
	return true
}
