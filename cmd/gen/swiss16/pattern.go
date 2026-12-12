package swiss16

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "swiss16",
	Description: "Draws a rough interpretation of Neo Geometrics 'swiss-16'.",
	Colors:      []string{"#000000", "#d63031", "#ffeaa7"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp := []int{0, 0, 40, 60}
	yp := []int{0, 50, 90, 60}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp, yp)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, 1, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -60; y < height; y += 60 {
		for x := -120; x < width+120; x += 120 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c3)
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x+60, y, "#unit", "fill:"+c2)
				canvas.Use(x+60, y, "#runit", "fill:"+c3)
			}
		}
		ypositioncounter++
	}
	return nil
}
