package hourglass

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "hourglass"},
		{Name: "case 1: se color pattern", Filename: "hourglass-cn", Colors: []string{"#e55039", "#fa983a", "#fad390"}},
		{Name: "case 2: banner resize", Filename: "hourglass-wide", Width: 2000, Height: 400},
		{Name: "tall canvas overdraw", Filename: "hourglass-tall", Width: 100, Height: 1000},
	})
}
