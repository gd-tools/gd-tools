package resource

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"
)

func TestResourceFQDNCompletion(t *testing.T) {
	complete := CompleteResourceFQDN("mail", "example.test")
	for _, tc := range []struct {
		args   []string
		prefix string
		want   []string
	}{
		{nil, "MA", []string{"mail"}},
		{[]string{"mail"}, "ex", []string{"example.test"}},
		{[]string{"mail", "example.test"}, "", nil},
		{nil, "other", nil},
	} {
		got, directive := complete(nil, tc.args, tc.prefix)
		if !slices.Equal(got, tc.want) || directive != cobra.ShellCompDirectiveNoFileComp {
			t.Errorf("completion = %v, %v", got, directive)
		}
	}
}
