package protocol

import "time"

const (
	SeafileRequestTimeout = AppComposeRequestTimeout + 5*time.Minute
	SeafileHTTPSTimeout   = 3 * time.Minute
)

type Seafile struct {
	VerifyHTTPS   bool   `json:"verify_https,omitempty"`
	FQDN          string `json:"fqdn"`
	Project       string `json:"project"`
	Port          int    `json:"port"`
	Pull          bool   `json:"pull"`
	Admin         string `json:"admin"`
	AdminPassword string `json:"admin_password"`
}
