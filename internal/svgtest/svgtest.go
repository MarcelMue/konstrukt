package svgtest

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "update golden SVG samples")

// AssertFile compares a generated SVG with its checked-in sample. When the
// update flag is set, it refreshes the sample before comparing it.
func AssertFile(t *testing.T, generatedFilename, goldenFilename string) {
	t.Helper()

	generated, err := os.ReadFile(generatedFilename)
	if err != nil {
		t.Fatalf("read generated SVG: %v", err)
	}

	if *update {
		if err := os.WriteFile(goldenFilename, generated, 0o644); err != nil {
			t.Fatalf("update golden SVG: %v", err)
		}
	}

	golden, err := os.ReadFile(goldenFilename)
	if err != nil {
		t.Fatalf("read golden SVG: %v", err)
	}

	if !bytes.Equal(generated, golden) {
		t.Errorf("generated SVG does not match %q; run `make samples` to refresh samples", goldenFilename)
	}
}

// AssertPolygons checks that an SVG contains no open or curved drawing
// primitives. Rectangles are accepted because they are rectangular polygons.
func AssertPolygons(t *testing.T, filename string) {
	t.Helper()

	f, err := os.Open(filename)
	if err != nil {
		t.Fatalf("open generated SVG: %v", err)
	}
	defer f.Close()

	if err := CheckPolygons(f); err != nil {
		t.Errorf("%q violates the polygon-only rule: %v", filename, err)
	}
}

// CheckPolygons returns an error for malformed XML or non-polygon primitives.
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
