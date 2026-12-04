package agent

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/cobra"
)

// NewMailCommand creates the mail subcommand.
const mailDescribe = `Serve the mail self-service web interface for the specified domain.

The service uses the deployed configuration.`

func NewMailCommand(lyt *layout.Layout) *cobra.Command {
	return &cobra.Command{
		Use:   "mail <domain>",
		Short: "Serve mail selfcare for one domain",
		Long:  mailDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunMail(lyt, cmd, args)
		},
	}
}

// RunMail starts the selfcare server for one domain.
func RunMail(lyt *layout.Layout, cmd *cobra.Command, args []string) error {
	ctx, stop := signal.NotifyContext(
		cmd.Context(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return ServeMail(ctx, lyt, args[0])
}
