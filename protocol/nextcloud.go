package protocol

import "time"

const NextcloudReconcileTimeout = 5 * time.Minute

// NextGrant describes access to a Nextcloud group folder.
type NextGrant struct {
	Folder string `json:"folder"`
	Group  string `json:"group"`
}

// Nextcloud describes the Nextcloud deployment configuration.
type Nextcloud struct {
	FQDN     string             `json:"fqdn"`
	Settings *NextcloudSettings `json:"settings,omitempty"`

	Apps    []string    `json:"apps"`
	Folders []string    `json:"folders"`
	Grants  []NextGrant `json:"grants"`
}

// NextcloudSettings is the desired configuration applied by the agent.
type NextcloudSettings struct {
	InstanceID   string `json:"instance_id"`
	Salt         string `json:"salt"`
	Secret       string `json:"secret"`
	Admin        string `json:"admin"`
	AdminName    string `json:"admin_name"`
	AdminEmail   string `json:"admin_email"`
	LDAPBase     string `json:"ldap_base"`
	LDAPPassword string `json:"ldap_password"`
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
