package triangles

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "triangles",
	Description: "Draws MarcelMues 'triangles'.",
	Colors:      []string{"#2c3e50", "#ecf0f1", "#e67e22", "#38ada9"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3, c4 := opts.Colors[0], opts.Colors[1], opts.Colors[2], opts.Colors[3]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Triangle.
	xp1 := []int{0, 0, 50}
	yp1 := []int{50, 100, 100}
	// Triangle.
	xp2 := []int{0, 0, -50}
	yp2 := []int{-50, -100, -100}
	// Triangle.
	xp3 := []int{0, 0, 100, 100}
	yp3 := []int{0, 100, 100, 0}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1)
			canvas.Polygon(xp2, yp2)
		})
		canvas.Gid("background", func() {
			canvas.Polygon(xp3, yp3)
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 100 {
		xpositioncounter := 0
		for x := -100; x < width+200; x += 100 {
			if ypositioncounter%2 == 0 && xpositioncounter%2 == 1 {
				canvas.Use(x, y, "#background", "fill:"+c4)
			}
			if ypositioncounter%2 == 1 && xpositioncounter%2 == 0 {
				canvas.Use(x, y, "#background", "fill:"+c4)
			}
			xpositioncounter++
		}
		ypositioncounter++
	}
	ypositioncounter = 0
	for y := -100; y < height+200; y += 100 {
		for x := -100; x < width+200; x += 100 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#unit", "fill:"+c3)
			}
		}
		ypositioncounter++
	}
	return nil
}
