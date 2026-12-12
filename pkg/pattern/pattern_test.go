package pattern

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

var testSpec = Spec{
	Name:        "test",
	Description: "Test pattern",
	Colors:      []string{"#ffffff", "#000000"},
	Draw: func(canvas *Canvas, opts Options) error {
		canvas.Def(func() {
			canvas.Gid("unit", func() {
				canvas.Polygon([]int{0, 10, 0}, []int{0, 0, 10}, "fill:"+opts.Colors[0])
			})
		})
		canvas.Use(0, 0, "#unit", "fill:"+opts.Colors[1])
		canvas.Lines([]int{0, 10, 20}, []int{0, 10, 0}, 2, "fill:"+opts.Colors[1])
		return nil
	},
}

func TestRender(t *testing.T) {
	opts := DefaultOptions(testSpec)
	opts.Width, opts.Height = 100, 200
	var output bytes.Buffer
	if err := Render(&output, testSpec, opts); err != nil {
		t.Fatalf("render: %v", err)
	}

	svg := output.String()
	for _, expected := range []string{
		`viewBox="0 0 100 200"`,
		`<title>test</title>`,
		`id="test-unit"`,
		`href="#test-unit"`,
	} {
		if !strings.Contains(svg, expected) {
			t.Errorf("expected output to contain %q", expected)
		}
	}
	if strings.Contains(svg, "<polyline") {
		t.Error("Lines emitted a polyline instead of polygons")
	}
}

func TestRenderSeedIsReproducible(t *testing.T) {
	opts := DefaultOptions(testSpec)
	opts.Randomize = true
	opts.Seed = 42

	var first, second bytes.Buffer
	if err := Render(&first, testSpec, opts); err != nil {
		t.Fatalf("first render: %v", err)
	}
	if err := Render(&second, testSpec, opts); err != nil {
		t.Fatalf("second render: %v", err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Error("same seed produced different output")
	}
	if !strings.Contains(first.String(), "seed: 42") {
		t.Error("seed metadata is missing")
	}
}

func TestRenderRejectsInvalidOptions(t *testing.T) {
	testCases := []struct {
		name   string
		mutate func(*Options)
	}{
		{name: "zero width", mutate: func(o *Options) { o.Width = 0 }},
		{name: "zero height", mutate: func(o *Options) { o.Height = 0 }},
		{name: "wrong palette size", mutate: func(o *Options) { o.Colors = []string{"#ffffff"} }},
		{name: "invalid color", mutate: func(o *Options) { o.Colors[0] = "invalid" }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			opts := DefaultOptions(testSpec)
			tc.mutate(&opts)
			if err := Render(&bytes.Buffer{}, testSpec, opts); !errors.Is(err, ErrInvalidFlag) {
				t.Fatalf("expected invalid flag error, got %v", err)
			}
		})
	}
}

func TestRenderReturnsWriterError(t *testing.T) {
	expected := errors.New("write failed")
	opts := DefaultOptions(testSpec)
	if err := Render(erroringWriter{err: expected}, testSpec, opts); !errors.Is(err, expected) {
		t.Fatalf("expected writer error, got %v", err)
	}
}

type erroringWriter struct{ err error }

func (w erroringWriter) Write([]byte) (int, error) { return 0, w.err }
