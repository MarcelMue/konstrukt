package whitegold2

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "whitegold2",
	Description: "Draws MarcelMues 'whitegold2'.",
	Colors:      []string{"#95a5a6", "#ecf0f1"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp := []int{40, 0, 40, 80}
	yp := []int{0, 40, 80, 40}

	// Polyline.
	xl := []int{70, 40, 70}
	yl := []int{10, 40, 70}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp, yp, "fill:"+c2)
			canvas.Lines(xl, yl, 10, "fill:"+c1)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, 1, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 50 {
		for x := -200; x < width+200; x += 100 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit")
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x+30, y, "#runit")
			}
		}
		ypositioncounter++
	}
	return nil
}
