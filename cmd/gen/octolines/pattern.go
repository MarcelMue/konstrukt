package octolines

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "octolines",
	Description: "Draws a pattern inspired by Sophie Adams-Fosters 'octolines'.",
	Colors:      []string{"#1abc9c", "#b8e994", "#ecf0f1"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Octagon line.
	xp1 := []int{20, 40, 60, 60, 40, 20, 0, 0, 20, 30}
	yp1 := []int{0, 0, 20, 40, 60, 60, 40, 20, 0, 0}

	// Cross line1.
	xp2 := []int{60, 100}
	yp2 := []int{60, 100}

	// Cross line 2.
	xp3 := []int{60, 100}
	yp3 := []int{100, 60}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Lines(xp1, yp1, 5, "fill:"+c2)
			canvas.Lines(xp2, yp2, 5, "fill:"+c3)
			canvas.Lines(xp3, yp3, 5, "fill:"+c3)
		})
	})

	for y := -80; y < height+200; y += 100 {
		for x := -80; x < width+200; x += 100 {
			canvas.Use(x, y, "#unit")
		}
	}
	return nil
}
