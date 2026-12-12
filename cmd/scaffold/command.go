package scaffold

import (
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/marcelmue/konstrukt/cmd/scaffold/pattern"
)

const (
	name        = "scaffold"
	description = "Scaffold files."
)

type Config struct {
	Stderr io.Writer
	Stdout io.Writer
}

func New(config Config) (*cobra.Command, error) {
	if config.Stderr == nil {
		config.Stderr = os.Stderr
	}
	if config.Stdout == nil {
		config.Stdout = os.Stdout
	}

	var err error

	var patternCmd *cobra.Command
	{
		c := pattern.Config{
			Stderr: config.Stderr,
			Stdout: config.Stdout,
		}

		patternCmd, err = pattern.New(c)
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
		Use:   name,
		Short: description,
		Long:  description,
		RunE:  r.Run,
	}

	f.Init(c)

	c.AddCommand(patternCmd)

	return c, nil
}
