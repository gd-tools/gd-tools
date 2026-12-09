package protocol

import "time"

const (
	SeafileRequestTimeout   = AppComposeRequestTimeout + 5*time.Minute
	SeafileHTTPSTimeout     = 3 * time.Minute
	SeafileResourcesTimeout = 5 * time.Minute
)

type Seafile struct {
	VerifyHTTPS   bool           `json:"verify_https,omitempty"`
	FQDN          string         `json:"fqdn"`
	Project       string         `json:"project"`
	Port          int            `json:"port"`
	Pull          bool           `json:"pull"`
	Admin         string         `json:"admin"`
	AdminPassword string         `json:"admin_password"`
	Users         []SeafileUser  `json:"users,omitempty"`
	Groups        []SeafileGroup `json:"groups,omitempty"`
	Libraries     []string       `json:"libraries,omitempty"`
	Grants        []SeafileGrant `json:"grants,omitempty"`
}

func (sea Seafile) HasResources() bool {
	return len(sea.Users)+len(sea.Groups)+len(sea.Libraries)+len(sea.Grants) > 0
}

type SeafileUser struct {
	Login           string `json:"login"`
	DisplayName     string `json:"display_name,omitempty"`
	InitialPassword string `json:"initial_password"`
}

type SeafileGroup struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

type SeafileGrant struct {
	Library    string `json:"library"`
	Group      string `json:"group"`
	Permission string `json:"permission"`
}
