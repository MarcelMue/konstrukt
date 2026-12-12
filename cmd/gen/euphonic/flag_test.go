package euphonic

import (
	"fmt"
	"testing"

	"github.com/spf13/cobra"
)

func TestFlagColorBindings(t *testing.T) {
	f := &flag{}
	cmd := &cobra.Command{}
	f.Init(cmd)

	want := []string{"#111111", "#222222", "#333333", "#444444", "#555555", "#666666"}
	for i, color := range want {
		name := fmt.Sprintf("color%d", i+1)
		if err := cmd.Flags().Set(name, color); err != nil {
			t.Fatalf("set %s: %v", name, err)
		}
	}

	fields := colorFields(f)
	for i, field := range fields {
		if *field != want[i] {
			t.Errorf("color%d: expected %q, got %q", i+1, want[i], *field)
		}
	}
}

func TestFlagValidateColors(t *testing.T) {
	for i := 0; i < 6; i++ {
		t.Run(fmt.Sprintf("color%d", i+1), func(t *testing.T) {
			f := &flag{}
			cmd := &cobra.Command{}
			f.Init(cmd)

			*colorFields(f)[i] = "invalid"
			if err := f.Validate(); !IsInvalidFlag(err) {
				t.Fatalf("expected invalid flag error, got %v", err)
			}
		})
	}
}

func colorFields(f *flag) []*string {
	return []*string{&f.Color1, &f.Color2, &f.Color3, &f.Color4, &f.Color5, &f.Color6}
}
