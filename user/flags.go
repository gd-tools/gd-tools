package user

import (
	"github.com/gd-tools/gd-tools/resource"
)

var (
	First = resource.StringFlag{
		Name:  "first",
		Field: "FirstName",
		Usage: "First (given) name",
	}

	Last = resource.StringFlag{
		Name:  "last",
		Field: "LastName",
		Usage: "Last (family) name",
		Valid: resource.ValidateNotEmpty,
	}

	Email = resource.StringFlag{
		Name:  "email",
		Field: "Email",
		Usage: "Email",
		Valid: func(name string, value *string) error {
			if err := resource.ValidateNotEmpty(name, value); err != nil {
				return err
			}
			return resource.ValidateEmailAddress(name, value)
		},
	}

	Password = resource.StringFlag{
		Name:  "password",
		Field: "Password",
		Usage: "Password",
		Hide:  true,
		Valid: resource.ValidateNotEmpty,
	}
)
