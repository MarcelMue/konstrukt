package qbert

import (
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func TestPattern(t *testing.T) {
	svgtest.TestPattern(t, Spec, "../../../samples", []svgtest.Case{
		{Name: "case 0: default pattern", Filename: "qbert"},
		{Name: "case 1: tr color pattern", Filename: "qbert-ca", Colors: []string{"#1abc9c", "#f39c12", "#079992"}},
		{Name: "case 2: banner resize", Filename: "qbert-wide", Width: 2000, Height: 400},
	})
}
