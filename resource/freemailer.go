package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/render"
	"github.com/spf13/cobra"
)

// LoadAllFreemailers loads freemailer domains into memory.
func (org *Organization) LoadAllFreemailers() error {
	if org == nil {
		panic("missing Organization in LoadAllFreemailers()")
	}

	if len(org.Freemailers) == 0 {
		org.Freemailers = render.Lines("system/freemailers.txt", "#")
	}

	org.SortFreemailers()

	return nil
}

// SortFreemailers orders freemailers by FQDN.
func (org *Organization) SortFreemailers() {
	sort.Strings(org.Freemailers)
}

func (org *Organization) FindFreemailer(name string) (string, int, error) {
	if org == nil {
		panic("missing Organization in FindFreemailer()")
	}

	if len(org.Freemailers) == 0 {
		return "", -1, fmt.Errorf("there is no freemailer")
	}

	for index, mailer := range org.Freemailers {
		if mailer == name {
			return mailer, index, nil
		}
	}

	return "", -1, fmt.Errorf("could not find freemailer %q", name)
}

func (org *Organization) CompleteFreemailer(_ *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
	var matches []string

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, name := range org.Freemailers {
		if strings.HasPrefix(name, strings.ToLower(prefix)) {
			matches = append(matches, name)
		}
	}

	return matches, cobra.ShellCompDirectiveNoFileComp
}
