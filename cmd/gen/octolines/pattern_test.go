package octolines

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "octolines"},
		{Name: "case 1: se color pattern", Filename: "octolines-cn", Colors: []string{"#2c3e50", "#bdc3c7", "#b8e994"}},
		{Name: "case 2: banner resize", Filename: "octolines-wide", Width: 2000, Height: 400},
	})
}
