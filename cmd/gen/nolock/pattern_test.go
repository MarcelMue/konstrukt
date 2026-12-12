package nolock

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "nolock"},
		{Name: "case 1: tr color pattern", Filename: "nolock-ca", Colors: []string{"#6a89cc", "#f6b93b", "#9b59b6"}},
		{Name: "case 2: banner resize", Filename: "nolock-wide", Width: 2000, Height: 400},
	})
}
