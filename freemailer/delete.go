package freemailer

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteFreemailerDescribe = `Remove a freemailer from the organization

TODO write something ...`

func DeleteFreemailerCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "freemailer <domain>",
		Short: "Remove a freemailer",
		Long:  deleteFreemailerDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteFreemailerRun(args[0])
		},
		ValidArgsFunction: org.CompleteFreemailer,
	}

	return cmd
}

func deleteFreemailerRun(name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	_, pos, err := org.FindFreemailer(name)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no freemailer %q", name))
		return nil
	}

	org.Freemailers = slices.Delete(org.Freemailers, pos, pos+1)
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("freemailer %q has been deleted", name))

	return nil
}
