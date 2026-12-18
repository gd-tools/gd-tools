package freemailer

import (
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showFreemailerDescribe = `TODO

TODO write something ...`

func ShowFreemailerCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "freemailer",
		Short: "List freemailers excluded from domain-wide sender allowlisting",
		Long:  showFreemailerDescribe,
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return showFreemailerRun()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func showFreemailerRun() error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(org.Freemailers) == 0 {
		ui.Println("there are no freemailers")
	}

	for _, name := range org.Freemailers {
		ui.Println(name)
	}

	return nil
}
