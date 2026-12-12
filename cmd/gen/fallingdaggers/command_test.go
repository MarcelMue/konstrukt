package fallingdaggers

import (
	"fmt"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/marcelmue/konstrukt/internal/svgtest"
)

func Test_command(t *testing.T) {
	testCases := []struct {
		name     string
		c1       string
		c2       string
		filename string
		height   int
		width    int
	}{
		{
			name:     "case 0: default pattern",
			filename: "fallingdaggers",
		},
		{
			name:     "case 1: in color pattern",
			filename: "fallingdaggers-in",
			c1:       "#e55039",
			c2:       "#f39c12",
		},
		{
			name:     "case 2: banner resize",
			filename: "fallingdaggers-wide",
			width:    2000,
			height:   400,
		},
	}

	for i, tc := range testCases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Log(tc.name)

			c := Config{}

			testCommand, err := New(c)
			if err != nil {
				t.Fatal("expected", nil, "got", err)
			}

			outputFilename := filepath.Join(t.TempDir(), tc.filename+".svg")
			args := []string{"--filename", outputFilename}
			if tc.c1 != "" {
				args = append(args, []string{"--color1", tc.c1}...)
			}
			if tc.c2 != "" {
				args = append(args, []string{"--color2", tc.c2}...)
			}
			if tc.height != 0 {
				args = append(args, []string{"--height", strconv.Itoa(tc.height)}...)
			}
			if tc.width != 0 {
				args = append(args, []string{"--width", strconv.Itoa(tc.width)}...)
			}

			testCommand.SetArgs(args)

			err = testCommand.Execute()
			if err != nil {
				t.Fatal("expected", nil, "got", err)
			}

			svgtest.AssertFile(t, outputFilename, fmt.Sprintf("../../../samples/%s.svg", tc.filename))
		})
	}
}
