package seafile

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

const resourceDescription = "Manage the desired resources in the local organization configuration."

func validateResourceNames(args []string, label string) error {
	if err := resource.ValidateDomainName(&args[0]); err != nil {
		return err
	}
	for i := 1; i < len(args); i++ {
		if err := resource.ValidateNotEmpty(label, &args[i]); err != nil {
			return err
		}
	}
	return nil
}

func findSeafile(fqdn string) (*resource.Organization, *resource.Seafile, error) {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return nil, nil, err
	}
	instance, _, err := org.FindSeafile(fqdn)
	return org, instance, err
}

func saveSeafileResources(org *resource.Organization, instance *resource.Seafile, updated resource.Seafile, messagePrefix string) error {
	previous := *instance
	*instance = updated
	if err := org.SaveOrganization(); err != nil {
		*instance = previous
		return err
	}
	ui.Verified(messagePrefix + instance.FQDN())
	return nil
}

func userIndex(instance *resource.Seafile, login string) int {
	return slices.IndexFunc(instance.Users, func(item resource.SeafileUser) bool {
		return item.Login == login
	})
}

func groupIndex(instance *resource.Seafile, name string) int {
	return slices.IndexFunc(instance.Groups, func(item resource.SeafileGroup) bool {
		return item.Name == name
	})
}

func grantIndex(instance *resource.Seafile, library, group string) int {
	return slices.IndexFunc(instance.Grants, func(item resource.SeafileGrant) bool {
		return item.Library == library && item.Group == group
	})
}

func checkLibraryGrants(instance *resource.Seafile, name string) error {
	for _, grant := range instance.Grants {
		if grant.Library == name {
			return fmt.Errorf("remove the configured grants for Seafile library %q first", name)
		}
	}
	return nil
}
