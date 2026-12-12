package nolock

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "nolock",
	Description: "Draws MarcelMues 'nolock'.",
	Colors:      []string{"#1abc9c", "#34495e", "#e74c3c"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp1 := []int{0, 10, 50, 30, 20, 30}
	yp1 := []int{10, 0, 40, 60, 50, 40}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1)
		})
		canvas.Gid("runit", func() {
			canvas.TranslateRotate(30, 90, 180, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 50 {
		for x := -120; x < width+200; x += 100 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c2)
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x+50, y, "#unit", "fill:"+c3)
				canvas.Use(x+50, y, "#runit", "fill:"+c3)
			}
		}
		ypositioncounter++
	}
	return nil
}
