package agent

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func provisionSeafileResources(sea *protocol.Seafile, status []string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), protocol.SeafileResourcesTimeout)
	defer cancel()
	client := seafileHTTPClient(true, 15*time.Second)
	defer client.CloseIdleConnections()
	api := seafileAPI{client: client, origin: "https://" + sea.FQDN}
	result := protocol.Builder{}
	err := api.provision(ctx, sea, &result)
	if err != nil {
		return append(status, result.Lines()...), fmt.Errorf("Seafile %s: %w", sea.FQDN, err)
	}
	return append(status, result.Lines()...), nil
}

func (api *seafileAPI) provision(ctx context.Context, sea *protocol.Seafile, result *protocol.Builder) error {
	if !sea.HasResources() {
		return nil
	}
	if err := api.authenticate(ctx, sea.Admin, sea.AdminPassword); err != nil {
		return fmt.Errorf("authenticate administrator: %w", err)
	}
	var admin struct {
		seafileUserEntry
		Staff bool `json:"is_staff"`
	}
	if err := api.request(ctx, "/api2/account/info/", nil, &admin); err != nil {
		return fmt.Errorf("read administrator account: %w", err)
	}
	if admin.ID == "" || !admin.Staff {
		return fmt.Errorf("invalid Seafile administrator account response")
	}

	users, err := api.provisionUsers(ctx, sea, admin.seafileUserEntry, result)
	if err != nil {
		return err
	}
	groups := make(map[string]int)
	for _, group := range sea.Groups {
		id, err := api.ensureGroup(ctx, group.Name, result)
		if err != nil {
			return fmt.Errorf("ensure Seafile group %q: %w", group.Name, err)
		}
		groups[group.Name] = id
	}
	for _, group := range sea.Groups {
		if len(group.Members) == 0 {
			continue
		}
		if err := api.ensureMembers(ctx, groups[group.Name], group, users, result); err != nil {
			return err
		}
	}
	libraries, err := api.provisionLibraries(ctx, sea.Libraries, admin.ID, result)
	if err != nil {
		return err
	}
	shares := make(map[string]map[int]seafileShareEntry)
	for _, grant := range sea.Grants {
		if err := api.ensureShare(ctx, grant, libraries[grant.Library], groups[grant.Group], shares, result); err != nil {
			return fmt.Errorf("ensure Seafile share of library %q with group %q: %w", grant.Library, grant.Group, err)
		}
	}
	return nil
}

const seafilePageSize = 100

func seafilePage(path string, page int) string {
	return fmt.Sprintf("%s?page=%d&per_page=%d", path, page, seafilePageSize)
}

func (api *seafileAPI) provisionUsers(ctx context.Context, sea *protocol.Seafile, admin seafileUserEntry, result *protocol.Builder) (map[string]string, error) {
	users := map[string]string{strings.ToLower(sea.Admin): admin.ID}
	if len(sea.Users) == 0 {
		return users, nil
	}
	path := seafileAdminAPI + "users/"
	for _, source := range []string{"db", "ldapimport"} {
		for page := 1; ; page++ {
			var listing struct {
				Data  []seafileUserEntry `json:"data"`
				Total *int               `json:"total_count"`
			}
			if err := api.request(ctx, seafilePage(path, page)+"&source="+source, nil, &listing); err != nil {
				return nil, fmt.Errorf("list Seafile users: %w", err)
			}
			if !validSeafilePage(len(listing.Data), listing.Data == nil, listing.Total, page) {
				return nil, fmt.Errorf("invalid Seafile user list response")
			}
			for _, entry := range listing.Data {
				if entry.ID == "" {
					return nil, fmt.Errorf("missing ID in Seafile user list")
				}
				email := entry.Email
				if email == "" && !strings.HasSuffix(entry.ID, "@auth.local") {
					email = entry.ID
				}
				if email == "" {
					continue
				}
				key := strings.ToLower(email)
				if previous, found := users[key]; found && previous != entry.ID {
					users[key] = ""
				} else {
					users[key] = entry.ID
				}
			}
			if page*seafilePageSize >= *listing.Total {
				break
			}
		}
	}

	for _, user := range sea.Users {
		key := strings.ToLower(user.Login)
		if id, found := users[key]; found {
			if id == "" {
				return nil, fmt.Errorf("ambiguous Seafile user email %q", user.Login)
			}
			continue
		}
		if user.InitialPassword == "" {
			return nil, fmt.Errorf("missing initial password for Seafile user %q", user.Login)
		}
		form := url.Values{"email": {user.Login}, "password": {user.InitialPassword}}
		if user.DisplayName != "" {
			form.Set("name", user.DisplayName)
		}
		var created seafileUserEntry
		if err := api.request(ctx, path, form, &created); err != nil {
			return nil, fmt.Errorf("create Seafile user %q: %w", user.Login, err)
		}
		if created.ID == "" || !strings.EqualFold(created.Email, user.Login) {
			return nil, fmt.Errorf("invalid create response for Seafile user %q", user.Login)
		}
		users[key] = created.ID
		result.Addf("[do] Seafile user %q created", user.Login)
	}
	return users, nil
}

func validSeafilePage(count int, missing bool, total *int, page int) bool {
	return !missing && total != nil && *total >= 0 && count <= seafilePageSize &&
		(count == seafilePageSize || (page-1)*seafilePageSize+count >= *total)
}

func (api *seafileAPI) ensureGroup(ctx context.Context, name string, result *protocol.Builder) (int, error) {
	path := seafileAdminAPI + "groups/"
	var listing struct {
		Groups []seafileGroupEntry `json:"groups"`
	}
	if err := api.request(ctx, path+"?name="+url.QueryEscape(name), nil, &listing); err != nil {
		return 0, fmt.Errorf("search groups: %w", err)
	}
	if listing.Groups == nil {
		return 0, fmt.Errorf("invalid group list response")
	}
	id := 0
	for _, group := range listing.Groups {
		if group.ID <= 0 || group.Name == "" {
			return 0, fmt.Errorf("invalid group entry")
		}
		if group.Name == name {
			if id != 0 {
				return 0, fmt.Errorf("ambiguous group name")
			}
			id = group.ID
		}
	}
	if id != 0 {
		return id, nil
	}

	var created seafileGroupEntry
	if err := api.request(ctx, path, url.Values{"group_name": {name}}, &created); err != nil {
		return 0, fmt.Errorf("create group: %w", err)
	}
	if created.ID <= 0 || created.Name != name {
		return 0, fmt.Errorf("invalid group creation response")
	}
	result.Addf("[do] Seafile group %q created", name)
	return created.ID, nil
}

func (api *seafileAPI) ensureMembers(ctx context.Context, groupID int, group protocol.SeafileGroup, users map[string]string, result *protocol.Builder) error {
	path := fmt.Sprintf("%sgroups/%d/members/", seafileAdminAPI, groupID)
	existing := make(map[string]bool)
	for page := 1; ; page++ {
		var listing struct {
			Members []seafileUserEntry `json:"members"`
			Total   *int               `json:"total_count"`
		}
		if err := api.request(ctx, seafilePage(path, page), nil, &listing); err != nil {
			return fmt.Errorf("list members of Seafile group %q: %w", group.Name, err)
		}
		if !validSeafilePage(len(listing.Members), listing.Members == nil, listing.Total, page) {
			return fmt.Errorf("invalid member list for Seafile group %q", group.Name)
		}
		for _, member := range listing.Members {
			if member.ID == "" {
				return fmt.Errorf("missing member ID in Seafile group %q", group.Name)
			}
			existing[member.ID] = true
		}
		if page*seafilePageSize >= *listing.Total {
			break
		}
	}

	for _, member := range group.Members {
		id := users[strings.ToLower(member)]
		if id == "" {
			return fmt.Errorf("resolve user %q for Seafile group %q: no unique user ID", member, group.Name)
		}
		if existing[id] {
			continue
		}
		var response seafileMemberWrite
		if err := api.request(ctx, path, url.Values{"email": {id}}, &response); err != nil {
			return fmt.Errorf("add user %q to Seafile group %q: %w", member, group.Name, err)
		}
		if response.Failed == nil || len(response.Failed) != 0 || len(response.Success) != 1 || response.Success[0].ID != id {
			return fmt.Errorf("add user %q to Seafile group %q: API did not confirm membership", member, group.Name)
		}
		existing[id] = true
		result.Addf("[do] Seafile user %q added to group %q", member, group.Name)
	}
	return nil
}

func (api *seafileAPI) provisionLibraries(ctx context.Context, names []string, owner string, result *protocol.Builder) (map[string]string, error) {
	libraries := make(map[string]string)
	if len(names) == 0 {
		return libraries, nil
	}
	path := seafileAdminAPI + "libraries/"
	var listing struct {
		Libraries []seafileLibraryEntry `json:"repos"`
	}
	if err := api.request(ctx, path+"?owner="+url.QueryEscape(owner), nil, &listing); err != nil {
		return nil, fmt.Errorf("list Seafile administrator libraries: %w", err)
	}
	if listing.Libraries == nil {
		return nil, fmt.Errorf("invalid Seafile library list response")
	}
	for _, library := range listing.Libraries {
		if library.ID == "" || library.Name == "" || library.Owner == "" {
			return nil, fmt.Errorf("invalid Seafile library entry")
		}
		if library.Owner == owner {
			if _, duplicate := libraries[library.Name]; duplicate {
				libraries[library.Name] = ""
			} else {
				libraries[library.Name] = library.ID
			}
		}
	}
	for _, name := range names {
		if id, found := libraries[name]; found {
			if id == "" {
				return nil, fmt.Errorf("ambiguous Seafile library %q for administrator", name)
			}
			continue
		}
		var created seafileLibraryEntry
		if err := api.request(ctx, path, url.Values{"name": {name}}, &created); err != nil {
			return nil, fmt.Errorf("create Seafile library %q: %w", name, err)
		}
		if created.ID == "" || created.Name != name || created.Owner != owner {
			return nil, fmt.Errorf("invalid creation response for Seafile library %q", name)
		}
		libraries[name] = created.ID
		result.Addf("[do] Seafile library %q created", name)
	}
	return libraries, nil
}

func (api *seafileAPI) ensureShare(ctx context.Context, grant protocol.SeafileGrant, libraryID string, groupID int, shares map[string]map[int]seafileShareEntry, result *protocol.Builder) error {
	if libraryID == "" || groupID <= 0 {
		return fmt.Errorf("missing library or group ID")
	}
	if grant.Permission != string(resource.SeafileRead) && grant.Permission != string(resource.SeafileReadWrite) {
		return fmt.Errorf("invalid desired permission")
	}
	path := seafileAdminAPI + "shares/"
	form := url.Values{"repo_id": {libraryID}, "share_type": {"group"}, "path": {"/"}}
	existing, loaded := shares[libraryID]
	if !loaded {
		var listing []seafileShareEntry
		if err := api.request(ctx, path+"?"+form.Encode(), nil, &listing); err != nil {
			return fmt.Errorf("list group shares: %w", err)
		}
		existing = make(map[int]seafileShareEntry)
		for _, share := range listing {
			if share.Group <= 0 || share.Permission == "" {
				return fmt.Errorf("invalid group share entry")
			}
			if _, duplicate := existing[share.Group]; duplicate {
				return fmt.Errorf("ambiguous group share for library")
			}
			existing[share.Group] = share
		}
		shares[libraryID] = existing
	}
	if share, found := existing[groupID]; found {
		if share.Admin || share.Permission != grant.Permission {
			result.Addf("[warn] Seafile library %q has a different permission for group %q (desired %s)", grant.Library, grant.Group, grant.Permission)
		}
		return nil
	}

	form.Set("share_to", strconv.Itoa(groupID))
	form.Set("permission", grant.Permission)
	var response seafileShareWrite
	if err := api.request(ctx, path, form, &response); err != nil {
		return fmt.Errorf("create group share: %w", err)
	}
	if response.Failed == nil || len(response.Failed) != 0 || len(response.Success) != 1 ||
		response.Success[0].Group != groupID || response.Success[0].Permission != grant.Permission || response.Success[0].Admin {
		return fmt.Errorf("API did not confirm group share")
	}
	existing[groupID] = response.Success[0]
	result.Addf("[do] Seafile library %q shared with group %q (%s)", grant.Library, grant.Group, grant.Permission)
	return nil
}
