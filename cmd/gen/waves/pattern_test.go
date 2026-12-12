package waves

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "waves"},
		{Name: "case 1: tr color pattern", Filename: "waves-ca", Colors: []string{"#e55039", "#ecf0f1", "#fad390"}},
		{Name: "case 2: banner resize", Filename: "waves-wide", Width: 2000, Height: 400},
	})
}
