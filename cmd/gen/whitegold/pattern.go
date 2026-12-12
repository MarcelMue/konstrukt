package whitegold

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "whitegold",
	Description: "Draws MarcelMues 'whitegold'.",
	Colors:      []string{"#130f40", "#ffd32a"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon.
	xp := []int{25, 10, 30, 10, 25, 55}
	yp := []int{0, 15, 45, 80, 90, 45}

	// Diamond 1.
	xd := []int{0, 11, 0}
	yd := []int{2, -7, -22}

	// Diamond 2.
	xq := []int{0, 11, 0}
	yq := []int{57, 48, 33}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp, yp)
			canvas.Polygon(xd, yd)
			canvas.Polygon(xq, yq)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, 1, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -112; y < height+200; y += 56 {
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
