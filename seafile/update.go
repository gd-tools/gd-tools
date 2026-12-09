package seafile

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateSeafileDescribe = `Update the configuration of a Seafile instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <fqdn>",
		Short: "Update a Seafile instance",
		Long:  updateSeafileDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateSeafileRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	languageFlag.StringAdd(cmd, "")
	regionFlag.StringAdd(cmd, "")
	providerFlag.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}

	return cmd
}

func updateSeafileRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	sea, _, err := org.FindSeafile(fqdn)
	if err != nil {
		return err
	}

	updated := *sea
	var updateErr error
	changed := false
	ui.Reset()

	languageFlag.StringUpdate(cmd, &updated.Language, &changed, &updateErr)
	regionFlag.StringUpdate(cmd, &updated.Region, &changed, &updateErr)
	providerFlag.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)
	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("Seafile %q is not changed", sea.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating Seafile %q", sea.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	previous := *sea
	*sea = updated
	if err := org.SaveOrganization(); err != nil {
		*sea = previous
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been updated", sea.FQDN()))
	return nil
}
