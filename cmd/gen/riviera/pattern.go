package riviera

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "riviera",
	Description: "Draws MarcelMues 'riviera'.",
	Colors:      []string{"#34495e", "#e55039", "#e67e22"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polyline 1.
	xp1 := []int{40, 40, 60, 80, 80, 60, 40}
	yp1 := []int{20, 40, 70, 40, 20, -10, 20}

	// Polyline 2.
	xp2 := []int{60, 20, 60}
	yp2 := []int{-50, 30, 110}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1, "fill:"+c3)
			canvas.Lines(xp2, yp2, 15, "fill:"+c2)
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 80 {
		for x := -120; x < width+200; x += 80 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit")
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x+40, y, "#unit")
			}

		}
		ypositioncounter++
	}
	return nil
}
