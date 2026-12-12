package woozoo

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "woozoo"},
		{Name: "case 1: se color pattern", Filename: "woozoo-cv", Colors: []string{"#079992", "#ecf0f1", "#0c2461"}},
		{Name: "case 2: banner resize", Filename: "woozoo-wide", Width: 2000, Height: 400},
	})
}
