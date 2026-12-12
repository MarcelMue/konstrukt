package hex22

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "hex22"},
		{Name: "case 1: se color pattern", Filename: "hex22-cv", Colors: []string{"#e74c3c", "#1e3799", "#82ccdd", "#ecf0f1"}},
		{Name: "case 2: banner resize", Filename: "hex22-wide", Width: 2000, Height: 400},
		{Name: "bottom edge overdraw", Filename: "hex22-short", Width: 500, Height: 200},
	})
}
