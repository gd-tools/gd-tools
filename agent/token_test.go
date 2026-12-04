package agent

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestPasswordTokenLifecycle(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "tokens.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := TokenInit(db); err != nil {
		t.Fatal(err)
	}
	if err := CredentialInit(db); err != nil {
		t.Fatal(err)
	}
	const email = "pat@example.test"
	addToken := func(ttl time.Duration) string {
		t.Helper()
		raw, err := TokenAdd(db, email, PasswordPurpose, ttl)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}

	expired := addToken(-time.Hour)
	if _, err := TokenLookup(db, expired, PasswordPurpose); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("expired token: %v", err)
	}

	raw := addToken(time.Hour)
	if _, err := TokenLookup(db, raw, "unrelated-purpose"); !errors.Is(err, ErrTokenNotFound) {
		t.Fatalf("token for another purpose: %v", err)
	}
	if err := passwordTokenSavePassword(db, raw, "new hash"); err == nil {
		t.Fatal("reset succeeded for a missing credential")
	}
	if _, err := TokenLookup(db, raw, PasswordPurpose); err != nil {
		t.Fatalf("failed reset consumed the token: %v", err)
	}

	if _, err := db.Exec("INSERT INTO credentials (email, init_hash) VALUES (?, ?)", email, "initial hash"); err != nil {
		t.Fatal(err)
	}
	if err := passwordTokenSavePassword(db, raw, "new hash"); err != nil {
		t.Fatal(err)
	}
	if _, err := TokenLookup(db, raw, PasswordPurpose); !errors.Is(err, ErrTokenUsed) {
		t.Fatalf("consumed token: %v", err)
	}
	if err := passwordTokenSavePassword(db, raw, "unwanted hash"); err == nil {
		t.Fatal("reset token could be reused")
	}
	var initHash, userHash string
	if err := db.QueryRow("SELECT init_hash, user_hash FROM credentials WHERE email = ?", email).Scan(&initHash, &userHash); err != nil {
		t.Fatal(err)
	}
	if initHash != "initial hash" || userHash != "new hash" {
		t.Fatal("unexpected credential state after password reset and rejected reuse")
	}
}
