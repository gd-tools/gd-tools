package app

// LDAP provides access to the local OpenLDAP server.
type LDAP struct {
	BaseDN   string  `json:"base_dn"`
	Password string  `json:"password"`
	Users    []User  `json:"users"`
	Groups   []Group `json:"groups"`
}
