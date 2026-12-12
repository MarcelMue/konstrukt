package blockplay

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "blockplay"},
		{Name: "case 1: se color pattern", Filename: "blockplay-cn", Colors: []string{"#ced6e0", "#ff6b81"}},
		{Name: "case 2: banner resize", Filename: "blockplay-wide", Width: 2000, Height: 400},
	})
}
