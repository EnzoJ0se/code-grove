package interactive

import (
	"bufio"
	"context"
	"errors"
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

var ErrCancelled = errors.New("cancelled")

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
	cmd := exec.CommandContext(ctx, "fzf", fzfArgs(prompt, false)...)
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
	for i, option := range options {
		if _, err := fmt.Fprintln(stdin, fzfOptionLine(i, option)); err != nil {
			_ = stdin.Close()
			return Option{}, err
		}
	}
	if err := stdin.Close(); err != nil {
		return Option{}, err
	}
	if err := cmd.Wait(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Option{}, ctxErr
		}
		return Option{}, ErrCancelled
	}
	index, err := fzfSelectionIndex(out.String(), len(options))
	if err != nil {
		return Option{}, err
	}
	return options[index], nil
}

func (FZFPrompter) MultiSelect(ctx context.Context, prompt string, options []Option) ([]Option, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options available")
	}
	cmd := exec.CommandContext(ctx, "fzf", fzfArgs(prompt, true)...)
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
	for i, option := range options {
		if _, err := fmt.Fprintln(stdin, fzfOptionLine(i, option)); err != nil {
			_ = stdin.Close()
			return nil, err
		}
	}
	if err := stdin.Close(); err != nil {
		return nil, err
	}
	if err := cmd.Wait(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, ErrCancelled
	}
	selected, err := fzfSelectionIndexes(out.String(), len(options))
	if err != nil {
		return nil, err
	}
	result := make([]Option, 0, len(selected))
	for i, option := range options {
		if selected[i] {
			result = append(result, option)
		}
	}
	return result, nil
}

func fzfArgs(prompt string, multi bool) []string {
	height := "60%"
	header := "ENTER confirm | ESC cancel"
	args := []string{
		"--layout=reverse",
		"--border=rounded",
		"--height", height,
		"--info=inline",
		"--prompt", prompt + " > ",
		"--pointer", ">",
		"--header", header,
		"--delimiter", "\t",
		"--with-nth", "2..",
	}
	if multi {
		height = "80%"
		header = "TAB mark | ENTER confirm | ESC cancel"
		args = []string{
			"--multi",
			"--layout=reverse",
			"--border=rounded",
			"--height", height,
			"--info=inline",
			"--prompt", prompt + " > ",
			"--pointer", ">",
			"--marker", "*",
			"--header", header,
			"--delimiter", "\t",
			"--with-nth", "2..",
		}
	}
	return args
}

func fzfOptionLine(index int, option Option) string {
	return fmt.Sprintf("%d\t%s", index, fzfDisplayLabel(option.Label))
}

func fzfDisplayLabel(label string) string {
	replacer := strings.NewReplacer("\t", " ", "\n", " ", "\r", " ")
	return replacer.Replace(label)
}

func fzfSelectionIndex(output string, optionCount int) (int, error) {
	line := strings.TrimSpace(output)
	if line == "" {
		return 0, fmt.Errorf("selection not found")
	}
	indexText, _, _ := strings.Cut(line, "\t")
	index, err := strconv.Atoi(strings.TrimSpace(indexText))
	if err != nil || index < 0 || index >= optionCount {
		return 0, fmt.Errorf("selection not found")
	}
	return index, nil
}

func fzfSelectionIndexes(output string, optionCount int) (map[int]bool, error) {
	selected := map[int]bool{}
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		index, err := fzfSelectionIndex(line, optionCount)
		if err != nil {
			return nil, err
		}
		selected[index] = true
	}
	return selected, nil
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
	reader := bufio.NewReader(p.reader())
	for {
		out := p.writer()
		if _, err := fmt.Fprintf(out, "%s:\n", prompt); err != nil {
			return Option{}, err
		}
		for i, option := range options {
			if _, err := fmt.Fprintf(out, "%d. %s\n", i+1, option.Label); err != nil {
				return Option{}, err
			}
		}
		if _, err := fmt.Fprint(out, "Choose number, or q to cancel: "); err != nil {
			return Option{}, err
		}
		line, err := readLine(reader)
		if err != nil {
			return Option{}, err
		}
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "" || line == "q" || line == "quit" {
			return Option{}, ErrCancelled
		}
		index, err := strconv.Atoi(line)
		if err != nil || index < 1 || index > len(options) {
			if _, err := fmt.Fprintln(out, "Invalid selection."); err != nil {
				return Option{}, err
			}
			continue
		}
		return options[index-1], nil
	}
}

func (p BuiltinPrompter) MultiSelect(ctx context.Context, prompt string, options []Option) ([]Option, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options available")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(p.reader())
	for {
		out := p.writer()
		if _, err := fmt.Fprintf(out, "%s:\n", prompt); err != nil {
			return nil, err
		}
		for i, option := range options {
			if _, err := fmt.Fprintf(out, "%d. %s\n", i+1, option.Label); err != nil {
				return nil, err
			}
		}
		if _, err := fmt.Fprint(out, "Choose numbers separated by comma, or q to cancel: "); err != nil {
			return nil, err
		}
		line, err := readLine(reader)
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "" || line == "q" || line == "quit" {
			return nil, ErrCancelled
		}
		selected := map[int]bool{}
		fields := strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		result := make([]Option, 0, len(fields))
		invalid := ""
		for _, field := range fields {
			index, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil || index < 1 || index > len(options) {
				invalid = field
				break
			}
			if selected[index] {
				continue
			}
			selected[index] = true
			result = append(result, options[index-1])
		}
		if invalid != "" {
			if _, err := fmt.Fprintf(out, "Invalid selection: %s\n", invalid); err != nil {
				return nil, err
			}
			continue
		}
		return result, nil
	}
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
	return readLine(bufio.NewReader(p.reader()))
}

func readLine(reader *bufio.Reader) (string, error) {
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
