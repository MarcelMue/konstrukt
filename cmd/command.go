package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/marcelmue/konstrukt/cmd/gen"
	"github.com/marcelmue/konstrukt/cmd/scaffold"
	"github.com/marcelmue/konstrukt/pkg/project"
)

type Config struct {
	Stderr io.Writer
	Stdout io.Writer

	BinaryName string
}

func New(config Config) (*cobra.Command, error) {
	if config.Stderr == nil {
		config.Stderr = os.Stderr
	}
	if config.Stdout == nil {
		config.Stdout = os.Stdout
	}

	var err error

	var genCmd *cobra.Command
	{
		c := gen.Config{
			Stderr: config.Stderr,
			Stdout: config.Stdout,
		}

		genCmd, err = gen.New(c)
		if err != nil {
			return nil, err
		}
	}

	var scaffoldCmd *cobra.Command
	{
		c := scaffold.Config{
			Stderr: config.Stderr,
			Stdout: config.Stdout,
		}

		scaffoldCmd, err = scaffold.New(c)
		if err != nil {
			return nil, err
		}
	}

	f := &flag{}

	r := &runner{
		flag:   f,
		stderr: config.Stderr,
		stdout: config.Stdout,
	}

	c := &cobra.Command{
		Use:          project.Name(),
		Short:        project.Description(),
		Long:         project.Description(),
		RunE:         r.Run,
		SilenceUsage: true,
	}

	f.Init(c)

	c.AddCommand(genCmd)
	c.AddCommand(scaffoldCmd)

	return c, nil
}
