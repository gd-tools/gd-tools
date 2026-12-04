package protocol

// OwnGrant describes access to an ownCloud group folder.
type OwnGrant struct {
	Space string `json:"folder"`
	User  string `json:"user"`
	Group string `json:"group"`
}

// OwnCloud describes the ownCloud deployment configuration.
type OwnCloud struct {
	FQDN string `json:"fqdn"`

	Stack bool `json:"stack"`

	Spaces []string   `json:"spaces"`
	Grants []OwnGrant `json:"grants"`
}
