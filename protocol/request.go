package protocol

import (
	"time"
)

const (
	SelectionsName = "debconf.selections"
)

// AppComposeTimeout bounds pull and container startup. The request budget
// also covers a short diagnostic probe after a failed start.
const (
	AppComposeTimeout        = 10 * time.Minute
	AppComposeRequestTimeout = AppComposeTimeout + 15*time.Second
)

// Compose describes a Docker container to be started.
type Compose struct {
	// FQDN and Project identify an app stack which waits for container readiness.
	FQDN    string `json:"fqdn,omitempty"`
	Project string `json:"project,omitempty"`
	Path    string `json:"path"`
	Pull    bool   `json:"pull"`
	Build   bool   `json:"build"`

	// The Domain marker is special for Selfcare.
	Domain string `json:"domain"`
}

// MailDeployment marks the boundaries of a mail configuration transfer.
type MailDeployment string

const (
	MailDeploymentBegin  MailDeployment = "begin"
	MailDeploymentCommit MailDeployment = "commit"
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

	// Apps: Docker container management
	Compose *Compose `json:"compose"`

	// General: firewall rules
	Firewall Builder `json:"firewall"`

	MailDeployment MailDeployment `json:"mail_deployment"`

	// A non-null list replaces the mail server restrictions, including an explicit empty list.
	RestrictedDomains []string `json:"restricted_domains"`

	// Complete Dovecot account list. Null skips reconciliation, [] removes all logins.
	Credentials []Credential `json:"credentials"`

	// App: Nextcloud
	Nextcloud *Nextcloud `json:"nextcloud"`

	// App: ownCloud
	OwnCloud *OwnCloud `json:"own_cloud"`

	// App: WordPress
	WordPress *WordPress `json:"word_press"`

	// App: Seafile Professional
	Seafile *Seafile `json:"seafile,omitempty"`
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
