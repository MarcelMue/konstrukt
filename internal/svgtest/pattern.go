package svgtest

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/marcelmue/konstrukt/pkg/pattern"
)

// Case describes one golden SVG rendering.
type Case struct {
	Name      string
	Filename  string
	Width     int
	Height    int
	Colors    []string
	Randomize bool
	Seed      int64
}

// TestPattern renders golden cases and checks polygon and sizing invariants.
func TestPattern(t *testing.T, spec pattern.Spec, goldenDir string, cases []Case) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			opts := pattern.DefaultOptions(spec)
			if tc.Width != 0 {
				opts.Width = tc.Width
			}
			if tc.Height != 0 {
				opts.Height = tc.Height
			}
			if tc.Colors != nil {
				opts.Colors = append([]string(nil), tc.Colors...)
			}
			opts.Randomize = tc.Randomize
			opts.Seed = tc.Seed

			var output bytes.Buffer
			if err := pattern.Render(&output, spec, opts); err != nil {
				t.Fatalf("render pattern: %v", err)
			}
			if err := CheckPolygons(bytes.NewReader(output.Bytes())); err != nil {
				t.Errorf("polygon invariant failed: %v", err)
			}

			goldenFilename := filepath.Join(goldenDir, tc.Filename+".svg")
			if *update {
				if err := os.WriteFile(goldenFilename, output.Bytes(), 0o644); err != nil {
					t.Fatalf("update golden SVG: %v", err)
				}
			}

			golden, err := os.ReadFile(goldenFilename)
			if err != nil {
				t.Fatalf("read golden SVG: %v", err)
			}
			if !bytes.Equal(output.Bytes(), golden) {
				t.Errorf("generated SVG does not match %q; run `make samples` to refresh samples", goldenFilename)
			}
		})
	}

	for _, size := range [][2]int{{17, 31}, {480, 200}, {1000, 1000}} {
		t.Run(fmt.Sprintf("invariants-%dx%d", size[0], size[1]), func(t *testing.T) {
			opts := pattern.DefaultOptions(spec)
			opts.Width, opts.Height = size[0], size[1]
			var output bytes.Buffer
			if err := pattern.Render(&output, spec, opts); err != nil {
				t.Fatalf("render pattern: %v", err)
			}
			if err := CheckPolygons(bytes.NewReader(output.Bytes())); err != nil {
				t.Errorf("polygon invariant failed: %v", err)
			}
		})
	}
}
