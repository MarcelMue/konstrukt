package hourglass

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "hourglass",
	Description: "Draws a pattern inspired by Sophie Adams-Fosters 'hourglass'.",
	Colors:      []string{"#0a3d62", "#78e08f", "#079992"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Triangle.
	xp1 := []int{10, 0, 0, 10, 50, 50}
	yp1 := []int{0, 0, 40, 50, 50, 40}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1)
		})
		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, -1, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 90 {
		for x := -100; x < width+(ypositioncounter*10)+110; x += 110 {
			canvas.Use(x-10-(ypositioncounter*10), y, "#unit", "fill:"+c2)
			canvas.Use(x-(ypositioncounter*10), y, "#runit", "fill:"+c3)
		}
		ypositioncounter++
	}
	return nil
}
