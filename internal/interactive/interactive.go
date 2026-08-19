package interactive

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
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

func NewPrompter(selector string) (Prompter, error) {
	switch selector {
	case "", "fzf":
		if _, err := exec.LookPath("fzf"); err == nil {
			return FZFPrompter{}, nil
		}
		return BuiltinPrompter{}, nil
	case "builtin":
		return BuiltinPrompter{}, nil
	default:
		return nil, fmt.Errorf("unsupported selector: %s", selector)
	}
}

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
		if _, err := fmt.Fprintln(stdin, option.Label); err != nil {
			_ = stdin.Close()
			return Option{}, err
		}
	}
	if err := stdin.Close(); err != nil {
		return Option{}, err
	}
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
		if _, err := fmt.Fprintln(stdin, option.Label); err != nil {
			_ = stdin.Close()
			return nil, err
		}
	}
	if err := stdin.Close(); err != nil {
		return nil, err
	}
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
	if _, err := fmt.Printf("%s: ", prompt); err != nil {
		return "", err
	}
	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	return strings.TrimSpace(value), err
}

func (FZFPrompter) Confirm(prompt string, defaultValue bool) (bool, error) {
	return confirm(os.Stdin, os.Stdout, prompt, defaultValue)
}

type BuiltinPrompter struct {
	In  io.Reader
	Out io.Writer
}

func (p BuiltinPrompter) Select(ctx context.Context, prompt string, options []Option) (Option, error) {
	if len(options) == 0 {
		return Option{}, fmt.Errorf("no options available")
	}
	if err := ctx.Err(); err != nil {
		return Option{}, err
	}
	out := p.writer()
	if _, err := fmt.Fprintf(out, "%s:\n", prompt); err != nil {
		return Option{}, err
	}
	for i, option := range options {
		if _, err := fmt.Fprintf(out, "%d. %s\n", i+1, option.Label); err != nil {
			return Option{}, err
		}
	}
	if _, err := fmt.Fprint(out, "Choose number: "); err != nil {
		return Option{}, err
	}
	line, err := p.readLine()
	if err != nil {
		return Option{}, err
	}
	index, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || index < 1 || index > len(options) {
		return Option{}, fmt.Errorf("invalid selection")
	}
	return options[index-1], nil
}

func (p BuiltinPrompter) MultiSelect(ctx context.Context, prompt string, options []Option) ([]Option, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options available")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := p.writer()
	if _, err := fmt.Fprintf(out, "%s:\n", prompt); err != nil {
		return nil, err
	}
	for i, option := range options {
		if _, err := fmt.Fprintf(out, "%d. %s\n", i+1, option.Label); err != nil {
			return nil, err
		}
	}
	if _, err := fmt.Fprint(out, "Choose numbers separated by comma: "); err != nil {
		return nil, err
	}
	line, err := p.readLine()
	if err != nil {
		return nil, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, nil
	}
	selected := map[int]bool{}
	fields := strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
	result := make([]Option, 0, len(fields))
	for _, field := range fields {
		index, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil || index < 1 || index > len(options) {
			return nil, fmt.Errorf("invalid selection: %s", field)
		}
		if selected[index] {
			continue
		}
		selected[index] = true
		result = append(result, options[index-1])
	}
	return result, nil
}

func (p BuiltinPrompter) Input(prompt string) (string, error) {
	if _, err := fmt.Fprintf(p.writer(), "%s: ", prompt); err != nil {
		return "", err
	}
	return p.readLine()
}

func (p BuiltinPrompter) Confirm(prompt string, defaultValue bool) (bool, error) {
	return confirm(p.reader(), p.writer(), prompt, defaultValue)
}

func (p BuiltinPrompter) reader() io.Reader {
	if p.In != nil {
		return p.In
	}
	return os.Stdin
}

func (p BuiltinPrompter) writer() io.Writer {
	if p.Out != nil {
		return p.Out
	}
	return os.Stdout
}

func (p BuiltinPrompter) readLine() (string, error) {
	reader := bufio.NewReader(p.reader())
	value, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

func confirm(in io.Reader, out io.Writer, prompt string, defaultValue bool) (bool, error) {
	suffix := "[y/N]"
	if defaultValue {
		suffix = "[Y/n]"
	}
	if _, err := fmt.Fprintf(out, "%s %s: ", prompt, suffix); err != nil {
		return false, err
	}
	reader := bufio.NewReader(in)
	value, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return defaultValue, nil
	}
	return value == "y" || value == "yes" || value == "s" || value == "sim", nil
}
