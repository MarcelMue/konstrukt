package qbert

import "github.com/marcelmue/konstrukt/pkg/pattern"

var Spec = pattern.Spec{
	Name:        "qbert",
	Description: "Draws a q-bert inspired pattern.",
	Colors:      []string{"#5040ef", "#304040", "#50af9f"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c1, c2, c3 := opts.Colors[0], opts.Colors[1], opts.Colors[2]

	patternWidth := 72
	patternHeight := 54

	patternWidthHalf := patternWidth / 2

	patternHeightThird := patternHeight / 3
	patternHeightFrac := int(float64(patternHeight) / 1.5)

	// Left Rhombus
	xpLeft := []int{0, 0, patternWidthHalf, patternWidthHalf}
	ypLeft := []int{patternHeightThird, patternHeight, patternHeightFrac, 0}
	canvas.Def(func() {
		canvas.Gid("left", func() {
			canvas.Polygon(xpLeft, ypLeft)
		})
	})

	// Right Rhombus
	xpRight := []int{0, 0, patternWidthHalf, patternWidthHalf}
	ypRight := []int{0, patternHeightFrac, patternHeight, patternHeightThird}
	canvas.Def(func() {
		canvas.Gid("right", func() {
			canvas.Polygon(xpRight, ypRight)
		})
	})

	canvas.Rect(0, 0, width, height, "fill:"+c1)

	for y := 0; y < height; y += patternHeight * 2 {
		for x := -patternWidthHalf; x < width; x += patternWidth {
			canvas.Use(x, y, "#left", "fill:"+c2)
			canvas.Use(x+patternWidthHalf, y, "#right", "fill:"+c3)
			canvas.Use(x+patternWidthHalf, y+patternHeight, "#left", "fill:"+c2)
			canvas.Use(x+patternWidth, y+patternHeight, "#right", "fill:"+c3)
		}
	}
	return nil
}
