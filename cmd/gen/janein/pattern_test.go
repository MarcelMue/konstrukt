package janein

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "default", Filename: "janein"},
		{Name: "tr colors", Filename: "janein-cn", Colors: []string{"#ced6e0", "#ffa502"}},
		{Name: "banner resize", Filename: "janein-wide", Width: 2000, Height: 400},
	})
}
