package owncloud

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
)

func TestOwnCloudCreateFlags(t *testing.T) {
	org, _ := ownCloudTestOrganization(t)
	cmd := CreateOwnCloudCommand(org.Layout)
	if got := cmd.Flags().Lookup("server").DefValue; got != org.CurrentServer {
		t.Fatalf("server default = %q", got)
	}
	if got := cmd.Flags().Lookup("version"); got.DefValue != baseline.DefaultVersion("owncloud") || !strings.Contains(got.Usage, "Available versions:") {
		t.Fatalf("unexpected version flag: %+v", got)
	}
	err := runOwnCloudCommand(cmd, "cloud", org.Origin, "--admin", "admin", "--server= ")
	if err == nil || !strings.Contains(err.Error(), "server must not be empty") {
		t.Fatalf("error = %v, want empty server error", err)
	}
}
