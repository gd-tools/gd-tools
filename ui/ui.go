package ui

import (
	"fmt"
	"io"
	"os"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	PrefixAction   = "👉" // something was changed or done
	PrefixVerified = "✅" // desired state was already present
	PrefixSkip     = "⭕" // skipped intentionally
	PrefixHalt     = "🛑" // deployment breakpoint
	PrefixError    = "🚫" // user input or configuration error
	PrefixDebug    = "🔎" // extended debugging output
	PrefixDry      = "🧪" // show what would be done
)

// UI controls command-line output.
type UI struct {
	out     io.Writer
	err     io.Writer
	dry     bool
	quiet   bool
	silent  bool
	verbose bool
	visible bool
	buffer  protocol.Builder
}

// Default is used by the package-level output functions.
//
// Configure replaces Default before the selected Cobra command is executed.
var Default = New(os.Stdout, os.Stderr)

// New creates a UI using the provided output writers.
func New(out, err io.Writer) *UI {
	if out == nil {
		out = io.Discard
	}
	if err == nil {
		err = io.Discard
	}

	return &UI{
		out: out,
		err: err,
	}
}

// Printf writes formatted output without a prefix.
//
// Printf output is always displayed and is not affected by quiet,
// silent or verbose mode. No newline is added automatically.
func (ui *UI) Printf(format string, args ...any) {
	if ui == nil {
		panic("missing UI in Printf()")
	}

	fmt.Fprintf(ui.out, format, args...)
}

// DryShow shows what would be done.
func (ui *UI) DryShow(message string) {
	if ui == nil {
		panic("missing UI in DryShow()")
	}

	ui.write(ui.err, PrefixDry, message)
}

// Action reports that something was created, updated or executed.
//
// Action messages are displayed in normal and quiet mode.
// They are suppressed in silent mode.
func (ui *UI) Action(message string) {
	if ui == nil {
		panic("missing UI in Action()")
	}

	if ui.silent {
		return
	}

	ui.write(ui.out, PrefixAction, message)
}

// Verified reports that the desired state was already present.
//
// Verified messages are displayed only in normal mode.
// They are suppressed in quiet and silent mode.
func (ui *UI) Verified(message string) {
	if ui == nil {
		panic("missing UI in Verified()")
	}

	if ui.quiet || ui.silent {
		return
	}

	ui.write(ui.out, PrefixVerified, message)
}

// Skip reports that an action was intentionally skipped.
//
// Skip messages are displayed in normal and quiet mode.
// They are suppressed in silent mode.
func (ui *UI) Skip(message string) {
	if ui == nil {
		panic("missing UI in Skip()")
	}

	if ui.silent {
		return
	}

	ui.write(ui.out, PrefixSkip, message)
}

// Halt reports a deliberate deployment breakpoint.
//
// Halt messages are displayed in normal and quiet mode.
// They are suppressed in silent mode.
func (ui *UI) Halt(message string) {
	if ui == nil {
		panic("missing UI in Halt()")
	}

	if ui.silent {
		return
	}

	ui.write(ui.err, PrefixHalt, message)
}

// Error writes an error message.
//
// A nil error is ignored. Error messages are always displayed,
// including in silent mode.
func (ui *UI) Error(err error) {
	if ui == nil {
		panic("missing UI in Error()")
	}
	if err == nil {
		return
	}

	ui.write(ui.err, PrefixError, err.Error())
}

// Debug writes extended diagnostic information.
//
// Debug messages are displayed only when verbose mode is enabled.
// They are suppressed in silent mode.
func (ui *UI) Debug(format string, args ...any) {
	if ui == nil {
		panic("missing UI in Debug()")
	}

	if !ui.verbose || ui.silent {
		return
	}

	ui.write(ui.err, PrefixDebug, fmt.Sprintf(format, args...))
}

// Dry reports whether actions are shown instead of executing.
func (ui *UI) Dry() bool {
	if ui == nil {
		panic("missing UI in Dry()")
	}

	return ui.dry
}

// Verbose reports whether extended debugging output is enabled.
func (ui *UI) Verbose() bool {
	if ui == nil {
		panic("missing UI in Verbose()")
	}

	return ui.verbose
}

// Visible reports whether secret values may be displayed.
func (ui *UI) Visible() bool {
	if ui == nil {
		panic("missing UI in Visible()")
	}

	return ui.visible
}

// Hide returns value only if --visible is enabled.
func (ui *UI) Hide(value string) string {
	if ui == nil {
		panic("missing UI in Hide()")
	}

	if ui.visible {
		return value
	}

	return "***"
}

// Dash returns value or a dash if value is empty.
func (ui *UI) Dash(value string) string {
	if ui == nil {
		panic("missing UI in Dash()")
	}

	if value != "" {
		return value
	}

	return "-"
}

// write writes a prefixed message followed by a newline.
func (ui *UI) write(writer io.Writer, prefix, message string) {
	fmt.Fprintf(writer, "%s %s\n", prefix, message)
}

// Reset clears the protocol buffer.
func Reset() {
	Default.buffer.Reset()
}

// Record appends formatted output to the protocol buffer.
func Record(format string, args ...any) {
	Default.buffer.Addf(format, args...)
}

// String returns the contents of the protocol buffer.
func String() string {
	return Default.buffer.String()
}

// Print writes output without a prefix.
func Print(arg string) {
	Default.Printf("%s", arg)
}

// Println writes output without a prefix followed by a newline.
func Println(args ...string) {
	for _, arg := range args {
		Default.Printf("%s", arg)
	}
	Default.Printf("\n")
}

// Printf writes formatted output without a prefix.
func Printf(format string, args ...any) {
	Default.Printf(format, args...)
}

// DryShow shows what would be done.
func DryShow(message string) {
	Default.DryShow(message)
}

// Action reports that something was created, updated or executed.
func Action(message string) {
	Default.Action(message)
}

// Verified reports that the desired state was already present.
func Verified(message string) {
	Default.Verified(message)
}

// Skip reports that an action was intentionally skipped.
func Skip(message string) {
	Default.Skip(message)
}

// Halt reports a deliberate deployment breakpoint.
func Halt(message string) {
	Default.Halt(message)
}

// Error writes an error message.
func Error(err error) {
	Default.Error(err)
}

// Debug writes extended diagnostic information.
func Debug(format string, args ...any) {
	Default.Debug(format, args...)
}

// Dry reports whether actions are shown instead of executing.
func Dry() bool {
	return Default.Dry()
}

// Verbose reports whether extended debugging output is enabled.
func Verbose() bool {
	return Default.Verbose()
}

// Visible reports whether secret values may be displayed.
func Visible() bool {
	return Default.Visible()
}

// Hide returns value only if --visible is enabled.
func Hide(value string) string {
	return Default.Hide(value)
}

// Dash returns value or a dash if value is empty.
func Dash(value string) string {
	return Default.Dash(value)
}
