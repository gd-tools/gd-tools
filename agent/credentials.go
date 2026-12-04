package agent

import (
	"database/sql"
	"fmt"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	_ "modernc.org/sqlite"
)

const (
	CredentialsDatabase = "auth.sqlite"
)

// CredentialInit initializes the credentials table.
func CredentialInit(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS credentials (
			email     TEXT PRIMARY KEY COLLATE NOCASE,
			init_hash TEXT NOT NULL,
			user_hash TEXT
		)
	`)
	if err != nil {
		return fmt.Errorf("initialize credentials: %w", err)
	}

	return nil
}

// CredentialsHandler installs the initial Dovecot password hashes.
func CredentialsHandler(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if req == nil {
		return fmt.Errorf("missing Request in CredentialsHandler()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in CredentialsHandler()")
	}

	path := lyt.VmailPath("dovecot", CredentialsDatabase)

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("open credentials database: %w", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return fmt.Errorf("configure SQLite: %w", err)
	}

	if err := CredentialInit(db); err != nil {
		return err
	}

	uid, err := LookupUID("www-data")
	if err != nil {
		return fmt.Errorf("lookup www-data: %w", err)
	}
	gid, err := LookupGID("dovecot")
	if err != nil {
		return fmt.Errorf("lookup dovecot: %w", err)
	}
	if err := lyt.FS.Chown(path, uid, gid); err != nil {
		return fmt.Errorf("chown %q: %w", path, err)
	}
	if err := lyt.Chmod(path, 0o660); err != nil {
		return fmt.Errorf("chmod credentials: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin credentials transaction: %w", err)
	}
	defer tx.Rollback()

	count := 0

	for _, cred := range req.Credentials {
		result, err := tx.Exec(`
			INSERT INTO credentials (email, init_hash)
			VALUES (?, ?)
			ON CONFLICT(email) DO UPDATE SET
				init_hash = excluded.init_hash
			WHERE credentials.init_hash <> excluded.init_hash
		`, cred.Email, cred.Value)
		if err != nil {
			return fmt.Errorf("store credential for %s: %w", cred.Email, err)
		}

		num, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("inspect credential update: %w", err)
		}
		count += int(num)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit credentials: %w", err)
	}

	if count > 0 {
		resp.Infof("[do] %d dovecot password(s) have been updated", count)
	} else {
		resp.Infof("[ok] dovecot passwords are up to date")
	}

	return nil
}

// CredentialChange updates the user's password hash.
func CredentialChange(lyt *layout.Layout, email, hash string) error {
	db, err := sql.Open("sqlite", lyt.VmailPath("dovecot", CredentialsDatabase))
	if err != nil {
		return fmt.Errorf("open credentials database: %w", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return fmt.Errorf("configure SQLite: %w", err)
	}

	result, err := db.Exec("UPDATE credentials SET user_hash = ? WHERE email = ?", hash, email)
	if err != nil {
		return fmt.Errorf("update credential: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("credential not found: %s", email)
	}

	return nil
}

// CredentialVerify checks a password against both stored hashes.
func CredentialVerify(lyt *layout.Layout, email, password string) (bool, error) {
	db, err := sql.Open("sqlite", lyt.VmailPath("dovecot", CredentialsDatabase))
	if err != nil {
		return false, fmt.Errorf("open credentials database: %w", err)
	}
	defer db.Close()

	var initHash string
	var userHash sql.NullString

	err = db.QueryRow("SELECT init_hash, user_hash FROM credentials WHERE email = ?", email).Scan(&initHash, &userHash)
	if err != nil {
		return false, fmt.Errorf("load credentials: %w", err)
	}

	if userHash.Valid {
		ok, err := app.Argon2idVerify(password, userHash.String)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}

	return app.Argon2idVerify(password, initHash)
}
