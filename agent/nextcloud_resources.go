package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func nextcloudResources(ctx context.Context, lyt *layout.Layout, nxt *protocol.Nextcloud, result *protocol.Builder) error {
	if err := nextcloudUsers(ctx, lyt, nxt.FQDN, nxt.Users, result); err != nil {
		return err
	}
	if err := nextcloudGroups(ctx, lyt, nxt.FQDN, nxt.Groups, result); err != nil {
		return err
	}
	needFolders := len(nxt.Folders) > 0 || len(nxt.Grants) > 0
	if len(nxt.Apps) == 0 && !needFolders {
		return nil
	}

	fqdn := nxt.FQDN
	out, err := nextcloudOCC(ctx, lyt, fqdn, "app:list", "--output=json")
	if err != nil {
		return err
	}
	var apps struct {
		Enabled  json.RawMessage `json:"enabled"`
		Disabled json.RawMessage `json:"disabled"`
	}
	if err := json.Unmarshal([]byte(out), &apps); err != nil {
		return fmt.Errorf("decode Nextcloud apps: %w", err)
	}
	enabled, err := nextcloudListEntries(string(apps.Enabled))
	if err != nil {
		return fmt.Errorf("decode enabled Nextcloud apps: %w", err)
	}
	disabled, err := nextcloudListEntries(string(apps.Disabled))
	if err != nil {
		return fmt.Errorf("decode disabled Nextcloud apps: %w", err)
	}
	for _, app := range nxt.Apps {
		if _, exists := enabled[app]; exists {
			continue
		}
		action := "app:install"
		if raw, present := disabled[app]; present {
			var version string
			if err := json.Unmarshal(raw, &version); err != nil {
				return fmt.Errorf("decode version of disabled Nextcloud app %q: %w", app, err)
			}
			// OCC includes apps on disk that have never been installed in the
			// disabled list. Installed versions have an explicit suffix.
			if strings.Contains(version, " (installed ") {
				continue
			}
			action = "app:enable"
		}
		if _, err := nextcloudOCC(ctx, lyt, fqdn, action, "--", app); err != nil {
			return fmt.Errorf("initialize Nextcloud app %q: %w", app, err)
		}
		enabled[app] = nil
		delete(disabled, app)
		result.Addf("[do] Nextcloud app %q installed and enabled", app)
	}
	if !needFolders {
		return nil
	}
	if _, present := disabled["groupfolders"]; present {
		result.Add("Nextcloud Team folders is disabled. Folder and grant additions were skipped.")
		return nil
	}
	if _, present := enabled["groupfolders"]; !present {
		return fmt.Errorf("Nextcloud folders and grants require the groupfolders app")
	}

	folders, err := nextcloudFolderList(ctx, lyt, fqdn)
	if err != nil {
		return err
	}
	created := false
	for _, name := range nxt.Folders {
		if _, exists := folders[name]; exists {
			continue
		}
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "groupfolders:create", "--", name); err != nil {
			return fmt.Errorf("create Nextcloud folder %q: %w", name, err)
		}
		folders[name] = nextcloudFolder{}
		created = true
		result.Addf("[do] Nextcloud folder %q created", name)
	}
	if created && len(nxt.Grants) > 0 {
		folders, err = nextcloudFolderList(ctx, lyt, fqdn)
		if err != nil {
			return err
		}
	}
	for _, grant := range nxt.Grants {
		folder, exists := folders[grant.Folder]
		if folder.Ambiguous {
			return fmt.Errorf("ambiguous Nextcloud folder name %q for grant to %q", grant.Folder, grant.Group)
		}
		if !exists || folder.ID <= 0 {
			return fmt.Errorf("could not find Nextcloud folder %q for grant to %q", grant.Folder, grant.Group)
		}
		if folder.Groups[grant.Group] {
			continue
		}
		args := []string{"groupfolders:group", "--", strconv.Itoa(folder.ID), grant.Group}
		if grant.Write {
			args = append(args, "write")
		}
		if grant.Share {
			args = append(args, "share")
		}
		if grant.Delete {
			args = append(args, "delete")
		}
		if _, err := nextcloudOCC(ctx, lyt, fqdn, args...); err != nil {
			return fmt.Errorf("grant Nextcloud group %q access to folder %q: %w", grant.Group, grant.Folder, err)
		}
		folder.Groups[grant.Group] = true
		result.Addf("[do] Nextcloud group %q granted access to folder %q", grant.Group, grant.Folder)
	}
	return nil
}

func nextcloudUsers(ctx context.Context, lyt *layout.Layout, fqdn string, users []protocol.NextcloudUser, result *protocol.Builder) error {
	if len(users) == 0 {
		return nil
	}
	out, err := nextcloudOCC(ctx, lyt, fqdn, "user:list", "--limit=0", "--output=json")
	if err != nil {
		return err
	}
	existing, err := nextcloudListEntries(out)
	if err != nil {
		return fmt.Errorf("decode Nextcloud users: %w", err)
	}
	for _, user := range users {
		if _, exists := existing[user.Login]; exists {
			continue
		}
		if user.InitialPassword == "" {
			return fmt.Errorf("missing initial password for Nextcloud user %q", user.Login)
		}
		args := []string{"user:add", "--password-from-env"}
		if user.DisplayName != "" {
			args = append(args, "--display-name="+user.DisplayName)
		}
		if user.Email != "" {
			args = append(args, "--email="+user.Email)
		}
		args = append(args, "--", user.Login)
		if _, err := nextcloudOCCWithPassword(ctx, lyt, fqdn, user.InitialPassword, args...); err != nil {
			return fmt.Errorf("create Nextcloud user %q: %w", user.Login, err)
		}
		existing[user.Login] = nil
		result.Addf("[do] Nextcloud user %q created", user.Login)
	}
	return nil
}

func nextcloudGroups(ctx context.Context, lyt *layout.Layout, fqdn string, groups []protocol.NextcloudGroup, result *protocol.Builder) error {
	if len(groups) == 0 {
		return nil
	}
	existing := make(map[string][]string)
	const limit = 500
	for offset := 0; ; offset += limit {
		out, err := nextcloudOCC(ctx, lyt, fqdn, "group:list", "--limit=500", "--offset="+strconv.Itoa(offset), "--output=json")
		if err != nil {
			return err
		}
		page, err := nextcloudListEntries(out)
		if err != nil {
			return fmt.Errorf("decode Nextcloud groups: %w", err)
		}
		for name, raw := range page {
			var members []string
			if err := json.Unmarshal(raw, &members); err != nil {
				return fmt.Errorf("decode members of Nextcloud group %q: %w", name, err)
			}
			existing[name] = members
		}
		if len(page) < limit {
			break
		}
	}

	for _, group := range groups {
		members, exists := existing[group.Name]
		if !exists {
			if _, err := nextcloudOCC(ctx, lyt, fqdn, "group:add", "--", group.Name); err != nil {
				return fmt.Errorf("create Nextcloud group %q: %w", group.Name, err)
			}
			result.Addf("[do] Nextcloud group %q created", group.Name)
		}
		for _, user := range group.Members {
			if slices.Contains(members, user) {
				continue
			}
			if _, err := nextcloudOCC(ctx, lyt, fqdn, "group:adduser", "--", group.Name, user); err != nil {
				return fmt.Errorf("add user %q to Nextcloud group %q: %w", user, group.Name, err)
			}
			members = append(members, user)
			result.Addf("[do] Nextcloud user %q added to group %q", user, group.Name)
		}
		existing[group.Name] = members
	}
	return nil
}

// OCC serializes sequential numeric keys as an array, including empty results.
func nextcloudListEntries(output string) (map[string]json.RawMessage, error) {
	output = strings.TrimSpace(output)
	entries := make(map[string]json.RawMessage)
	if strings.HasPrefix(output, "{") {
		err := json.Unmarshal([]byte(output), &entries)
		return entries, err
	}
	if !strings.HasPrefix(output, "[") {
		return nil, fmt.Errorf("expected a Nextcloud list")
	}
	var values []json.RawMessage
	if err := json.Unmarshal([]byte(output), &values); err != nil {
		return nil, err
	}
	for i, value := range values {
		entries[strconv.Itoa(i)] = value
	}
	return entries, nil
}

type nextcloudFolder struct {
	ID        int
	Groups    map[string]bool
	Ambiguous bool
}

func nextcloudFolderList(ctx context.Context, lyt *layout.Layout, fqdn string) (map[string]nextcloudFolder, error) {
	out, err := nextcloudOCC(ctx, lyt, fqdn, "groupfolders:list", "--output=json")
	if err != nil {
		return nil, err
	}
	var existing []struct {
		ID         int             `json:"id"`
		MountPoint string          `json:"mountPoint"`
		Groups     json.RawMessage `json:"groups"`
	}
	if err := json.Unmarshal([]byte(out), &existing); err != nil {
		return nil, fmt.Errorf("decode Nextcloud folders: %w", err)
	}
	folders := make(map[string]nextcloudFolder)
	for _, item := range existing {
		if folder, exists := folders[item.MountPoint]; exists {
			folder.Ambiguous = true
			folders[item.MountPoint] = folder
			continue
		}
		folder := nextcloudFolder{ID: item.ID, Groups: make(map[string]bool)}
		if len(item.Groups) > 0 {
			groups, err := nextcloudListEntries(string(item.Groups))
			if err != nil {
				return nil, fmt.Errorf("decode groups of Nextcloud folder %q: %w", item.MountPoint, err)
			}
			for group := range groups {
				folder.Groups[group] = true
			}
		}
		folders[item.MountPoint] = folder
	}
	return folders, nil
}
