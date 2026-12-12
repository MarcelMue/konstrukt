package whitegold2

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "whitegold2"},
		{Name: "case 1: se color pattern", Filename: "whitegold2-se", Colors: []string{"#1e272e", "#f53b57"}},
		{Name: "case 2: banner resize", Filename: "whitegold2-wide", Width: 2000, Height: 400},
	})
}
