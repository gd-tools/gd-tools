package protocol

const (
	DefaultOrganization = "Example GmbH"
	DefaultOrigin       = "example.de"

	DefaultTimezone = "Europe/Berlin"
	DefaultLanguage = "de"
	DefaultRegion   = "DE"
	DefaultLocale   = DefaultLanguage + "_" + DefaultRegion
)

type Organization struct {
	Name       string `json:"name"`
	ImprintURL string `json:"imprint_url"`
	PrivacyURL string `json:"privacy_url"`
}

// System keeps the base system in one "atomic" object.
//
// The Packages are compiled from CommonPackages, MailPackages and DockerPackages.
type System struct {
	Organization Organization `json:"organization"`
	Hostname     string       `json:"hostname"`
	Timezone     string       `json:"timezone"`
	SwapSize     string       `json:"swap_size"`
	Repos        []Repo       `json:"repos"`
	Packages     []string     `json:"packages"`
	Upgrade      bool         `json:"upgrade"`
	UbuntuPro    string       `json:"ubuntu_pro"`
	Mounts       []Mount      `json:"mounts"`
	FireRules    []string     `json:"fire_rules"`
}
