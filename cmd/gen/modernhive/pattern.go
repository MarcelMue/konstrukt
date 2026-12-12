package modernhive

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "modernhive",
	Description: "Draws a rough interpretation of Emma Methods 'modern hive'.",
	Colors:      []string{"#00a8ff", "#ffffff"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polyline.
	xpl := []int{20, 0, -20, -20, 0, 20}
	ypl := []int{15, 0, 15, 60, 75, 60}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Lines(xpl, ypl, 10, "fill:"+c2)
		})
		canvas.Gid("runit", func() {
			canvas.TranslateRotate(0, 100, 180, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	offset := 500
	ypositioncounter := 0
	for x := 0; x < width+offset; x += 60 {
		xpositioncounter := 0
		for y := -offset; y < height; y += 81 {
			xfinal := x - (xpositioncounter * 25)
			yfinal := y + (ypositioncounter * 20)

			canvas.Use(xfinal, yfinal, "#unit")
			canvas.Use(xfinal, yfinal, "#runit")

			xpositioncounter++
		}
		ypositioncounter++
	}
	return nil
}
