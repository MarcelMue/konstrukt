package fiftyfive

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "fiftyfive",
	Description: "Draws a rough interpretation of Julia Breunigs 'Bild Nr. 55'.",
	Colors:      []string{"#ff3838", "#000000", "#ffffff"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]
	width, height := opts.Width, opts.Height

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polygon
	xp := []int{0, 80, 100, 80, 80}
	yp := []int{80, 100, 80, 0, 80}
	// Triangle
	xt := []int{0, 80, 80}
	yt := []int{80, 80, 0}

	canvas.Def(func() {
		canvas.Gid("unit1", func() {
			canvas.Polygon(xp, yp)
		})
		canvas.Gid("unit2", func() {
			canvas.Polygon(xt, yt)
		})
	})

	for x := 0; x < width; x += 100 {
		for y := 0; y < height; y += 100 {
			canvas.Use(x, y, "#unit1", "fill:"+c2)
			canvas.Use(x, y, "#unit2", "fill:"+c3)
		}
	}
	return nil
}
