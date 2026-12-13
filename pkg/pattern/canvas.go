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

// Lines renders an open line as one filled polygon with mitered joints,
// matching SVG's default stroke geometry without emitting a polyline.
func (c *Canvas) Lines(x, y []int, width int, style ...string) {
	if len(x) != len(y) || len(x) < 2 || width <= 0 {
		return
	}

	points := make([]linePoint, 0, len(x))
	for i := range x {
		point := linePoint{float64(x[i]), float64(y[i])}
		if len(points) == 0 || points[len(points)-1] != point {
			points = append(points, point)
		}
	}
	if len(points) < 2 {
		return
	}

	half := float64(width) / 2
	left := make([]linePoint, len(points))
	right := make([]linePoint, len(points))
	for i, current := range points {
		switch i {
		case 0:
			normal := unitNormal(points[0], points[1])
			left[i] = current.offset(normal, half)
			right[i] = current.offset(normal, -half)
		case len(points) - 1:
			normal := unitNormal(points[i-1], points[i])
			left[i] = current.offset(normal, half)
			right[i] = current.offset(normal, -half)
		default:
			left[i] = miterJoin(points[i-1], current, points[i+1], half)
			right[i] = miterJoin(points[i-1], current, points[i+1], -half)
		}
	}

	xs := make([]float64, 0, len(points)*2)
	ys := make([]float64, 0, len(points)*2)
	for _, point := range left {
		xs, ys = append(xs, point.x), append(ys, point.y)
	}
	for i := len(right) - 1; i >= 0; i-- {
		xs, ys = append(xs, right[i].x), append(ys, right[i].y)
	}
	c.Polygonf64(xs, ys, style...)
}

type linePoint struct {
	x float64
	y float64
}

func (p linePoint) offset(normal linePoint, distance float64) linePoint {
	// Separate products from addition to prevent ARM64 FMA instructions from
	// changing serialized coordinates across architectures.
	x := float64(normal.x * distance)
	y := float64(normal.y * distance)
	return linePoint{p.x + x, p.y + y}
}

func unitNormal(start, end linePoint) linePoint {
	dx, dy := end.x-start.x, end.y-start.y
	length := math.Hypot(dx, dy)
	return linePoint{-dy / length, dx / length}
}

func miterJoin(previous, current, next linePoint, distance float64) linePoint {
	previousNormal := unitNormal(previous, current)
	nextNormal := unitNormal(current, next)
	p := current.offset(previousNormal, distance)
	q := current.offset(nextNormal, distance)
	d := linePoint{current.x - previous.x, current.y - previous.y}
	e := linePoint{next.x - current.x, next.y - current.y}
	dxey := float64(d.x * e.y)
	dyex := float64(d.y * e.x)
	denominator := dxey - dyex
	if math.Abs(denominator) < 1e-9 {
		return current.offset(linePoint{
			(previousNormal.x + nextNormal.x) / 2,
			(previousNormal.y + nextNormal.y) / 2,
		}, distance)
	}

	qx, qy := q.x-p.x, q.y-p.y
	numeratorX := float64(qx * e.y)
	numeratorY := float64(qy * e.x)
	t := (numeratorX - numeratorY) / denominator
	x := float64(t * d.x)
	y := float64(t * d.y)
	return linePoint{p.x + x, p.y + y}
}
