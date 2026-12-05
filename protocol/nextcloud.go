package protocol

import "time"

const NextcloudReconcileTimeout = 5 * time.Minute

// Nextcloud describes the Nextcloud deployment configuration.
type Nextcloud struct {
	FQDN     string             `json:"fqdn"`
	Settings *NextcloudSettings `json:"settings,omitempty"`

	Apps    []string         `json:"apps"`
	Folders []string         `json:"folders"`
	Users   []NextcloudUser  `json:"users,omitempty"`
	Groups  []NextcloudGroup `json:"groups,omitempty"`
	Grants  []NextcloudGrant `json:"grants,omitempty"`
}

// NextcloudSettings is the desired configuration applied by the agent.
type NextcloudSettings struct {
	Admin         string `json:"admin"`
	AdminPassword string `json:"admin_password"`
	InstanceID    string `json:"instance_id"`
	Salt          string `json:"salt"`
	Secret        string `json:"secret"`

	TrustedProxy string `json:"trusted_proxy"`
	URL          string `json:"url"`
	SubDir       string `json:"sub_dir"`
	Region       string `json:"region"`
	Language     string `json:"language"`
	MailHost     string `json:"mail_host"`
	MailUser     string `json:"mail_user"`
	MailPassword string `json:"mail_password"`
	MailLocal    string `json:"mail_local"`
	MailDomain   string `json:"mail_domain"`
}

// NextcloudUser defines the initial profile and password of a local account.
type NextcloudUser struct {
	Login           string `json:"login"`
	DisplayName     string `json:"display_name,omitempty"`
	Email           string `json:"email,omitempty"`
	InitialPassword string `json:"initial_password"`
}

// NextcloudGroup defines a group and the members to add.
type NextcloudGroup struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

// NextcloudGrant defines permissions to use when adding a group to a folder.
type NextcloudGrant struct {
	Folder string `json:"folder"`
	Group  string `json:"group"`
	Write  bool   `json:"write,omitempty"`
	Share  bool   `json:"share,omitempty"`
	Delete bool   `json:"delete,omitempty"`
}
