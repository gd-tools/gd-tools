package app

import "testing"

func TestUserFullName(t *testing.T) {
	for _, tt := range []struct {
		first, last, want string
	}{
		{"Alice", "Example", "Alice Example"},
		{"Alice", "", "Alice"},
		{"", "Example", "Example"},
		{" ", "\t", "alice"},
	} {
		usr := User{Login: "alice", FirstName: tt.first, LastName: tt.last}
		if got := usr.FullName(); got != tt.want {
			t.Errorf("FullName() = %q, want %q", got, tt.want)
		}
	}
}

func TestUserEnsurePswdHashSynchronizesPassword(t *testing.T) {
	usr := User{Login: "alice", Password: "synthetic-initial-password"}
	if changed, err := usr.EnsurePswdHash(); err != nil || !changed || usr.PswdHash == "" {
		t.Fatalf("generating initial hash = %v, %v", changed, err)
	}
	original := usr.PswdHash
	if changed, err := usr.EnsurePswdHash(); err != nil || changed || usr.PswdHash != original {
		t.Fatalf("retaining valid hash = %v, %v", changed, err)
	}

	usr.Password = "synthetic-updated-password"
	if changed, err := usr.EnsurePswdHash(); err != nil || !changed || usr.PswdHash == original {
		t.Fatalf("updating stale hash = %v, %v", changed, err)
	}
	if ok, err := Argon2idVerify(usr.Password, usr.PswdHash); err != nil || !ok {
		t.Fatalf("new hash verification = %v, %v", ok, err)
	}
}

func TestUserEnsurePswdHashPreservesStateOnError(t *testing.T) {
	for _, usr := range []User{
		{Login: "alice"},
		{Login: "alice", Password: "synthetic-password", PswdHash: "invalid-hash"},
	} {
		original := usr
		if changed, err := usr.EnsurePswdHash(); err == nil || changed || usr != original {
			t.Fatalf("expected a validation error without modifying the user, got %v, %v", changed, err)
		}
	}
}
