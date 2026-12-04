package resource

import (
	"fmt"

	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

type BoolFlag struct {
	Name  string
	Field string
	Usage string
}

type IntFlag struct {
	Name  string
	Field string
	Usage string
	Valid func(name string, valuePtr *int) error
}

type StringFlag struct {
	Name  string
	Field string
	Usage string
	Hide  bool
	Must  bool
	Valid func(name string, valuePtr *string) error
}

/*
--- Bool
*/

func (flag BoolFlag) BoolAdd(cmd *cobra.Command, dflt bool) {
	requireCommand(cmd, "BoolAdd")
	cmd.Flags().Bool(flag.Name, dflt, flag.Usage)
}

func (flag BoolFlag) BoolChanged(cmd *cobra.Command) bool {
	return flagChanged(cmd, flag.Name, "BoolChanged")
}

func (flag BoolFlag) BoolGet(cmd *cobra.Command) bool {
	requireFlag(cmd, flag.Name, "BoolGet")

	value, err := cmd.Flags().GetBool(flag.Name)
	if err != nil {
		panic(err)
	}

	return value
}

func (flag BoolFlag) BoolCreate(cmd *cobra.Command, target *bool, errPtr *error) {
	if target == nil {
		panic("missing target for BoolFlag " + flag.Name)
	}
	if errPtr == nil {
		panic("missing errPtr for BoolFlag " + flag.Name)
	}

	// Do nothing if there was a previous error.
	if *errPtr != nil {
		return
	}

	value := flag.BoolGet(cmd)
	*target = value

	msg := fmt.Sprintf("setting %s to %v", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

func (flag BoolFlag) BoolUpdate(cmd *cobra.Command, target *bool, changed *bool) {
	if flag.Field == "" {
		panic("missing Field for BoolFlag " + flag.Name)
	}
	if target == nil {
		panic("missing target for BoolFlag " + flag.Name)
	}
	if changed == nil {
		panic("missing changed for BoolFlag " + flag.Name)
	}

	if !flag.BoolChanged(cmd) {
		return
	}

	value := flag.BoolGet(cmd)
	if *target == value {
		msg := fmt.Sprintf("%s is unchanged", flag.Name)
		ui.Record("%s %s", ui.PrefixVerified, msg)
		return
	}

	*target = value
	*changed = true

	msg := fmt.Sprintf("updating %s to %v", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

/*
--- Int
*/

func (flag IntFlag) IntAdd(cmd *cobra.Command, dflt int) {
	requireCommand(cmd, "IntAdd")
	cmd.Flags().Int(flag.Name, dflt, flag.Usage)
}

func (flag IntFlag) IntChanged(cmd *cobra.Command) bool {
	return flagChanged(cmd, flag.Name, "IntChanged")
}

func (flag IntFlag) IntGet(cmd *cobra.Command) int {
	requireFlag(cmd, flag.Name, "IntGet")

	value, err := cmd.Flags().GetInt(flag.Name)
	if err != nil {
		panic(err)
	}

	return value
}

func (flag IntFlag) IntCreate(cmd *cobra.Command, target *int, errPtr *error) {
	if target == nil {
		panic("missing target for IntFlag " + flag.Name)
	}
	if errPtr == nil {
		panic("missing errPtr for IntFlag " + flag.Name)
	}

	// Do nothing if there was a previous error.
	if *errPtr != nil {
		return
	}

	value := flag.IntGet(cmd)

	if flag.Valid != nil {
		if err := flag.Valid(flag.Name, &value); err != nil {
			*errPtr = err
			return
		}
	}

	*target = value

	msg := fmt.Sprintf("setting %s to %d", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

func (flag IntFlag) IntUpdate(cmd *cobra.Command, target *int, changed *bool, errPtr *error) {
	if flag.Field == "" {
		panic("missing Field for IntFlag " + flag.Name)
	}
	if target == nil {
		panic("missing target for IntFlag " + flag.Name)
	}
	if changed == nil {
		panic("missing changed for IntFlag " + flag.Name)
	}
	if errPtr == nil {
		panic("missing errPtr for IntFlag " + flag.Name)
	}

	// Do nothing if there was a previous error.
	if *errPtr != nil {
		return
	}

	if !flag.IntChanged(cmd) {
		return
	}

	value := flag.IntGet(cmd)

	if flag.Valid != nil {
		if err := flag.Valid(flag.Name, &value); err != nil {
			*errPtr = err
			return
		}
	}

	if *target == value {
		msg := fmt.Sprintf("%s is unchanged", flag.Name)
		ui.Record("%s %s", ui.PrefixVerified, msg)
		return
	}

	*target = value
	*changed = true

	msg := fmt.Sprintf("updating %s to %d", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

/*
--- String
*/

func (flag StringFlag) StringAdd(cmd *cobra.Command, dflt string) {
	requireCommand(cmd, "StringAdd")
	cmd.Flags().String(flag.Name, dflt, flag.Usage)
}

func (flag StringFlag) StringChanged(cmd *cobra.Command) bool {
	return flagChanged(cmd, flag.Name, "StringChanged")
}

func (flag StringFlag) StringGet(cmd *cobra.Command) string {
	requireFlag(cmd, flag.Name, "StringGet")

	value, err := cmd.Flags().GetString(flag.Name)
	if err != nil {
		panic(err)
	}

	return value
}

func (flag StringFlag) StringCreate(cmd *cobra.Command, target *string, dflt string, errPtr *error) {
	if target == nil {
		panic("missing target for StringFlag " + flag.Name)
	}
	if errPtr == nil {
		panic("missing errPtr for StringFlag " + flag.Name)
	}
	if flag.Must && dflt == "" {
		panic("found Must and empty default for StringFlag " + flag.Name)
	}

	// Do nothing if there was a previous error.
	if *errPtr != nil {
		return
	}

	var value string
	if flag.StringChanged(cmd) {
		value = flag.StringGet(cmd)
	} else {
		value = dflt
	}

	if flag.Valid != nil {
		if err := flag.Valid(flag.Name, &value); err != nil {
			*errPtr = err
			return
		}
	}

	*target = value

	if flag.Hide {
		value = ui.Hide(value)
	}

	msg := fmt.Sprintf("setting %s to %q", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

func (flag StringFlag) StringUpdate(cmd *cobra.Command, target *string, changed *bool, errPtr *error) {
	if flag.Field == "" {
		panic("missing Field for StringFlag " + flag.Name)
	}
	if target == nil {
		panic("missing target for StringFlag " + flag.Name)
	}
	if changed == nil {
		panic("missing changed for StringFlag " + flag.Name)
	}
	if errPtr == nil {
		panic("missing errPtr for StringFlag " + flag.Name)
	}

	// Do nothing if there was a previous error.
	if *errPtr != nil {
		return
	}

	if !flag.StringChanged(cmd) {
		return
	}

	value := flag.StringGet(cmd)

	if flag.Must && value == "" {
		*errPtr = fmt.Errorf("%s must not be empty", flag.Name)
		return
	}

	if flag.Valid != nil {
		if err := flag.Valid(flag.Name, &value); err != nil {
			*errPtr = err
			return
		}
	}

	if *target == value {
		msg := fmt.Sprintf("%s is unchanged", flag.Name)
		ui.Record("%s %s", ui.PrefixVerified, msg)
		return
	}

	*target = value
	*changed = true

	if flag.Hide {
		value = ui.Hide(value)
	}

	msg := fmt.Sprintf("updating %s to %q", flag.Name, value)
	ui.Record("%s %s", ui.PrefixAction, msg)
}

/*
--- (support functions)
*/

func flagChanged(cmd *cobra.Command, name, caller string) bool {
	requireFlag(cmd, name, caller)
	return cmd.Flags().Changed(name)
}

func requireCommand(cmd *cobra.Command, caller string) {
	if cmd == nil {
		panic(fmt.Sprintf("missing Command in %s()", caller))
	}
}

func requireFlag(cmd *cobra.Command, name, caller string) {
	requireCommand(cmd, caller)

	if cmd.Flags().Lookup(name) == nil {
		panic(fmt.Sprintf("missing flag %q in %s()", name, caller))
	}
}
