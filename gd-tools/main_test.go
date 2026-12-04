package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
)

func TestRootVersionIncludesBuildDate(t *testing.T) {
	var output bytes.Buffer
	if err := rootRun(layout.Test(t.TempDir()), []string{"gd-tools", "--version"}, &output); err != nil {
		t.Fatal(err)
	}
	want := "gd-tools version " + foundation.Version + " (" + foundation.Date + ")\n"
	if got := output.String(); got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}

func TestRootRunWithoutArgv0Fails(t *testing.T) {
	var stderr bytes.Buffer

	lyt := layout.Test("/tmp/gd-tools")

	err := rootRun(lyt, nil, &stderr)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "missing argv[0]") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRootCommandHasExpectedSubcommands(t *testing.T) {
	var stderr bytes.Buffer

	lyt := layout.Test("/tmp/gd-tools")

	cmd := newRootCommand(lyt, []string{}, &stderr)

	expected := map[string]bool{
		"agent":     false,
		"apps":      false,
		"bootstrap": false,
		"mail":      false,
	}

	for _, sub := range cmd.Commands() {
		if _, ok := expected[sub.Name()]; ok {
			expected[sub.Name()] = true
		}
	}

	for name, found := range expected {
		if !found {
			t.Fatalf("missing subcommand %q", name)
		}
	}
}

func TestRootCommandHasNoPersistentFlags(t *testing.T) {
	var stderr bytes.Buffer

	lyt := layout.Test("/tmp/gd-tools")

	cmd := newRootCommand(lyt, []string{}, &stderr)

	if cmd.PersistentFlags().NFlag() != 0 {
		t.Fatalf("expected no persistent flags, got %d", cmd.PersistentFlags().NFlag())
	}

	if flag := cmd.PersistentFlags().Lookup("debug"); flag != nil {
		t.Fatal("root command must not have persistent flag --debug")
	}

	if flag := cmd.PersistentFlags().Lookup("port"); flag != nil {
		t.Fatal("root command must not have persistent flag --port")
	}
}

func TestRootRunAgentHelpAndLocalFlags(t *testing.T) {
	var output bytes.Buffer
	lyt := layout.Test(t.TempDir())
	if err := rootRun(lyt, []string{"gd-tools", "agent", "--help"}, &output); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gd-tools agent", "--debug", "--port"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("agent help omits %q", want)
		}
	}
}

func TestRootRunReportsArgumentAndStartupErrors(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"completion", "bash"}, "unknown command"},
		{[]string{"mail"}, "accepts 1 arg(s)"},
		{[]string{"apps"}, "accepts 1 arg(s)"},
		{[]string{"agent", "unexpected"}, "unknown command"},
		{[]string{"agent", "--port=invalid"}, "invalid argument"},
		{[]string{"bootstrap"}, "failed to open"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var output bytes.Buffer
			err := rootRun(lyt, append([]string{"gd-tools"}, tc.args...), &output)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("rootRun returned %v, want %q", err, tc.want)
			}
		})
	}
}
