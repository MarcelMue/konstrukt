package swiss16

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "swiss16"},
		{Name: "case 1: tr color pattern", Filename: "swiss16-ca", Colors: []string{"#222f3e", "#5f27cd", "#1dd1a1"}},
		{Name: "case 2: banner resize", Filename: "swiss16-wide", Width: 2000, Height: 400},
		{Name: "right edge overdraw", Filename: "swiss16-480", Width: 480, Height: 500},
	})
}
