package modernhive

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "modernhive"},
		{Name: "case 1: in color pattern", Filename: "modernhive-in", Colors: []string{"#b33771", "#55e6c1"}},
		{Name: "case 2: banner resize", Filename: "modernhive-wide", Width: 2000, Height: 400},
		{Name: "doubled canvas keeps phase", Filename: "modernhive-double", Width: 1000, Height: 1000},
	})
}
