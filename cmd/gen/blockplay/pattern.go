package blockplay

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "blockplay",
	Description: "Draws a pattern inspired by Sophie Adams-Fosters 'blockplay'.",
	Colors:      []string{"#ecf0f1", "#4a69bd"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Triangle 1.
	xp1 := []int{0, 0, 50}
	yp1 := []int{50, 100, 100}
	// Rectangle 1.
	xp2 := []int{0, 0, 25, 25}
	yp2 := []int{45, 25, 50, 70}
	// Rectangle 2.
	xp3 := []int{0, 0, 25, 25}
	yp3 := []int{20, 0, 25, 45}
	// Triangle 2.
	xp4 := []int{29, 29, 50}
	yp4 := []int{52, 72, 72}
	// Triangle 3.
	xp5 := []int{29, 29, 50}
	yp5 := []int{27, 47, 47}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1, "fill:"+c2)
			canvas.Polygon(xp2, yp2, "fill:"+c2)
			canvas.Polygon(xp3, yp3, "fill:"+c2)
			canvas.Polygon(xp4, yp4, "fill:"+c2)
			canvas.Polygon(xp5, yp5, "fill:"+c2)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(1, -1, func() {
				canvas.Use(0, 10, "#unit")
			})
		})
		canvas.Gid("r2unit", func() {
			canvas.ScaleXY(-1, 1, func() {
				canvas.Use(10, 0, "#unit")
			})
		})
		canvas.Gid("r3unit", func() {
			canvas.ScaleXY(-1, 1, func() {
				canvas.Use(10, 0, "#runit")
			})

		})
	})

	for y := -220; y < height+200; y += 220 {
		for x := -140; x < width+200; x += 140 {

			canvas.Use(x, y, "#unit")
			canvas.Use(x, y, "#runit")
			canvas.Use(x, y, "#r2unit")
			canvas.Use(x, y, "#r3unit")
		}
	}
	return nil
}
