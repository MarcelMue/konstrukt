package ladysweat

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "ladysweat",
	Description: "Draws a rough interpretation of Joshua Blankenships 'Lady Sweat Repeating Pattern'.",
	Colors:      []string{"#ffffff", "#130f40", "#22a6b3"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Skewed rectangle.
	xp := []int{50, 70, 80, 60}
	yp := []int{50, 50, 30, 30}
	// Polygon.
	xt := []int{45, 80, 85, 70, 80, 60}
	yt := []int{30, 30, 20, 20, 0, 0}

	canvas.Def(func() {
		canvas.Gid("unit1", func() {
			canvas.Polygon(xp, yp)
		})
		canvas.Gid("unit2", func() {
			canvas.Polygon(xt, yt)
		})
	})

	ypositioncounter := 0
	for x := -80; x < width; x += 35 {
		for y := 0; y-60 < height; y += 60 {
			if ypositioncounter%4 == 0 {
				canvas.Use(x, y, "#unit1", "fill:"+c2)
				canvas.Use(x, y, "#unit2", "fill:"+c3)
			}
			if ypositioncounter%4 == 1 {
				canvas.Use(x, y-15, "#unit1", "fill:"+c2)
				canvas.Use(x, y-15, "#unit2", "fill:"+c3)
			}
			if ypositioncounter%4 == 2 {
				canvas.Use(x, y-30, "#unit1", "fill:"+c2)
				canvas.Use(x, y-30, "#unit2", "fill:"+c3)
			}
			if ypositioncounter%4 == 3 {
				canvas.Use(x, y-45, "#unit1", "fill:"+c2)
				canvas.Use(x, y-45, "#unit2", "fill:"+c3)
			}
		}
		ypositioncounter++
	}
	return nil
}
