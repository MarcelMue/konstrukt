package hex22

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "hex22",
	Description: "Draws a pattern by MarcelMue called 'hex22'.",
	Colors:      []string{"#fad390", "#0a3d62", "#3498db", "#3c6382"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3, c4 := opts.Colors[0], opts.Colors[1], opts.Colors[2], opts.Colors[3]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Triangle.
	xp1 := []int{0, 0, 35, 35}
	yp1 := []int{20, 100, 80, 0}
	// Mirrored Triangle.
	xp2 := []int{0, 0, -35, -35}
	yp2 := []int{20, 100, 80, 0}

	canvas.Def(func() {
		canvas.Gid("block", func() {
			canvas.Polygon(xp1, yp1)
		})
		canvas.Gid("mirrorblock", func() {
			canvas.Polygon(xp2, yp2)
		})

		canvas.Gid("full", func() {
			transx := -18
			transy := -70
			rotate := float64(60)

			// Build up actual structure.
			canvas.Use(0, 0, "#block", "fill:"+c3)
			canvas.Use(0, 0, "#mirrorblock", "fill:"+c2)
			canvas.RotateTranslate(transx, transy, rotate, func() {
				canvas.Use(0, 0, "#block", "fill:"+c4)
				canvas.Use(0, 0, "#mirrorblock", "fill:"+c3)
				canvas.RotateTranslate(transx, transy, rotate, func() {
					canvas.Use(0, 0, "#block", "fill:"+c2)
					canvas.Use(0, 0, "#mirrorblock", "fill:"+c4)
					canvas.RotateTranslate(transx, transy, rotate, func() {
						canvas.Use(0, 0, "#block", "fill:"+c3)
						canvas.Use(0, 0, "#mirrorblock", "fill:"+c2)
						canvas.RotateTranslate(transx, transy, rotate, func() {
							canvas.Use(0, 0, "#block", "fill:"+c4)
							canvas.Use(0, 0, "#mirrorblock", "fill:"+c3)
							canvas.RotateTranslate(transx, transy, rotate, func() {
								canvas.Use(0, 0, "#block", "fill:"+c2)
								canvas.Use(0, 0, "#mirrorblock", "fill:"+c4)
							})
						})
					})
				})
			})
		})

	})

	for y := -200; y < height+240; y += 243 {
		xpositioncounter := 0
		for x := -200; x < width+160; x += 210 {
			if xpositioncounter%2 == 0 {
				canvas.Use(x, y+121, "#full")
			} else {
				canvas.Use(x, y, "#full")
			}

			xpositioncounter++

		}
	}
	return nil
}
