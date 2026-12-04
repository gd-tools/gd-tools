package protocol

type AppsInfo struct {
	HasFavicon bool   `json:"has_favicon"`
	Language   string `json:"language"`
	Port       int    `json:"port"`
	FQDN       string `json:"fqdn"`

	DisplayName string `json:"display_name"`
	ImprintURL  string `json:"imprint_url"`
	PrivacyURL  string `json:"privacy_url"`
}

const (
	AppsInfoName    = "info.json"
	AppsLogoName    = "logo.png"
	AppsFaviconName = "favicon.png"
)
