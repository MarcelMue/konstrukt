package pantheon

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "pantheon"},
		{Name: "case 1: au color pattern", Filename: "pantheon-au", Colors: []string{"#bdc3c7", "#6a89cc"}},
		{Name: "case 2: banner resize", Filename: "pantheon-wide", Width: 2000, Height: 400},
	})
}
