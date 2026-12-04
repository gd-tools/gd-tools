package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type nextcloudLDAPConfigs map[string]map[string]json.RawMessage

func nextcloudLDAP(ctx context.Context, lyt *layout.Layout, fqdn string, cfg protocol.NextcloudSettings) error {
	configs, err := nextcloudReadLDAP(ctx, lyt, fqdn)
	if err != nil {
		return err
	}
	base := cfg.LDAPBase
	anchors := []struct{ key, value string }{
		{"ldapBase", base}, {"ldapBaseUsers", "ou=users," + base}, {"ldapBaseGroups", "ou=groups," + base},
		{"ldapAgentName", "cn=admin," + base}, {"ldapHost", "host.docker.internal"},
	}
	var id, empty string
	var ambiguousEmpty bool
	for candidate, values := range configs {
		var related, conflicting bool
		for i, anchor := range anchors {
			have := nextcloudLDAPValue(values[anchor.key])
			switch {
			case have == "":
			case strings.EqualFold(have, anchor.value):
				// The hostname alone does not identify a directory.
				related = related || i < len(anchors)-1
			default:
				conflicting = true
			}
		}
		if related {
			if conflicting || id != "" {
				return fmt.Errorf("ambiguous or conflicting LDAP configuration for the organization's directory")
			}
			id = candidate
		} else if !conflicting && nextcloudLDAPValue(values["ldapConfigurationActive"]) != "1" {
			ambiguousEmpty = ambiguousEmpty || empty != ""
			empty = candidate
		}
	}
	if id == "" {
		if ambiguousEmpty {
			return fmt.Errorf("multiple incomplete LDAP configurations; select the organization's directory explicitly")
		}
		id = empty
	}
	if id == "" {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "ldap:create-empty-config"); err != nil {
			return err
		}
		after, err := nextcloudReadLDAP(ctx, lyt, fqdn)
		if err != nil {
			return err
		}
		for candidate := range after {
			if _, existed := configs[candidate]; !existed {
				if id != "" {
					return fmt.Errorf("multiple new LDAP configurations appeared")
				}
				id = candidate
			}
		}
		if id == "" {
			return fmt.Errorf("occ did not report the newly created LDAP configuration")
		}
		configs = after
	}

	values := configs[id]
	settings := append(anchors, []struct{ key, value string }{
		{"ldapPort", "389"}, {"ldapAgentPassword", cfg.LDAPPassword},
		{"ldapUserFilter", fmt.Sprintf("(&(objectClass=inetOrgPerson)(!(uid=%s)))", cfg.Admin)},
		{"ldapLoginFilter", fmt.Sprintf("(&(objectClass=inetOrgPerson)(!(uid=%s))(uid=%%uid))", cfg.Admin)},
		{"ldapExpertUsernameAttr", "uid"}, {"ldapUserDisplayName", "cn"}, {"ldapEmailAttribute", "mail"},
		{"ldapGroupFilter", "(objectClass=groupOfNames)"}, {"ldapGroupMemberAssocAttr", "member"},
		{"useMemberOfToDetectMembership", "0"}, {"ldapCacheTTL", "600"},
	}...)
	for _, setting := range settings {
		have := nextcloudLDAPValue(values[setting.key])
		// A functioning active directory can have additional local settings.
		// Keep its custom filters and mappings. The bind credential is managed.
		if have == setting.value || have != "" && nextcloudLDAPValue(values["ldapConfigurationActive"]) == "1" &&
			setting.key != "ldapAgentPassword" {
			continue
		}
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "ldap:set-config", id, setting.key, setting.value); err != nil {
			return fmt.Errorf("configure LDAP %s (%s): %w", id, setting.key, err)
		}
	}
	if _, err := nextcloudOCC(ctx, lyt, fqdn, "ldap:test-config", id); err != nil {
		return fmt.Errorf("LDAP configuration %s did not pass the connection and directory test: %w", id, err)
	}
	if nextcloudLDAPValue(values["ldapConfigurationActive"]) != "1" {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "ldap:set-config", id, "ldapConfigurationActive", "1"); err != nil {
			return err
		}
	}
	return nil
}

func nextcloudReadLDAP(ctx context.Context, lyt *layout.Layout, fqdn string) (nextcloudLDAPConfigs, error) {
	out, err := nextcloudOCC(ctx, lyt, fqdn, "ldap:show-config", "--show-password", "--output=json")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "[]" {
		return nextcloudLDAPConfigs{}, nil
	}
	var configs nextcloudLDAPConfigs
	if err := json.Unmarshal([]byte(out), &configs); err != nil || configs == nil {
		return nil, fmt.Errorf("occ did not report valid LDAP configurations")
	}
	for id, values := range configs {
		if id == "" || values == nil {
			return nil, fmt.Errorf("occ reported an incomplete LDAP configuration entry")
		}
	}
	return configs, nil
}

func nextcloudLDAPValue(raw json.RawMessage) string {
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err == nil {
		return strings.Join(values, "\n")
	}
	if string(raw) == "true" {
		return "1"
	}
	if string(raw) == "false" {
		return "0"
	}
	return string(raw)
}
