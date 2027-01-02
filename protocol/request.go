package protocol

const (
	SelectionsName = "debconf.selections"
)

// Request is the shared protocol message between dev and prod.
//
// Keep this model explicit and small.
// New application support should prefer composition of existing protocol
// primitives such as files, services, packages, downloads, or application operations.
//
// Add a new top-level request field only if prod requires distinct semantics
// that cannot be expressed cleanly through existing primitives.
type Request struct {
	// mTLS communication testing, version
	Hello string `json:"hello"`

	// System provides complete "atomic" system setup
	System *System `json:"system"`

	// Basics: operating system repos and packages
	Repos    []Repo   `json:"repos"`
	Packages []string `json:"packages"`
	Upgrade  bool     `json:"upgrade"`

	// Basics: user management (passwd user), only one per request
	SystemUser *SystemUser `json:"system_user"`

	// Basics: filesystem layout
	Directories []Directory `json:"directories"`

	// General: (Local) Debian package to be installed
	Debian string `json:"debian"`

	// General: file handling
	Files []File `json:"files"`

	// General: downloads from the internet
	Downloads []Download `json:"downloads"`

	// General: services to (re)start or enable
	Services Builder     `json:"services"`
	Reload   ServiceList `json:"reload"`

	// General: firewall rules
	Firewall Builder `json:"firewall"`

	// Emails domains prevented from unqualified whitelisting.
	Freemailers []string `json:"freemailers"`

	// Complete Dovecot account list. Null skips reconciliation, [] removes all logins.
	Credentials []Credential `json:"credentials"`

	// App: Nextcloud
	Nextcloud *Nextcloud `json:"nextcloud"`
}

// MakeFQDN combines a host and domain name into a fully qualified domain name.
func MakeFQDN(host, domain string) string {
	if host == "" {
		return domain
	}

	if domain == "" {
		return host
	}

	return host + "." + domain
}

// MakeLocale combines a language and region into a locale name.
func MakeLocale(language, region string) string {
	if language == "" {
		return region
	}

	if region == "" {
		return language
	}

	return language + "_" + region
}
