package shining

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "shining"},
		{Name: "case 1: tr color pattern", Filename: "shining-es", Colors: []string{"#ffb142", "#d1ccc0", "#2c2c54"}},
		{Name: "case 2: banner resize", Filename: "shining-wide", Width: 2000, Height: 400},
	})
}
