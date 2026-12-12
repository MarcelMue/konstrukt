package whitegold

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "whitegold"},
		{Name: "case 1: au color pattern", Filename: "whitegold-au", Colors: []string{"#dff9fb", "#6ab04c"}},
		{Name: "case 2: banner resize", Filename: "whitegold-wide", Width: 2000, Height: 400},
	})
}
