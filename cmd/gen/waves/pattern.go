package waves

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "waves",
	Description: "Draws MarcelMues 'waves'.",
	Colors:      []string{"#4a69bd", "#34495e", "#b8e994"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp1 := []int{0, 0, 20, 20, 30, 30, 30}
	yp1 := []int{0, 20, 50, 80, 80, 50, 40}

	canvas.Def(func() {
		canvas.Gid("shape", func() {
			canvas.Polygon(xp1, yp1)
		})
		canvas.Gid("unit", func() {
			canvas.Use(0, 0, "#shape")
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, -1, func() {
				canvas.Use(0, 0, "#shape")
			})
		})
	})

	for y := -100; y < height+200; y += 160 {
		xpositioncounter := 0
		for x := -120; x < width+200; x += 50 {
			if xpositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y+80, "#runit", "fill:"+c3)
			}
			if xpositioncounter%2 == 1 {
				canvas.Use(x, y+80, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c3)
			}

			xpositioncounter++
		}
	}
	return nil
}
