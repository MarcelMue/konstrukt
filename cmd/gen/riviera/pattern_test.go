package riviera

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "riviera"},
		{Name: "case 1: tr color pattern", Filename: "riviera-ca", Colors: []string{"#27ae60", "#2980b9", "#f1c40f"}},
		{Name: "case 2: banner resize", Filename: "riviera-wide", Width: 2000, Height: 400},
	})
}
