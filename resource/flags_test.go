package resource

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestIntFlagRejectsInvalidUpdates(t *testing.T) {
	flag := IntFlag{Name: "port", Field: "Port", Valid: ValidatePort}
	cmd := &cobra.Command{}
	flag.IntAdd(cmd, 22)
	var value int
	var err error
	flag.IntCreate(cmd, &value, &err)
	if err != nil || value != 22 {
		t.Fatalf("create = %d, %v", value, err)
	}
	changed := false
	flag.IntUpdate(cmd, &value, &changed, &err)
	if changed || err != nil {
		t.Fatal("unset flag changed the target")
	}
	if err := cmd.Flags().Set("port", "65536"); err != nil {
		t.Fatal(err)
	}
	flag.IntUpdate(cmd, &value, &changed, &err)
	if err == nil || !strings.Contains(err.Error(), "port") || changed || value != 22 {
		t.Errorf("invalid update = %d, changed %t, %v", value, changed, err)
	}
}
