package agent

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"sort"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/go-ldap/ldap/v3"
)

// LDAPHandler handles LDAP configuration, users and groups.
func LDAPHandler(lyt *layout.Layout, ld *app.LDAP) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if ld == nil {
		return nil, fmt.Errorf("missing LDAP in LDAPHandler()")
	}
	if ld.BaseDN == "" {
		return nil, fmt.Errorf("missing BaseDN in LDAPHandler()")
	}
	if ld.Password == "" {
		return nil, fmt.Errorf("missing Password in LDAPHandler()")
	}

	var result []string

	if status, err := ldapArgon2(lyt, ld); err != nil {
		return nil, err
	} else {
		result = append(result, status...)
	}

	if status, err := ldapConfig(lyt, ld); err != nil {
		return nil, err
	} else {
		result = append(result, status...)
	}

	if status, err := ldapUsers(lyt, ld); err != nil {
		return nil, err
	} else {
		result = append(result, status...)
	}

	if status, err := ldapGroups(lyt, ld); err != nil {
		return nil, err
	} else {
		result = append(result, status...)
	}

	return result, nil
}

// ldapConnect connects to the local LDAP server as administrator.
func ldapConnect(ld *app.LDAP) (*ldap.Conn, error) {
	conn, err := ldap.DialURL("ldap://127.0.0.1:389")
	if err != nil {
		return nil, err
	}

	if err := conn.Bind("cn=admin,"+ld.BaseDN, ld.Password); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

// ldapArgon2 enables the Argon2 password module.
func ldapArgon2(lyt *layout.Layout, ld *app.LDAP) ([]string, error) {
	err := lyt.RunCommand(
		"ldapmodify",
		"-Y", "EXTERNAL",
		"-H", "ldapi:///",
		"-f", lyt.LibStatePath("ldap", "argon2.ldif"),
	)

	if err == nil {
		return []string{"[do] Argon2id has been added to LDAP"}, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 20 {
		return []string{"[ok] Argon2id is already part of LDAP"}, nil
	}

	return nil, fmt.Errorf("loading LDAP argon2 module: %w", err)
}

// ldapConfig ensures the required organizational units exist.
func ldapConfig(lyt *layout.Layout, ld *app.LDAP) ([]string, error) {
	var result []string

	conn, err := ldapConnect(ld)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	for _, name := range []string{"users", "groups"} {
		dn := "ou=" + name + "," + ld.BaseDN

		req := ldap.NewAddRequest(dn, nil)
		req.Attribute("objectClass", []string{"top", "organizationalUnit"})
		req.Attribute("ou", []string{name})

		err := conn.Add(req)
		if ldap.IsErrorWithCode(err, ldap.LDAPResultEntryAlreadyExists) {
			result = append(result, fmt.Sprintf("[ok] LDAP %q exists already", dn))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("creating %s: %w", dn, err)
		}

		result = append(result, fmt.Sprintf("[do] LDAP %q has been created", dn))
	}

	return result, nil
}

// ldapUsers creates users and updates their attributes.
// Existing passwords are never modified.
func ldapUsers(lyt *layout.Layout, ld *app.LDAP) ([]string, error) {
	var result []string

	conn, err := ldapConnect(ld)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	for _, usr := range ld.Users {
		if usr.Login == "" {
			return nil, fmt.Errorf("LDAP user: missing login")
		}

		surname := usr.LastName
		if surname == "" {
			surname = usr.Login
		}

		dn := "uid=" + ldap.EscapeDN(usr.Login) + ",ou=users," + ld.BaseDN

		search := ldap.NewSearchRequest(
			dn,
			ldap.ScopeBaseObject,
			ldap.NeverDerefAliases,
			0, 0, false,
			"(objectClass=*)",
			[]string{"cn", "sn", "givenName", "mail", "userPassword"},
			nil,
		)

		found, err := conn.Search(search)

		if ldap.IsErrorWithCode(err, ldap.LDAPResultNoSuchObject) {
			if usr.PswdHash == "" {
				return nil, fmt.Errorf("LDAP user %q: missing password hash", usr.Login)
			}

			req := ldap.NewAddRequest(dn, nil)
			req.Attribute("objectClass", []string{
				"top", "person", "organizationalPerson", "inetOrgPerson",
			})
			req.Attribute("uid", []string{usr.Login})
			req.Attribute("cn", []string{usr.FullName()})
			req.Attribute("sn", []string{surname})

			if usr.FirstName != "" {
				req.Attribute("givenName", []string{usr.FirstName})
			}
			if usr.Email != "" {
				req.Attribute("mail", []string{usr.Email})
			}

			req.Attribute("userPassword", []string{usr.PswdHash})

			if err := conn.Add(req); err != nil {
				return nil, fmt.Errorf("creating LDAP user %q: %w", usr.Login, err)
			}

			result = append(result,
				fmt.Sprintf("[do] LDAP user %q has been created", usr.Login))
			continue
		}

		if err != nil {
			return nil, fmt.Errorf("searching LDAP user %q: %w", usr.Login, err)
		}
		if len(found.Entries) != 1 {
			return nil, fmt.Errorf("LDAP user %q: unexpected search result", usr.Login)
		}

		req := ldapUserUpdate(dn, found.Entries[0], usr, surname)
		if len(req.Changes) == 0 {
			result = append(result,
				fmt.Sprintf("[ok] LDAP user %q exists already", usr.Login))
			continue
		}

		if err := conn.Modify(req); err != nil {
			return nil, fmt.Errorf("updating LDAP user %q: %w", usr.Login, err)
		}

		result = append(result,
			fmt.Sprintf("[do] LDAP user %q has been updated", usr.Login))
	}

	return result, nil
}

func ldapUserUpdate(dn string, entry *ldap.Entry, usr app.User, surname string) *ldap.ModifyRequest {
	req := ldap.NewModifyRequest(dn, nil)

	attributes := map[string]string{
		"cn":        usr.FullName(),
		"sn":        surname,
		"givenName": usr.FirstName,
		"mail":      usr.Email,
	}

	for _, name := range []string{"cn", "sn", "givenName", "mail"} {
		value := attributes[name]

		if entry.GetAttributeValue(name) == value {
			continue
		}

		if value == "" {
			if len(entry.GetAttributeValues(name)) == 0 {
				continue
			}
			req.Delete(name, nil)
		} else {
			req.Replace(name, []string{value})
		}
	}

	if usr.PswdHash != "" && entry.GetAttributeValue("userPassword") != usr.PswdHash {
		req.Replace("userPassword", []string{usr.PswdHash})
	}
	return req
}

// ldapGroups creates groups and synchronizes their members.
// Empty groups are already prohibited from being deployed.
func ldapGroups(lyt *layout.Layout, ld *app.LDAP) ([]string, error) {
	var result []string

	conn, err := ldapConnect(ld)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	for _, grp := range ld.Groups {
		if grp.Name == "" {
			return nil, fmt.Errorf("LDAP group: missing name")
		}
		dn := "cn=" + ldap.EscapeDN(grp.Name) + ",ou=groups," + ld.BaseDN

		if len(grp.Members) == 0 {
			return nil, fmt.Errorf("LDAP group %q has no members", grp.Name)
		}

		// prepare members - this list is sorted by login
		var desired []string
		for _, login := range grp.Members {
			desired = append(desired, "uid="+ldap.EscapeDN(login)+",ou=users,"+ld.BaseDN)
		}
		sort.Strings(desired)

		// check if the groups exists
		search := ldap.NewSearchRequest(
			dn,
			ldap.ScopeBaseObject,
			ldap.NeverDerefAliases,
			0, 0, false,
			"(objectClass=*)",
			[]string{"member"},
			nil,
		)
		found, err := conn.Search(search)

		// create new group if there is none yet
		if ldap.IsErrorWithCode(err, ldap.LDAPResultNoSuchObject) {
			req := ldap.NewAddRequest(dn, nil)
			req.Attribute("objectClass", []string{
				"top", "groupOfNames",
			})
			req.Attribute("cn", []string{grp.Name})
			req.Attribute("member", desired)

			if err := conn.Add(req); err != nil {
				return nil, fmt.Errorf("creating LDAP group %q: %w", grp.Name, err)
			}

			result = append(result, fmt.Sprintf("[do] LDAP group %q has been created", grp.Name))
			continue
		}

		// verify that the group exists
		if err != nil {
			return nil, fmt.Errorf("searching LDAP group %q: %w", grp.Name, err)
		}
		if len(found.Entries) != 1 {
			return nil, fmt.Errorf("LDAP group %q: unexpected search result", grp.Name)
		}

		current := found.Entries[0].GetAttributeValues("member")
		sort.Strings(current)

		if slices.Equal(current, desired) {
			result = append(result, fmt.Sprintf("[ok] LDAP group %q exists already", grp.Name))
			continue
		}

		// update group with new members
		req := ldap.NewModifyRequest(dn, nil)
		req.Replace("member", desired)

		if err := conn.Modify(req); err != nil {
			return nil, fmt.Errorf("updating LDAP group %q: %w", grp.Name, err)
		}

		result = append(result, fmt.Sprintf("[do] LDAP group %q has been updated", grp.Name))
	}

	return result, nil
}
