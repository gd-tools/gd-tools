package nextcloud

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

const resourceDescription = "Manage the local configuration. Deployment adds missing resources. Removing an entry leaves the resource on the server."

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

func findNextcloud(fqdn string) (*resource.Organization, *resource.Nextcloud, error) {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return nil, nil, err
	}
	instance, _, err := org.FindNextcloud(fqdn)
	return org, instance, err
}

func saveNextcloudResources(org *resource.Organization, instance *resource.Nextcloud, updated resource.Nextcloud, messagePrefix string) error {
	previous := *instance
	*instance = updated
	if err := org.SaveOrganization(); err != nil {
		*instance = previous
		return err
	}
	ui.Verified(messagePrefix + instance.FQDN())
	return nil
}

func normalizeUserEmail(value string) (string, error) {
	email := strings.TrimSpace(value)
	if email == "" {
		return "", nil
	}
	address := protocol.MakeEmailAddress(email)
	if address == nil {
		return "", fmt.Errorf("invalid Nextcloud user email address")
	}
	return address.Email(), nil
}

func userIndex(instance *resource.Nextcloud, login string) int {
	return slices.IndexFunc(instance.Users, func(item protocol.NextcloudUser) bool {
		return item.Login == login
	})
}

func groupIndex(instance *resource.Nextcloud, name string) int {
	return slices.IndexFunc(instance.Groups, func(item protocol.NextcloudGroup) bool {
		return item.Name == name
	})
}

func grantIndex(instance *resource.Nextcloud, folder, group string) int {
	return slices.IndexFunc(instance.Grants, func(item protocol.NextcloudGrant) bool {
		return item.Folder == folder && item.Group == group
	})
}

func checkFolderGrants(instance *resource.Nextcloud, name string) error {
	for _, grant := range instance.Grants {
		if grant.Folder == name {
			return fmt.Errorf("remove the configured grants for Nextcloud folder %q first", name)
		}
	}
	return nil
}
