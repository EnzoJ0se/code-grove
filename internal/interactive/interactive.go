package interactive

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Option struct {
	Label string
	Value string
}

type Prompter interface {
	Select(ctx context.Context, prompt string, options []Option) (Option, error)
	MultiSelect(ctx context.Context, prompt string, options []Option) ([]Option, error)
	Input(prompt string) (string, error)
	Confirm(prompt string, defaultValue bool) (bool, error)
}

type FZFPrompter struct{}

func (FZFPrompter) Select(ctx context.Context, prompt string, options []Option) (Option, error) {
	if len(options) == 0 {
		return Option{}, fmt.Errorf("no options available")
	}
	cmd := exec.CommandContext(ctx, "fzf", "--prompt", prompt+" > ", "--height", "60%", "--header", "ENTER confirm | ESC cancel")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return Option{}, err
	}
	cmd.Stderr = os.Stderr
	out := strings.Builder{}
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return Option{}, err
	}
	for _, option := range options {
		fmt.Fprintln(stdin, option.Label)
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		return Option{}, err
	}
	selected := strings.TrimSpace(out.String())
	for _, option := range options {
		if option.Label == selected {
			return option, nil
		}
	}
	return Option{}, fmt.Errorf("selection not found")
}

func (FZFPrompter) MultiSelect(ctx context.Context, prompt string, options []Option) ([]Option, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options available")
	}
	cmd := exec.CommandContext(ctx, "fzf", "--multi", "--prompt", prompt+" > ", "--height", "70%", "--header", "TAB mark | ENTER confirm | ESC cancel")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	out := strings.Builder{}
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	for _, option := range options {
		fmt.Fprintln(stdin, option.Label)
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	selected := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			selected[line] = true
		}
	}
	result := make([]Option, 0, len(selected))
	for _, option := range options {
		if selected[option.Label] {
			result = append(result, option)
		}
	}
	return result, nil
}

func (FZFPrompter) Input(prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)
	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	return strings.TrimSpace(value), err
}

func (FZFPrompter) Confirm(prompt string, defaultValue bool) (bool, error) {
	suffix := "[y/N]"
	if defaultValue {
		suffix = "[Y/n]"
	}
	fmt.Printf("%s %s: ", prompt, suffix)
	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return defaultValue, nil
	}
	return value == "y" || value == "yes" || value == "s" || value == "sim", nil
}
