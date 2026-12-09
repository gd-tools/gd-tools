package seafile

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteSeafileDescribe = `Remove a Seafile instance from the local organization configuration.

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.`

// DeleteSeafileCommand provides the 'delete seafile' command.
func DeleteSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <fqdn>",
		Short: "Delete a Seafile instance",
		Long:  deleteSeafileDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteSeafileRun(args[0])
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteSeafileRun deletes an existing seafile from the repository.
func deleteSeafileRun(fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if err := resource.ValidateDomainName(&fqdn); err != nil {
		return err
	}
	sea, pos, err := org.FindSeafile(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no Seafile %q", fqdn))
		return nil
	}

	if len(sea.Grants)+len(sea.Groups)+len(sea.Users)+len(sea.Libraries) > 0 {
		return fmt.Errorf("remove the configured resources for Seafile %q first", fqdn)
	}
	if err := org.SaveSeafiles(slices.Delete(slices.Clone(org.Seafiles), pos, pos+1)); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been deleted", fqdn))

	return nil
}
