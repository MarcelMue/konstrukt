package euphonic

import (
	"math"

	"github.com/marcelmue/konstrukt/pkg/pattern"
)

var Spec = pattern.Spec{
	Name:        "euphonic",
	Description: "Draws a pattern by MarcelMue called 'euphonic'.",
	Attribution: "MarcelMue",
	Colors:      []string{"#e67e22", "#f6b93b", "#e58e26", "#2c3e50", "#95a5a6", "#7f8c8d"},
	Draw:        draw,
}

func draw(canvas *pattern.Canvas, opts pattern.Options) error {
	width, height := opts.Width, opts.Height
	c := opts.Colors

	hexSide := float64(80)
	stripeWidth := float64(80 / 5)
	x0, y0 := float64(0), float64(0)
	x1, y1 := float64(0), hexSide
	x2, y2 := rotate(x0, y0, stripeWidth, 0, 30)
	x3, y3 := rotate(x1, y1, x1+stripeWidth, y1, 30)
	x5, y5 := rotate(x0, y0, 0, -hexSide, 60)
	x4, y4 := rotate(x5, y5, x5+stripeWidth, y5, 30)
	xp := []float64{x0, x1, x3, x2, x4, x5}
	yp := []float64{y0, y1, y3, y2, y4, y5}

	stripeGroup := func(colors []string, mirror bool) func() {
		return func() {
			drawStripes := func() {
				for i, value := range colors {
					canvas.Translatef64(float64(i)*x2, float64(i)*y2, func() {
						canvas.Polygonf64(xp, yp, "fill:"+value)
					})
				}
			}
			if mirror {
				canvas.Rotate(180, func() {
					canvas.Translatef64(-(x2 * 10), -(y2 * 10), drawStripes)
				})
				return
			}
			drawStripes()
		}
	}

	canvas.Def(func() {
		canvas.Gid("blockc1", stripeGroup([]string{c[0], c[1], c[2], c[1], c[0]}, false))
		canvas.Gid("blockc2", stripeGroup([]string{c[3], c[4], c[5], c[4], c[3]}, false))
		canvas.Gid("mirrorblockc1", stripeGroup([]string{c[2], c[1], c[0], c[1], c[2]}, true))
		canvas.Gid("mirrorblockc2", stripeGroup([]string{c[5], c[4], c[3], c[4], c[5]}, true))
		canvas.Gid("fullc1", func() {
			canvas.Use(0, 0, "#blockc1")
			canvas.Use(0, 0, "#mirrorblockc1")
		})
		canvas.Gid("fullc2", func() {
			canvas.Use(0, 0, "#blockc2")
			canvas.Use(0, 0, "#mirrorblockc2")
		})
	})

	ypositioncounter := 0
	for y := -200; y < height+200; y += 120 {
		for x := -200; x < width+200; x += 138 {
			if ypositioncounter%2 == 1 {
				canvas.Use(x, y, "#fullc1")
			} else {
				canvas.Use(x+69, y, "#fullc2")
			}
		}
		ypositioncounter++
	}

	return nil
}

func rotate(originx, originy, x, y, angle float64) (float64, float64) {
	radian := angle * (math.Pi / 180)
	s := math.Sin(radian)
	c := math.Cos(radian)

	x -= originx
	y -= originy

	xnew := x*c - y*s
	ynew := x*s + y*c

	return xnew + originx, ynew + originy
}
