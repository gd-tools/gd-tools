package freemailer

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createFreemailerDescribe = `Exclude a freemailer from domain-wide sender allowlisting

TODO write something about the concept with --domain-offset ...`

func CreateFreemailerCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "freemailer <domain>",
		Short: "Exclude a freemailer from domain-wide sender allowlisting",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return createFreemailerRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func createFreemailerRun(name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if err := resource.ValidateSenderDomain(&name); err != nil {
		return err
	}

	if slices.Contains(org.Freemailers, name) {
		return fmt.Errorf("freemailer %q already exists", name)
	}

	org.Freemailers = append(org.Freemailers, name)
	org.SortFreemailers()

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("freemailer %q has been created", name))

	return nil
}
