package user

import "testing"

func TestUserFlagsRejectBlankValues(t *testing.T) {
	for _, flag := range []string{"last", "email", "password"} {
		t.Run(flag, func(t *testing.T) {
			org, _ := testUserOrganization(t)
			args := []string{"alice", "--last", "Example", "--email", "alice@example.test", "--" + flag + "= \t"}
			requireUserError(t, runUserCommand(CreateUserCommand(org.Layout), args...), flag+" must not be empty")
			if len(org.AppUsers) != 0 {
				t.Fatal("invalid flag created a user")
			}
		})
	}
}

func TestUserCommandsRejectInvalidEmail(t *testing.T) {
	org, _ := testUserOrganization(t)
	runCreate := func(email string) error {
		return runUserCommand(CreateUserCommand(org.Layout), "alice", "--last", "Example", "--email", email)
	}
	for _, email := range []string{"alice", "Alice <alice@external.example>"} {
		requireUserError(t, runCreate(email), "invalid email address")
	}
	if len(org.AppUsers) != 0 {
		t.Fatal("invalid address created a user")
	}
	if err := runCreate(" alice@external.example "); err != nil {
		t.Fatal(err)
	}
	requireUserError(t, runUserCommand(UpdateUserCommand(org.Layout), "alice", "--email", "alice@"), "invalid email address")
	if stored := readStoredUsers(t, org); len(stored) != 1 || stored[0].Email != "alice@external.example" {
		t.Fatal("expected the trimmed, valid email address to remain stored")
	}
}
