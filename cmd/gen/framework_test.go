package gen

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcelmue/konstrukt/cmd/gen/euphonic"
	"github.com/marcelmue/konstrukt/cmd/gen/janein"
	"github.com/marcelmue/konstrukt/pkg/pattern"
)

func TestCommandColorFlags(t *testing.T) {
	for _, spec := range []pattern.Spec{janein.Spec, euphonic.Spec} {
		t.Run(spec.Name, func(t *testing.T) {
			for i, expected := range spec.Colors {
				cmd := newCommand(spec)
				name := fmt.Sprintf("color%d", i+1)
				flag := cmd.Flags().Lookup(name)
				if flag == nil {
					t.Fatalf("missing --%s", name)
				}
				if flag.DefValue != expected {
					t.Errorf("--%s default: expected %q, got %q", name, expected, flag.DefValue)
				}

				filename := filepath.Join(t.TempDir(), "invalid.svg")
				cmd.SetArgs([]string{"--filename", filename, "--" + name, "invalid"})
				if err := cmd.Execute(); !errors.Is(err, pattern.ErrInvalidFlag) {
					t.Fatalf("--%s: expected invalid flag error, got %v", name, err)
				}
			}
		})
	}
}

func TestEuphonicCommandUsesEveryColor(t *testing.T) {
	colors := []string{"#111111", "#222222", "#333333", "#444444", "#555555", "#666666"}
	filename := filepath.Join(t.TempDir(), "euphonic.svg")
	args := []string{"--filename", filename, "--width", "17", "--height", "31"}
	for i, value := range colors {
		args = append(args, fmt.Sprintf("--color%d", i+1), value)
	}

	cmd := newCommand(euphonic.Spec)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	output, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	for _, value := range colors {
		if !strings.Contains(string(output), value) {
			t.Errorf("output does not contain %s", value)
		}
	}
}

func TestCommandSeedIsReproducible(t *testing.T) {
	dir := t.TempDir()
	render := func(filename string) []byte {
		cmd := newCommand(janein.Spec)
		cmd.SetArgs([]string{"--filename", filename, "--randomize", "--seed", "42", "--width", "50", "--height", "50"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
		output, err := os.ReadFile(filename)
		if err != nil {
			t.Fatalf("read output: %v", err)
		}
		return output
	}

	first := render(filepath.Join(dir, "first.svg"))
	second := render(filepath.Join(dir, "second.svg"))
	if string(first) != string(second) {
		t.Error("same seed produced different command output")
	}
}
