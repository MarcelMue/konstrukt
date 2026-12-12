package gen

import (
	"github.com/spf13/cobra"

	"github.com/marcelmue/konstrukt/cmd/gen/blockplay"
	"github.com/marcelmue/konstrukt/cmd/gen/blockplay2"
	"github.com/marcelmue/konstrukt/cmd/gen/euphonic"
	"github.com/marcelmue/konstrukt/cmd/gen/fallingdaggers"
	"github.com/marcelmue/konstrukt/cmd/gen/fiftyfive"
	"github.com/marcelmue/konstrukt/cmd/gen/hex22"
	"github.com/marcelmue/konstrukt/cmd/gen/hourglass"
	"github.com/marcelmue/konstrukt/cmd/gen/interlocking"
	"github.com/marcelmue/konstrukt/cmd/gen/interruptions"
	"github.com/marcelmue/konstrukt/cmd/gen/janein"
	"github.com/marcelmue/konstrukt/cmd/gen/ladysweat"
	"github.com/marcelmue/konstrukt/cmd/gen/modernhive"
	"github.com/marcelmue/konstrukt/cmd/gen/nolock"
	"github.com/marcelmue/konstrukt/cmd/gen/octolines"
	"github.com/marcelmue/konstrukt/cmd/gen/pantheon"
	"github.com/marcelmue/konstrukt/cmd/gen/qbert"
	"github.com/marcelmue/konstrukt/cmd/gen/quadrat"
	"github.com/marcelmue/konstrukt/cmd/gen/riviera"
	"github.com/marcelmue/konstrukt/cmd/gen/shining"
	"github.com/marcelmue/konstrukt/cmd/gen/swiss16"
	"github.com/marcelmue/konstrukt/cmd/gen/triangles"
	"github.com/marcelmue/konstrukt/cmd/gen/waves"
	"github.com/marcelmue/konstrukt/cmd/gen/whitegold"
	"github.com/marcelmue/konstrukt/cmd/gen/whitegold2"
	"github.com/marcelmue/konstrukt/cmd/gen/woozoo"
	"github.com/marcelmue/konstrukt/pkg/pattern"
)

const (
	name        = "gen"
	description = "Generate files."
)

// Add new pattern specifications to this registry.
var specs = []pattern.Spec{
	shining.Spec,
	interruptions.Spec,
	quadrat.Spec,
	janein.Spec,
	fiftyfive.Spec,
	ladysweat.Spec,
	modernhive.Spec,
	swiss16.Spec,
	interlocking.Spec,
	whitegold.Spec,
	fallingdaggers.Spec,
	whitegold2.Spec,
	blockplay.Spec,
	blockplay2.Spec,
	octolines.Spec,
	qbert.Spec,
	hourglass.Spec,
	waves.Spec,
	riviera.Spec,
	nolock.Spec,
	pantheon.Spec,
	hex22.Spec,
	euphonic.Spec,
	woozoo.Spec,
	triangles.Spec,
}

func New() *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: description,
		Long:  description,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	for _, spec := range specs {
		cmd.AddCommand(newCommand(spec))
	}
	return cmd
}
