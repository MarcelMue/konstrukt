package blockplay2

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "blockplay2",
	Description: "Draws a pattern inspired by Sophie Adams-Fosters 'blockplay2'.",
	Colors:      []string{"#2c3e50", "#eb2f06", "#f1c40f"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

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
			canvas.Polygon(xp1, yp1)
			canvas.Polygon(xp2, yp2)
			canvas.Polygon(xp3, yp3)
			canvas.Polygon(xp4, yp4)
			canvas.Polygon(xp5, yp5)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, -1, func() {
				canvas.Use(0, -45, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 155 {
		xpositioncounter := 0
		for x := -120; x < width+200; x += 120 {
			if xpositioncounter%2 == 0 && ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c3)
				canvas.Use(x, y, "#runit", "fill:"+c2)
			}
			if xpositioncounter%2 == 1 && ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c3)
			}
			if xpositioncounter%2 == 0 && ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
				canvas.Use(x, y, "#runit", "fill:"+c3)
			}
			if xpositioncounter%2 == 1 && ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#unit", "fill:"+c3)
				canvas.Use(x, y, "#runit", "fill:"+c2)
			}
			xpositioncounter++
		}
		ypositioncounter++
	}
	return nil
}
