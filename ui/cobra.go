package ui

import (
	"fmt"

	"github.com/spf13/cobra"
)

const (
	FlagDry     = "dry"
	FlagQuiet   = "quiet"
	FlagSilent  = "silent"
	FlagVerbose = "verbose"
	FlagVisible = "visible"
)

// AddUserInterfaceFlags adds the persistent user-interface flags to cmd.
func AddUserInterfaceFlags(cmd *cobra.Command) {
	if cmd == nil {
		panic("missing command in AddFlags()")
	}

	flags := cmd.PersistentFlags()

	flags.Bool(
		FlagDry,
		false,
		"show execution steps instead of running them",
	)

	flags.BoolP(
		FlagQuiet, "q",
		false,
		"display only new or updated values",
	)

	flags.Bool(
		FlagSilent,
		false,
		"display only error messages",
	)

	flags.Bool(
		FlagVerbose,
		false,
		"display extended information",
	)

	flags.Bool(
		FlagVisible,
		false,
		"display secret values in plain text",
	)
}

// Configure initializes the default UI from the parsed Cobra flags.
//
// Configure should be called by the root command's PersistentPreRunE hook.
func Configure(cmd *cobra.Command) error {
	if cmd == nil {
		return fmt.Errorf("missing command in Configure()")
	}

	dry, err := getBool(cmd, FlagDry)
	if err != nil {
		return err
	}

	quiet, err := getBool(cmd, FlagQuiet)
	if err != nil {
		return err
	}

	silent, err := getBool(cmd, FlagSilent)
	if err != nil {
		return err
	}

	verbose, err := getBool(cmd, FlagVerbose)
	if err != nil {
		return err
	}

	visible, err := getBool(cmd, FlagVisible)
	if err != nil {
		return err
	}

	next := New(
		cmd.OutOrStdout(),
		cmd.ErrOrStderr(),
	)

	next.dry = dry
	next.quiet = quiet
	next.silent = silent
	next.verbose = verbose
	next.visible = visible

	Default = next

	return nil
}

func getBool(cmd *cobra.Command, name string) (bool, error) {
	value, err := cmd.Flags().GetBool(name)
	if err != nil {
		return false, fmt.Errorf("read --%s: %w", name, err)
	}

	return value, nil
}
