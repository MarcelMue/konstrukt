package scaffold

var PatternTemplate = `package {{ .Name }}

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "{{ .Name }}",
	Description: "Draws {{ .Author }}s '{{ .Name }}'.",
	Attribution: "{{ .Author }}",
	Colors:      []string{"#bdc581", "#2c3a47"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Add your implementation here!
	canvas.Polygon([]int{0, 50, 100}, []int{0, 100, 0}, "fill:"+c2)

	return nil
}
`

var PatternTestTemplate = `package {{ .Name }}

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "default", Filename: "{{ .Name }}"},
		{Name: "colors", Filename: "{{ .Name }}-in", Colors: []string{"#e55039", "#f39c12"}},
		{Name: "banner resize", Filename: "{{ .Name }}-wide", Width: 2000, Height: 400},
	})
}
`
