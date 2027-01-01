package main

import (
	"fmt"
	"io"
	"os"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/version"
	"github.com/spf13/cobra"
)

const rootDescribe = `Run the gd-selfcare email selfcare user interface.

TODO explain what gd-selfcare does and how it is installed with Docker.`

func newRootCommand(lyt *layout.Layout, args []string, stderr io.Writer) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:               "gd-selfcare",
		Short:             "gd-selfcare email selfcare user interface",
		Long:              rootDescribe,
		Version:           fmt.Sprintf("%s (%s)", version.GetVersion(), version.GetDate()),
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}

	rootCmd.SetOut(stderr)
	rootCmd.SetErr(stderr)
	rootCmd.SetArgs(args)

	// TODO start the API

	// TODO fire up the web server

	return rootCmd
}

func rootRun(lyt *layout.Layout, args []string, stderr io.Writer) error {
	rootCmd := newRootCommand(lyt, args[1:], stderr)
	return rootCmd.Execute()
}

func main() {
	lyt := layout.Prod()

	if err := rootRun(lyt, os.Args, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "gd-selfcare: %v\n", err)
		os.Exit(1)
	}
}
