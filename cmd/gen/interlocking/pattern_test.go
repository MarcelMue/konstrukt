package interlocking

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "interlocking"},
		{Name: "case 1: tr color pattern", Filename: "interlocking-es", Colors: []string{"#f7f1e3", "#40407a", "#33d9b2"}},
		{Name: "case 2: banner resize", Filename: "interlocking-wide", Width: 2000, Height: 400},
	})
}
