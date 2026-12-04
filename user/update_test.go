package user

import (
	"testing"

	"github.com/gd-tools/gd-tools/app"
)

func TestUpdateUserPersistsProfileAndSkipsUnchangedValues(t *testing.T) {
	org, _ := testUserOrganization(t)
	org.AppUsers = []app.User{
		{Login: "alice", Password: "synthetic-password", CreatedAt: 1, UpdatedAt: 1, FirstName: "Alice", LastName: "Example", Email: "alice@example.test"},
		{Login: "bob"},
	}

	if err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--last", "Example"); err != nil {
		t.Fatal(err)
	}
	if org.AppUsers[0].UpdatedAt != 1 {
		t.Fatal("unchanged profile received a new timestamp")
	}

	if err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--first", "Alicia", "--email", "alicia@example.test"); err != nil {
		t.Fatal(err)
	}
	stored := readStoredUsers(t, org)
	if len(stored) != 2 || stored[0].Login != "alice" || stored[0].FirstName != "Alicia" ||
		stored[0].LastName != "Example" || stored[0].Email != "alicia@example.test" ||
		stored[0].CreatedAt != 1 || stored[0].UpdatedAt <= 1 || stored[1].Login != "bob" {
		t.Fatal("unexpected persisted user profiles")
	}
}

func TestUpdateUserRejectsMissingLoginAndInvalidPassword(t *testing.T) {
	org, _ := testUserOrganization(t)
	org.AppUsers = []app.User{{Login: "alice", Password: "synthetic-password"}}
	requireUserError(t, runUserCommand(UpdateUserCommand(org.Layout), "missing"), "could not find user")
	requireUserError(t, runUserCommand(UpdateUserCommand(org.Layout), "alice", "--password= "), "password must not be empty")
	if org.AppUsers[0].Password != "synthetic-password" {
		t.Fatal("invalid update changed the password")
	}
}

func TestUpdateUserPersistsNewPasswordHash(t *testing.T) {
	org, _ := testUserOrganization(t)
	const oldPassword = "synthetic-old-password"
	const newPassword = "synthetic-new-password"
	org.AppUsers = []app.User{{Login: "alice", Password: oldPassword}}
	if _, err := org.AppUsers[0].EnsurePswdHash(); err != nil {
		t.Fatal(err)
	}
	oldHash := org.AppUsers[0].PswdHash

	if err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--password", newPassword); err != nil {
		t.Fatal(err)
	}
	stored := readStoredUsers(t, org)[0]
	if stored.Password != newPassword || stored.PswdHash == oldHash {
		t.Fatal("new password and hash were not saved together")
	}
	if ok, err := app.Argon2idVerify(newPassword, stored.PswdHash); err != nil || !ok {
		t.Fatal("stored hash does not match the new password")
	}
	if err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--password", newPassword); err != nil {
		t.Fatal(err)
	}
	if repeated := readStoredUsers(t, org)[0]; repeated.PswdHash != stored.PswdHash || repeated.UpdatedAt != stored.UpdatedAt {
		t.Fatal("reapplying the same password changed the hash or timestamp")
	}
}

func TestUpdateUserRejectsEmailUsedByAnotherUser(t *testing.T) {
	org, _ := testUserOrganization(t)
	original := app.User{Login: "alice", Password: "synthetic-password", FirstName: "Alice", Email: "alice@example.test", UpdatedAt: 1}
	org.AppUsers = []app.User{original, {Login: "bob", Email: "bob@example.test"}}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}

	for _, email := range []string{"bob@example.test", " BOB@example.test "} {
		err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--first", "Alicia", "--email", email)
		requireUserError(t, err, "exists already")
		if org.AppUsers[0] != original || readStoredUsers(t, org)[0] != original {
			t.Fatal("rejected update changed the user profile")
		}
	}

	if err := runUserCommand(UpdateUserCommand(org.Layout), "alice", "--email", original.Email, "--first", "Alicia"); err != nil {
		t.Fatal(err)
	}
	if got := readStoredUsers(t, org)[0]; got.Email != original.Email || got.FirstName != "Alicia" {
		t.Fatal("update did not accept the user's own email address")
	}
}
