package interruptions

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "interruptions",
	Description: "Draws a rough interpretation of Horst Bartnigs '72 Unterbrechungen'.",
	Colors:      []string{"#e55039", "#0a3d62", "#55efc4"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	canvas.Def(func() {
		canvas.Gid("bar", func() {
			canvas.Rect(0, 0, 5, 150)
		})
	})

	// Rectangle size offsets in each column.
	ypos := []int{0, -80, -75, -5, -145, -100, -50, -10, -130, -120, -20}
	// Repeating color sequence.
	ycol := []string{c1, c1, c2, c3, c3, c2, c2, c1, c3, c3, c2, c1, c2}

	ypositioncounter := 0
	for x := 5; x < width; x += 15 {
		xpositioncounter := 0
		for y := ypos[ypositioncounter%len(ypos)]; y < height; y += 160 {
			canvas.Use(x, y, "#bar", "fill: "+ycol[(xpositioncounter+ypositioncounter)%len(ycol)])
			xpositioncounter++
		}
		ypositioncounter++
	}
	return nil
}
