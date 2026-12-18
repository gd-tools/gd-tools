package main

import (
	"fmt"
	"io"
	"os"

	"github.com/gd-tools/gd-tools/agent"
	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/cobra"
)

const rootDescribe = `Run the gd-tools production services.

Install or run the deployment agent, or serve the mail self-service and
application overview web interfaces.`

func newRootCommand(lyt *layout.Layout, args []string, stderr io.Writer) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:               "gd-tools",
		Short:             "gd-tools production tools",
		Long:              rootDescribe,
		Version:           fmt.Sprintf("%s (%s)", foundation.GetVersion(), foundation.GetDate()),
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}

	rootCmd.SetOut(stderr)
	rootCmd.SetErr(stderr)
	rootCmd.SetArgs(args)

	rootCmd.AddCommand(agent.NewBootstrapCommand(lyt))
	rootCmd.AddCommand(agent.NewAgentCommand(lyt))
	rootCmd.AddCommand(agent.NewMailCommand(lyt))
	rootCmd.AddCommand(agent.NewAppsCommand(lyt))

	return rootCmd
}

func rootRun(lyt *layout.Layout, args []string, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("missing argv[0]")
	}

	rootCmd := newRootCommand(lyt, args[1:], stderr)
	return rootCmd.Execute()
}

func main() {
	lyt := layout.Prod()

	if err := rootRun(lyt, os.Args, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "gd-tools: %v\n", err)
		os.Exit(1)
	}
}
