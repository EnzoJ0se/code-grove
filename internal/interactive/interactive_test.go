package interactive

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestBuiltinPrompterSelect(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("2\n"), Out: &bytes.Buffer{}}
	selected, err := prompter.Select(context.Background(), "Select", []Option{{Label: "one", Value: "1"}, {Label: "two", Value: "2"}})
	if err != nil {
		t.Fatal(err)
	}
	if selected.Value != "2" {
		t.Fatalf("unexpected selection: %#v", selected)
	}
}

func TestBuiltinPrompterMultiSelect(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("1, 3\n"), Out: &bytes.Buffer{}}
	selected, err := prompter.MultiSelect(context.Background(), "Select", []Option{{Label: "one", Value: "1"}, {Label: "two", Value: "2"}, {Label: "three", Value: "3"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || selected[0].Value != "1" || selected[1].Value != "3" {
		t.Fatalf("unexpected selection: %#v", selected)
	}
}

func TestBuiltinPrompterSelectRetriesInvalidInput(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("bad\n1\n"), Out: &bytes.Buffer{}}
	selected, err := prompter.Select(context.Background(), "Select", []Option{{Label: "one", Value: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if selected.Value != "1" {
		t.Fatalf("unexpected selection: %#v", selected)
	}
}

func TestBuiltinPrompterSelectCancel(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("q\n"), Out: &bytes.Buffer{}}
	_, err := prompter.Select(context.Background(), "Select", []Option{{Label: "one", Value: "1"}})
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("expected ErrCancelled, got %v", err)
	}
}

func TestBuiltinPrompterMultiSelectCancel(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("\n"), Out: &bytes.Buffer{}}
	_, err := prompter.MultiSelect(context.Background(), "Select", []Option{{Label: "one", Value: "1"}})
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("expected ErrCancelled, got %v", err)
	}
}

func TestBuiltinPrompterConfirm(t *testing.T) {
	prompter := BuiltinPrompter{In: bytes.NewBufferString("sim\n"), Out: &bytes.Buffer{}}
	confirmed, err := prompter.Confirm("Confirm", false)
	if err != nil {
		t.Fatal(err)
	}
	if !confirmed {
		t.Fatal("expected confirmation")
	}
}

func TestNewPrompterSupportsBuiltin(t *testing.T) {
	prompter, err := NewPrompter("builtin")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := prompter.(BuiltinPrompter); !ok {
		t.Fatalf("unexpected prompter: %T", prompter)
	}
}

func TestFZFArgsSelectLayout(t *testing.T) {
	args := fzfArgs("CodeGrove", false)

	expectArg(t, args, "--layout=reverse")
	expectArg(t, args, "--border=rounded")
	expectArgValue(t, args, "--height", "60%")
	expectArg(t, args, "--info=inline")
	expectArgValue(t, args, "--prompt", "CodeGrove > ")
	expectArgValue(t, args, "--header", "ENTER confirm | ESC cancel")
	expectArgValue(t, args, "--delimiter", "\t")
	expectArgValue(t, args, "--with-nth", "2..")
}

func TestFZFArgsMultiSelectLayout(t *testing.T) {
	args := fzfArgs("Select projects", true)

	expectArg(t, args, "--multi")
	expectArg(t, args, "--layout=reverse")
	expectArg(t, args, "--border=rounded")
	expectArgValue(t, args, "--height", "80%")
	expectArg(t, args, "--info=inline")
	expectArgValue(t, args, "--prompt", "Select projects > ")
	expectArgValue(t, args, "--marker", "*")
	expectArgValue(t, args, "--header", "TAB mark | ENTER confirm | ESC cancel")
	expectArgValue(t, args, "--delimiter", "\t")
	expectArgValue(t, args, "--with-nth", "2..")
}

func TestFZFOptionLineUsesIndexAndDisplayLabel(t *testing.T) {
	line := fzfOptionLine(3, Option{Label: "backend\tapi\n/path", Value: "ignored"})
	if line != "3\tbackend api /path" {
		t.Fatalf("unexpected fzf line: %q", line)
	}
}

func TestFZFSelectionIndex(t *testing.T) {
	index, err := fzfSelectionIndex("1\tduplicate label\n", 3)
	if err != nil {
		t.Fatal(err)
	}
	if index != 1 {
		t.Fatalf("unexpected index: %d", index)
	}
}

func TestFZFSelectionIndexesPreservesOptionIndex(t *testing.T) {
	selected, err := fzfSelectionIndexes("2\tsame\n0\tsame\n", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || !selected[0] || !selected[2] {
		t.Fatalf("unexpected selected indexes: %#v", selected)
	}
}

func expectArg(t *testing.T, args []string, expected string) {
	t.Helper()
	for _, arg := range args {
		if arg == expected {
			return
		}
	}
	t.Fatalf("expected arg %q in %#v", expected, args)
}

func expectArgValue(t *testing.T, args []string, key string, expected string) {
	t.Helper()
	for i := 0; i < len(args)-1; i++ {
		if args[i] == key {
			if args[i+1] != expected {
				t.Fatalf("expected %s value %q, got %q", key, expected, args[i+1])
			}
			return
		}
	}
	t.Fatalf("expected arg %q in %#v", key, args)
}
