package login

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

const loginDescribe = `Open an interactive SSH session as root on the current server.

Select the server with 'gdt show server <fqdn>'.
The connection uses the organization's deployment key and the selected server's SSH port.`

var (
	dialSSH   = transport.DialSSH
	openShell = transport.OpenShell
)

func LoginCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Login to the current server as root",
		Long:  loginDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return loginRun()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

// TODO allow gdt login <server>

func loginRun() error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	srv, _, err := org.FindServer(org.CurrentFQDN)
	if err != nil {
		return err
	}

	client, err := dialSSH(srv.FQDN(), srv.SSHPort, []byte(org.DeployPrivate))
	if err != nil {
		return err
	}
	defer client.Close()

	if err := openShell(client); err != nil {
		return err
	}

	return nil
}
