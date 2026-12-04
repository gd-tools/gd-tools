package app

import (
	"strings"
)

// Group is the global group for all apps, managed in LDAP.
type Group struct {
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	Name    string   `json:"name"`
	Members []string `json:"members"`
}

func (grp Group) MemberList(sep string) string {
	return strings.Join(grp.Members, sep)
}
