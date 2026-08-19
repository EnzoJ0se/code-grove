package interactive

import (
	"bytes"
	"context"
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
