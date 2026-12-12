package quadrat

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "quadrat"},
		{Name: "case 1: fr color pattern", Filename: "quadrat-fr", Colors: []string{"#f6b93b", "#38ada9"}},
		{Name: "case 2: banner resize", Filename: "quadrat-wide", Width: 2000, Height: 400},
	})
}
