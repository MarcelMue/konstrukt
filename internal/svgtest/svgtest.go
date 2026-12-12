package svgtest

import (
	"encoding/xml"
	"flag"
	"fmt"
	"io"
)

var update = flag.Bool("update", false, "update golden SVG samples")

// CheckPolygons returns an error for malformed XML or non-polygon primitives.
// Rectangles are accepted because they are rectangular polygons.
func CheckPolygons(r io.Reader) error {
	decoder := xml.NewDecoder(r)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("parse SVG: %w", err)
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		switch start.Name.Local {
		case "circle", "ellipse", "line", "path", "polyline":
			return fmt.Errorf("forbidden <%s> element", start.Name.Local)
		}
	}
}
