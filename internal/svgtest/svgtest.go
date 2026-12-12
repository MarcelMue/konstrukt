package svgtest

import (
	"bytes"
	"flag"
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
