package pattern

import (
	"math"
	"strings"

	svg "github.com/marcelmue/svgo"
)

// Canvas exposes only the polygon-based drawing operations supported by the
// project. It also namespaces reusable IDs so multiple inline SVGs can coexist.
type Canvas struct {
	svg    *svg.SVG
	prefix string
}

func newCanvas(w *errorWriter, prefix string) *Canvas {
	return &Canvas{svg: svg.New(w), prefix: prefix + "-"}
}

func (c *Canvas) Startview(w, h, minx, miny, vw, vh int) {
	c.svg.Startview(w, h, minx, miny, vw, vh)
}

func (c *Canvas) End() { c.svg.End() }

func (c *Canvas) Title(value string) { c.svg.Title(value) }

func (c *Canvas) Desc(value string) { c.svg.Desc(value) }

func (c *Canvas) Def(f func()) { c.svg.Def(f) }

func (c *Canvas) Gid(id string, f func()) { c.svg.Gid(c.prefix+id, f) }

func (c *Canvas) Gstyle(style string, f func()) { c.svg.Gstyle(style, f) }

func (c *Canvas) Use(x, y int, link string, style ...string) {
	if strings.HasPrefix(link, "#") {
		link = "#" + c.prefix + strings.TrimPrefix(link, "#")
	}
	c.svg.Use(x, y, link, style...)
}

func (c *Canvas) Polygon(x, y []int, style ...string) { c.svg.Polygon(x, y, style...) }

func (c *Canvas) Polygonf64(x, y []float64, style ...string) {
	c.svg.Polygonf64(x, y, style...)
}

// Rect draws a rectangle, which is a rectangular polygon.
func (c *Canvas) Rect(x, y, width, height int, style ...string) {
	c.svg.Rect(x, y, width, height, style...)
}

func (c *Canvas) Rotate(angle float64, f func()) { c.svg.Rotate(angle, f) }

func (c *Canvas) RotateTranslate(x, y int, angle float64, f func()) {
	c.svg.RotateTranslate(x, y, angle, f)
}

func (c *Canvas) TranslateRotate(x, y int, angle float64, f func()) {
	c.svg.TranslateRotate(x, y, angle, f)
}

func (c *Canvas) Translatef64(x, y float64, f func()) { c.svg.Translatef64(x, y, f) }

func (c *Canvas) ScaleXY(x, y float64, f func()) { c.svg.ScaleXY(x, y, f) }

// Lines renders open line segments as filled polygons instead of SVG
// polylines. Interior joints are filled with square polygons.
func (c *Canvas) Lines(x, y []int, width int, style ...string) {
	if len(x) != len(y) || len(x) < 2 || width <= 0 {
		return
	}

	for i := 0; i < len(x)-1; i++ {
		x1, y1 := float64(x[i]), float64(y[i])
		x2, y2 := float64(x[i+1]), float64(y[i+1])
		dx, dy := x2-x1, y2-y1
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}

		nx := -dy / length * float64(width) / 2
		ny := dx / length * float64(width) / 2
		c.Polygonf64(
			[]float64{x1 + nx, x1 - nx, x2 - nx, x2 + nx},
			[]float64{y1 + ny, y1 - ny, y2 - ny, y2 + ny},
			style...,
		)
	}

	half := float64(width) / 2
	for i := 1; i < len(x)-1; i++ {
		x0, y0 := float64(x[i]), float64(y[i])
		c.Polygonf64(
			[]float64{x0 - half, x0 - half, x0 + half, x0 + half},
			[]float64{y0 - half, y0 + half, y0 + half, y0 - half},
			style...,
		)
	}
}
