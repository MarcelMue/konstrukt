package pattern

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/marcelmue/konstrukt/pkg/color"
	"github.com/marcelmue/konstrukt/pkg/project"
	"github.com/marcelmue/konstrukt/pkg/validate"
)

var ErrInvalidFlag = errors.New("invalidFlagError")

// Spec describes a pattern independently of its command-line interface.
type Spec struct {
	Name        string
	Description string
	Attribution string
	Colors      []string
	Draw        func(*Canvas, Options) error
}

// Options controls rendering. Use DefaultOptions and override only the values
// that need to change.
type Options struct {
	Width     int
	Height    int
	Colors    []string
	Randomize bool
	Seed      int64
}

// DefaultOptions returns the standard canvas size and a copy of the pattern's
// default palette.
func DefaultOptions(spec Spec) Options {
	return Options{
		Width:  500,
		Height: 500,
		Colors: append([]string(nil), spec.Colors...),
	}
}

// ResolveOptions validates options and resolves a seeded random palette when
// requested. The returned options never alias the input palette.
func ResolveOptions(spec Spec, opts Options) (Options, error) {
	if spec.Name == "" || spec.Draw == nil || len(spec.Colors) == 0 {
		return Options{}, fmt.Errorf("invalid pattern specification")
	}
	if !validate.Size(opts.Width) || opts.Width == 0 {
		return Options{}, fmt.Errorf("%w: width must be positive", ErrInvalidFlag)
	}
	if !validate.Size(opts.Height) || opts.Height == 0 {
		return Options{}, fmt.Errorf("%w: height must be positive", ErrInvalidFlag)
	}
	if len(opts.Colors) != len(spec.Colors) {
		return Options{}, fmt.Errorf("%w: expected %d colors, got %d", ErrInvalidFlag, len(spec.Colors), len(opts.Colors))
	}

	opts.Colors = append([]string(nil), opts.Colors...)
	if opts.Randomize {
		opts.Colors = color.Randomize(len(opts.Colors), opts.Seed)
	}
	for i, value := range opts.Colors {
		if !validate.Color(value) {
			return Options{}, fmt.Errorf("%w: invalid color%d %q", ErrInvalidFlag, i+1, value)
		}
	}

	return opts, nil
}

// Render writes a complete SVG to w.
func Render(w io.Writer, spec Spec, opts Options) error {
	resolved, err := ResolveOptions(spec, opts)
	if err != nil {
		return err
	}

	writer := &errorWriter{writer: w}
	canvas := newCanvas(writer, spec.Name)
	canvas.Startview(resolved.Width, resolved.Height, 0, 0, resolved.Width, resolved.Height)
	canvas.Title(spec.Name)
	canvas.Desc(description(spec, resolved))

	if err := spec.Draw(canvas, resolved); err != nil {
		return err
	}
	canvas.End()
	return writer.err
}

func description(spec Spec, opts Options) string {
	parts := []string{project.PatternDesc(), spec.Description}
	if spec.Attribution != "" {
		parts = append(parts, spec.Attribution)
	}
	parts = append(parts, "colors: "+strings.Join(opts.Colors, ","))
	if opts.Randomize {
		parts = append(parts, fmt.Sprintf("seed: %d", opts.Seed))
	}
	return strings.Join(parts, " | ")
}

type errorWriter struct {
	writer io.Writer
	err    error
}

func (w *errorWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.writer.Write(p)
	if err != nil {
		w.err = err
	}
	return n, err
}
