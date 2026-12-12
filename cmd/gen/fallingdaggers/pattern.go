package fallingdaggers

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "fallingdaggers",
	Description: "Draws MarcelMues 'fallingdaggers'.",
	Colors:      []string{"#bdc581", "#2c3a47"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp := []int{50, 25, 75}
	yp := []int{0, 25, 75}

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
	for y := -56; y < height+200; y += 56 {
		for x := -200; x < width+200; x += 200 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c2)
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x+100, y, "#unit", "fill:"+c2)
				canvas.Use(x+100, y, "#runit", "fill:"+c2)
			}
		}
		ypositioncounter++
	}
	return nil
}
