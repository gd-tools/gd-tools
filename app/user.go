package app

import (
	"fmt"
	"strings"
)

// User is the global user for all apps, managed in LDAP.
type User struct {
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	Login     string `json:"login"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	PswdHash  string `json:"pswd_hash"`
}

func (usr User) FullName() string {
	name := strings.TrimSpace(usr.FirstName + " " + usr.LastName)

	if name == "" {
		name = usr.Login
	}

	return name
}

// ValidatePasswordData checks persisted credentials without deriving an Argon2id key.
func (usr User) ValidatePasswordData() error {
	if err := usr.requirePassword(); err != nil {
		return err
	}
	// A missing hash can be derived before the credentials are used by LDAP.
	if usr.PswdHash != "" {
		if _, err := parseArgon2id(usr.PswdHash); err != nil {
			return fmt.Errorf("user %q: %w", usr.Login, err)
		}
	}
	return nil
}

func (usr User) requirePassword() error {
	if usr.Password == "" {
		return fmt.Errorf("user %q has no password", usr.Login)
	}
	return nil
}

func (usr *User) EnsurePswdHash() (bool, error) {
	if err := usr.requirePassword(); err != nil {
		return false, err
	}

	if usr.PswdHash != "" {
		ok, err := Argon2idVerify(usr.Password, usr.PswdHash)
		if err != nil {
			return false, err
		}
		if ok {
			return false, nil
		}
	}

	hash, err := Argon2id(usr.Password)
	if err != nil {
		return false, err
	}
	usr.PswdHash = hash

	return true, nil
}
