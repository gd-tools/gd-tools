package login

import (
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

const loginDescribe = `Open an interactive SSH session as root on the given server.

The connection uses the organization's deployment key and the selected server's SSH port.`

var (
	dialSSH   = transport.DialSSH
	openShell = transport.OpenShell
)

func LoginCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "login <fqdn>",
		Short: "Login to the given server as root",
		Long:  loginDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return loginRun(cmd, args)
		},
		ValidArgsFunction: org.CompleteServers,
	}

	return cmd
}

func loginRun(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	srv, err := org.SelectServer(cmd, args)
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
