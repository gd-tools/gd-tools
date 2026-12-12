package agent

import (
	"database/sql"
	"os"
	"os/user"
	"strconv"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/afero"
)

func testCredentialLayout(t *testing.T, credentials []protocol.Credential) *layout.Layout {
	t.Helper()
	lyt := layout.Test(t.TempDir())
	// SQLite opens the database by filename.
	lyt.FS = afero.NewOsFs()
	if err := lyt.MkdirAll(lyt.VmailPath("dovecot"), 0o700); err != nil {
		t.Fatal(err)
	}
	withUserLookup(t, func(string) (*user.User, error) { return &user.User{Uid: strconv.Itoa(os.Getuid())}, nil })
	withGroupLookup(t, func(string) (*user.Group, error) { return &user.Group{Gid: strconv.Itoa(os.Getgid())}, nil })
	if err := Dispatch(lyt, &protocol.Request{Credentials: credentials}, &protocol.Response{}); err != nil {
		t.Fatal(err)
	}
	return lyt
}

func TestReconcileDovecotLogins(t *testing.T) {
	keep := protocol.Credential{Email: "keep@example.test", Value: "initial"}
	remove := protocol.Credential{Email: "remove@example.test", Value: "old"}
	lyt := testCredentialLayout(t, []protocol.Credential{keep, remove})
	path := lyt.MailboxesPath("example.test", "remove", "Maildir", "cur", "message")
	if _, err := resource.SaveFile(lyt.FS, path, []byte("preserved")); err != nil {
		t.Fatal(err)
	}
	if err := CredentialChange(lyt, keep.Email, "user-hash"); err != nil {
		t.Fatal(err)
	}
	deploy := func(creds []protocol.Credential) error {
		return Dispatch(lyt, &protocol.Request{Credentials: creds}, &protocol.Response{})
	}
	check := func(email string, want bool) {
		t.Helper()
		if got, err := credentialExists(lyt, email); err != nil || got != want {
			t.Fatalf("login %s = %t, %v", email, got, err)
		}
	}
	if err := deploy(nil); err != nil {
		t.Fatal(err)
	}
	check(remove.Email, true)
	keep.Value = "updated"
	for range 2 {
		if err := deploy([]protocol.Credential{keep}); err != nil {
			t.Fatal(err)
		}
		check(remove.Email, false)
		check(keep.Email, true)
	}
	duplicate := protocol.Credential{Email: "KEEP@example.test", Value: "conflict"}
	if err := deploy([]protocol.Credential{remove, duplicate, keep}); err == nil {
		t.Fatal("accepted conflicting logins")
	}
	check(remove.Email, false)
	db, err := sql.Open("sqlite", lyt.VmailPath("dovecot", CredentialsDatabase))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var initHash, userHash string
	if err := db.QueryRow("SELECT init_hash,user_hash FROM credentials WHERE email=?", keep.Email).Scan(&initHash, &userHash); err != nil || initHash != "updated" || userHash != "user-hash" {
		t.Fatal("remaining account hashes changed unexpectedly")
	}
	if err := deploy([]protocol.Credential{}); err != nil {
		t.Fatal(err)
	}
	check(keep.Email, false)
	if data, err := lyt.ReadFile(path); err != nil || string(data) != "preserved" {
		t.Fatal("mailbox data changed")
	}
}
