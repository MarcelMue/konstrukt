package gen

import (
	"bytes"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/marcelmue/konstrukt/pkg/pattern"
)

func newCommand(spec pattern.Spec) *cobra.Command {
	opts := pattern.DefaultOptions(spec)
	var filename string

	cmd := &cobra.Command{
		Use:   spec.Name,
		Short: spec.Description,
		Long:  spec.Description,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := pattern.ResolveOptions(spec, opts)
			if err != nil {
				return err
			}

			if resolved.Randomize {
				for i, value := range resolved.Colors {
					fmt.Fprintf(cmd.OutOrStdout(), "Set Color%d:%s", i+1, value)
					if i < len(resolved.Colors)-1 {
						fmt.Fprint(cmd.OutOrStdout(), " ")
					}
				}
				fmt.Fprintln(cmd.OutOrStdout())
			}

			var output bytes.Buffer
			if err := pattern.Render(&output, spec, opts); err != nil {
				return err
			}
			return os.WriteFile(filename, output.Bytes(), 0o644)
		},
	}

	cmd.Flags().StringVar(&filename, "filename", spec.Name+".svg", "Name of the output file.")
	cmd.Flags().IntVar(&opts.Height, "height", opts.Height, "Height of the output file in pixels.")
	cmd.Flags().IntVar(&opts.Width, "width", opts.Width, "Width of the output file in pixels.")
	for i, value := range spec.Colors {
		name := fmt.Sprintf("color%d", i+1)
		cmd.Flags().StringVar(&opts.Colors[i], name, value, fmt.Sprintf("Color %d.", i+1))
	}
	cmd.Flags().BoolVar(&opts.Randomize, "randomize", false, "Randomize all colors in the pattern, ignore other color flags.")
	cmd.Flags().Int64Var(&opts.Seed, "seed", 0, "Seed used for reproducible random colors.")

	return cmd
}
