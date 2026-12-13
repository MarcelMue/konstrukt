package shining

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "shining",
	Description: "Draws a carpet design by David Nightingale Hicks. Known in popular culture as the carpet featured in the movie 'The Shining'.",
	Colors:      []string{"rgb(153,29,40)", "rgb(227,78,25)", "rgb(65,52,44)"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	xp := []int{50, 70, 70, 50, 30, 30}
	yp := []int{40, 50, 75, 85, 75, 50}
	xl := []int{0, 0, 50, 100, 100}
	yl := []int{100, 40, 10, 40, 100}
	width, height := opts.Width, opts.Height

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Lines(xl, yl, 12, "fill:"+opts.Colors[2])
			canvas.Polygon(xp, yp, "stroke:"+opts.Colors[2]+";stroke-width:12")
		})
		canvas.Gid("runit", func() {
			canvas.TranslateRotate(150, 180, 180, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	canvas.Rect(0, 0, width, height, "fill:"+opts.Colors[1])
	canvas.Gstyle("fill:"+opts.Colors[0], func() {
		for y := -163; y < height; y += 130 {
			for x := -50; x < width; x += 100 {
				canvas.Use(x, y, "#unit")
				canvas.Use(x, y, "#runit")
			}
		}
	})

	return nil
}
