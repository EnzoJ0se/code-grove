package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const DefaultRelativePath = ".config/codegrove/config.yaml"

type Config struct {
	WorkspacesRoot     string             `yaml:"workspacesRoot"`
	ProjectSearchRoots []string           `yaml:"projectSearchRoots"`
	ProjectSearchDepth int                `yaml:"projectSearchDepth"`
	Git                GitConfig          `yaml:"git"`
	Interactive        InteractiveConfig  `yaml:"interactive"`
	Bootstrap          BootstrapConfig    `yaml:"bootstrap"`
	WorkspaceHarness   WorkspaceHarness   `yaml:"workspaceHarness"`
	CopyRules          []CopyRule         `yaml:"copyRules"`
	BootstrapCommands  []BootstrapCommand `yaml:"bootstrapCommands"`
	Hooks              map[string][]Hook  `yaml:"hooks"`
	Safety             SafetyConfig       `yaml:"safety"`
	ConfigDir          string             `yaml:"-"`
}

type GitConfig struct {
	RemoteName            string   `yaml:"remoteName"`
	BaseBranchPriority    []string `yaml:"baseBranchPriority"`
	ReuseExistingBranch   bool     `yaml:"reuseExistingBranch"`
	CreateBranchIfMissing bool     `yaml:"createBranchIfMissing"`
	BranchNameTemplate    string   `yaml:"branchNameTemplate"`
}

type InteractiveConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Selector string `yaml:"selector"`
}

type BootstrapConfig struct {
	OnCreate bool `yaml:"onCreate"`
	OnAdd    bool `yaml:"onAdd"`
}

type WorkspaceHarness struct {
	AgentsFile AgentsFileConfig `yaml:"agentsFile"`
}

type AgentsFileConfig struct {
	Enabled   bool   `yaml:"enabled"`
	UseCustom bool   `yaml:"useCustom"`
	Path      string `yaml:"path"`
	Overwrite bool   `yaml:"overwrite"`
}

type CopyRule struct {
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	IfMissing bool   `yaml:"ifMissing"`
}

type BootstrapCommand struct {
	Name    string        `yaml:"name"`
	Command string        `yaml:"command"`
	Args    []string      `yaml:"args"`
	When    BootstrapWhen `yaml:"when"`
}

type BootstrapWhen struct {
	Files        []string `yaml:"files"`
	MissingFiles []string `yaml:"missingFiles"`
}

type Hook struct {
	Command         string            `yaml:"command"`
	Args            []string          `yaml:"args"`
	CWD             string            `yaml:"cwd"`
	Env             map[string]string `yaml:"env"`
	Timeout         string            `yaml:"timeout"`
	ContinueOnError bool              `yaml:"continueOnError"`
	Enabled         *bool             `yaml:"enabled"`
}

type SafetyConfig struct {
	RequireConfirmation          bool `yaml:"requireConfirmation"`
	BlockRemoveWithDirtyProjects bool `yaml:"blockRemoveWithDirtyProjects"`
	AllowForceRemove             bool `yaml:"allowForceRemove"`
	OnlyRemoveDirectChildren     bool `yaml:"onlyRemoveDirectChildren"`
	ConfirmLeftoverDeletion      bool `yaml:"confirmLeftoverDeletion"`
}

func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, DefaultRelativePath), nil
}

func Defaults() Config {
	return Config{
		WorkspacesRoot: "~/Development/workspaces",
		ProjectSearchRoots: []string{
			"~/Development/projects",
			"~/Work/Development",
		},
		ProjectSearchDepth: 4,
		Git: GitConfig{
			RemoteName:            "origin",
			BaseBranchPriority:    []string{"main", "master"},
			ReuseExistingBranch:   true,
			CreateBranchIfMissing: true,
			BranchNameTemplate:    "{{ workspace.name }}",
		},
		Interactive: InteractiveConfig{
			Enabled:  true,
			Selector: "fzf",
		},
		Bootstrap: BootstrapConfig{
			OnCreate: false,
			OnAdd:    true,
		},
		WorkspaceHarness: WorkspaceHarness{
			AgentsFile: AgentsFileConfig{
				Enabled:   true,
				UseCustom: true,
				Path:      "AGENTS.md",
				Overwrite: false,
			},
		},
		CopyRules: []CopyRule{
			{From: ".env", To: ".env", IfMissing: true},
			{From: "src/environments/environment.ts", To: "src/environments/environment.ts", IfMissing: true},
			{From: ".phpactor.json", To: ".phpactor.json", IfMissing: true},
			{From: ".cursor", To: ".cursor", IfMissing: true},
			{From: ".claude", To: ".claude", IfMissing: true},
			{From: ".agents", To: ".agents", IfMissing: true},
		},
		BootstrapCommands: []BootstrapCommand{
			{Name: "npm-install", Command: "npm", Args: []string{"i"}, When: BootstrapWhen{Files: []string{"package.json"}, MissingFiles: []string{"artisan"}}},
			{Name: "composer-install", Command: "composer", Args: []string{"install"}, When: BootstrapWhen{Files: []string{"composer.json"}}},
			{Name: "laravel-config-cache", Command: "php", Args: []string{"artisan", "config:cache"}, When: BootstrapWhen{Files: []string{"artisan", "composer.json"}}},
		},
		Hooks: map[string][]Hook{},
		Safety: SafetyConfig{
			RequireConfirmation:          true,
			BlockRemoveWithDirtyProjects: true,
			AllowForceRemove:             false,
			OnlyRemoveDirectChildren:     true,
			ConfirmLeftoverDeletion:      true,
		},
	}
}

func Load(path string) (Config, error) {
	cfg := Defaults()
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return Config{}, err
		}
	}
	cfg.ConfigDir = filepath.Dir(path)

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return expandConfig(cfg)
		}
		return Config{}, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	cfg.ConfigDir = filepath.Dir(path)
	return expandConfig(cfg)
}

func DefaultYAML() ([]byte, error) {
	cfg := Defaults()
	return yaml.Marshal(cfg)
}

func WriteDefault(path string, force bool) error {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return err
		}
	}
	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("config already exists: %s", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	data, err := DefaultYAML()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func expandConfig(cfg Config) (Config, error) {
	var err error
	cfg.WorkspacesRoot, err = ExpandPath(cfg.WorkspacesRoot)
	if err != nil {
		return Config{}, err
	}
	for i, root := range cfg.ProjectSearchRoots {
		cfg.ProjectSearchRoots[i], err = ExpandPath(root)
		if err != nil {
			return Config{}, err
		}
	}
	if cfg.ProjectSearchDepth <= 0 {
		cfg.ProjectSearchDepth = 4
	}
	return cfg, nil
}

func ExpandPath(path string) (string, error) {
	if path == "" || path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "" || path == "~" {
			return home, nil
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}
	return path, nil
}
