package blockplay2

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "blockplay2"},
		{Name: "case 1: se color pattern", Filename: "blockplay2-cn", Colors: []string{"#6a89cc", "#f1c40f", "#78e08f"}},
		{Name: "case 2: banner resize", Filename: "blockplay2-wide", Width: 2000, Height: 400},
	})
}
