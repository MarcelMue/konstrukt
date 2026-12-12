package fiftyfive

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "fiftyfive"},
		{Name: "case 1: tr color pattern", Filename: "fiftyfive-tr", Colors: []string{"#cd84f1", "#4b4b4b", "#ffaf40"}},
		{Name: "case 2: banner resize", Filename: "fiftyfive-wide", Width: 2000, Height: 400},
	})
}
