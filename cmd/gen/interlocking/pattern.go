package interlocking

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "interlocking",
	Description: "Draws a rough interpretation of Cami Dobrins 'Interlocking Abstract Pattern Background'.",
	Colors:      []string{"#f7f1e3", "#fed330", "#0fb9b1"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]
	width, height := opts.Width, opts.Height

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon
	xp := []int{0, 20, 100, 60, 40, 60}
	yp := []int{20, 0, 80, 120, 100, 80}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp, yp)
		})
		canvas.Gid("runit", func() {
			canvas.TranslateRotate(40, 160, 180, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -80; y < height+80; y += 80 {
		for x := -160; x < width+160; x += 160 {
			if ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c2)
			}
			if ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#unit", "fill:"+c3)
				canvas.Use(x, y, "#runit", "fill:"+c3)
			}
		}
		ypositioncounter++
	}

	return nil
}
