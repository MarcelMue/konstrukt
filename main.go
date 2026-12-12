package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/marcelmue/konstrukt/cmd"
)

func main() {
	err := mainE(context.Background())
	if err != nil {
		panic(fmt.Sprintf("%#v\n", err))
	}
}

func mainE(ctx context.Context) error {
	var err error

	var rootCommand *cobra.Command
	{
		c := cmd.Config{}

		rootCommand, err = cmd.New(c)
		if err != nil {
			return err
		}
	}

	err = rootCommand.Execute()
	if err != nil {
		return err
	}

	return nil
}
