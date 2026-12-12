package ladysweat

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "ladysweat"},
		{Name: "case 1: ru color pattern", Filename: "ladysweat-ru", Colors: []string{"#303952", "#f8a5c2", "#778beb"}},
		{Name: "case 2: banner resize", Filename: "ladysweat-wide", Width: 2000, Height: 400},
	})
}
