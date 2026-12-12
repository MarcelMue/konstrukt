package triangles

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "triangles"},
		{Name: "case 1: tr color pattern", Filename: "triangles-ca", Colors: []string{"#bdc3c7", "#f6b93b", "#f39c12", "#95a5a6"}},
		{Name: "case 2: banner resize", Filename: "triangles-wide", Width: 2000, Height: 400},
	})
}
