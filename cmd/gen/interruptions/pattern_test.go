package interruptions

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "interruptions"},
		{Name: "case 1: tr color pattern", Filename: "interruptions-br", Colors: []string{"#00a8ff", "#2f3640", "#fbc531"}},
		{Name: "case 2: banner resize", Filename: "interruptions-wide", Width: 2000, Height: 400},
	})
}
