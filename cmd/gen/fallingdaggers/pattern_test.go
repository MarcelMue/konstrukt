package fallingdaggers

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "fallingdaggers"},
		{Name: "case 1: in color pattern", Filename: "fallingdaggers-in", Colors: []string{"#e55039", "#f39c12"}},
		{Name: "case 2: banner resize", Filename: "fallingdaggers-wide", Width: 2000, Height: 400},
	})
}
