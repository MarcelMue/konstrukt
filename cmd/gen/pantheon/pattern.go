package pantheon

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "pantheon",
	Description: "Draws MarcelMues 'pantheon'.",
	Colors:      []string{"#ecf0f1", "#e67e22"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Square 1.
	xp1 := []int{0, 0, 50, 50}
	yp1 := []int{0, 50, 50, 0}

	// Square 2.
	xp2 := []int{5, 5, 45, 45}
	yp2 := []int{5, 45, 45, 5}

	// Square 3.
	xp3 := []int{10, 10, 40, 40}
	yp3 := []int{10, 40, 40, 10}

	// Square 4.
	xp4 := []int{15, 15, 45, 45}
	yp4 := []int{15, 45, 45, 15}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1, "fill:"+c2)
			canvas.Polygon(xp2, yp2, "fill:"+c1)
			canvas.Polygon(xp3, yp3, "fill:"+c2)
			canvas.Polygon(xp4, yp4, "fill:"+c1)
		})
	})

	for y := -50; y < height+200; y += 60 {
		for x := -50; x < width+200; x += 60 {
			canvas.Use(x, y, "#unit")
		}
	}
	return nil
}
