package euphonic

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "default", Filename: "euphonic"},
		{Name: "se colors", Filename: "euphonic-cv", Colors: []string{"#2980b9", "#2c3e50", "#e58e26", "#d35400", "#f6b93b", "#0c2461"}},
		{Name: "banner resize", Filename: "euphonic-wide", Width: 2000, Height: 400},
	})
}
