package woozoo

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "woozoo",
	Description: "Draws MarcelMues 'woozoo'.",
	Colors:      []string{"#3c6382", "#b71540", "#2c3e50"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	// Polyline 1.
	xp1 := []int{0, 0, 103}
	yp1 := []int{0, 100, 100}
	// Polyline 2.
	xp2 := []int{10, 10, 113}
	yp2 := []int{-10, 90, 90}
	// Polyline 3.
	xp3 := []int{20, 20, 123}
	yp3 := []int{-20, 80, 80}
	// Polyline 4.
	xp4 := []int{30, 30, 133}
	yp4 := []int{-30, 70, 70}
	// Polyline 5.
	xp5 := []int{40, 40, 143}
	yp5 := []int{-40, 60, 60}

	canvas.Def(func() {
		canvas.Gid("unit", func() {
			canvas.Lines(xp1, yp1, 6)
			canvas.Lines(xp2, yp2, 6)
			canvas.Lines(xp3, yp3, 6)
			canvas.Lines(xp4, yp4, 6)
			canvas.Lines(xp5, yp5, 6)
		})

		canvas.Gid("runit", func() {
			canvas.ScaleXY(-1, -1, func() {
				canvas.Use(0, 0, "#unit")
			})
		})
	})

	ypositioncounter := 0
	for y := -100; y < height+200; y += 100 {
		xpositioncounter := 0
		for x := -120; x < width+200; x += 100 {
			if xpositioncounter%2 == 0 && ypositioncounter%2 == 1 {
				canvas.Use(x+90, y+10, "#runit", "fill:"+c3)
			}
			xpositioncounter++
		}
		ypositioncounter++
	}

	ypositioncounter = 0
	for y := -100; y < height+200; y += 100 {
		xpositioncounter := 0
		for x := -120; x < width+200; x += 100 {
			if xpositioncounter%2 == 0 && ypositioncounter%2 == 0 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
			}
			if xpositioncounter%2 == 1 && ypositioncounter%2 == 0 {
				canvas.Use(x+90, y+10, "#runit", "fill:"+c3)
			}
			if xpositioncounter%2 == 1 && ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#unit", "fill:"+c2)
			}
			xpositioncounter++
		}
		ypositioncounter++
	}
	return nil
}
