package janein

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "janein",
	Description: "Draws a rough interpretation of Wolfgang Bosses 'JA-NEIN'.",
	Attribution: "Wolfgang Bosses",
	Colors:      []string{"#ffffff", "#000000"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2 := opts.Colors[0], opts.Colors[1]

	canvas.Rect(0, 0, width, height, "fill:"+c1)
	xp1 := []int{0, 0, 60, 60, 40, 40}
	yp1 := []int{0, 20, 20, -20, -20, 0}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Polygon(xp1, yp1)
		})
	})

	for x := -40; x < width+80; x += 80 {
		xpositioncounter := 0
		for y := -40; y < height+20; y += 20 {
			if xpositioncounter%4 == 1 {
				canvas.Use(x+20, y, "#unit", "fill:"+c2)
			}
			if xpositioncounter%4 == 3 {
				canvas.Use(x+60, y, "#unit", "fill:"+c2)
			}
			xpositioncounter++
		}
	}

	return nil
}
