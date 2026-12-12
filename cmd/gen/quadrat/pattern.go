package quadrat

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "quadrat",
	Description: "Draws a rough interpretation of Horst Bartnigs '8 blaue und 8 schwarze Quadrate'.",
	Colors:      []string{"#00a8ff", "#000000"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	// Triangle 1.
	xt1 := []int{0, 25, 0}
	yt1 := []int{50, 50, 25}

	// Triangle 2.
	xt2 := []int{50, 25, 50}
	yt2 := []int{50, 25, 25}

	// Triangle 3.
	xt3 := []int{25, 25, 0}
	yt3 := []int{25, 0, 0}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xt1, yt1)
			canvas.Polygon(xt2, yt2)
			canvas.Polygon(xt3, yt3)
		})
		canvas.Gid("square", func() {
			canvas.Rect(0, 0, 50, 50)
		})
	})

	ypositioncounter := 0
	for x := 0; x < width; x += 50 {
		xpositioncounter := 0
		for y := 0; y < height; y += 50 {
			if (ypositioncounter%2 == 0 && xpositioncounter%2 == 0) ||
				ypositioncounter%2 != 0 && xpositioncounter%2 != 0 {
				canvas.Use(x, y, "#square", "fill: "+c2)
				canvas.Use(x, y, "#unit", "fill:"+c1)
			}
			if ypositioncounter%2 != 0 && xpositioncounter%2 == 0 ||
				ypositioncounter%2 == 0 && xpositioncounter%2 != 0 {
				canvas.Use(x, y, "#square", "fill: "+c1)
				canvas.Use(x, y, "#unit", "fill:"+c2)
			}
			xpositioncounter++
		}
		ypositioncounter++
	}
	return nil
}
