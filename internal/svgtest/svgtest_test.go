package svgtest

import (
	"strings"
	"testing"
)

func TestCheckPolygons(t *testing.T) {
	testCases := []struct {
		name    string
		svg     string
		wantErr bool
	}{
		{
			name: "polygons and rectangular polygons",
			svg:  `<svg><rect width="10" height="10"/><polygon points="0,0 1,0 1,1"/></svg>`,
		},
		{
			name:    "open polyline",
			svg:     `<svg><polyline points="0,0 1,0 1,1"/></svg>`,
			wantErr: true,
		},
		{
			name:    "circle",
			svg:     `<svg><circle cx="1" cy="1" r="1"/></svg>`,
			wantErr: true,
		},
		{
			name:    "malformed XML",
			svg:     `<svg><polygon></svg>`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckPolygons(strings.NewReader(tc.svg))
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error=%t, got %v", tc.wantErr, err)
			}
		})
	}
}
