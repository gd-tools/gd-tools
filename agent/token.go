package agent

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	PasswordTokenURL  = "/password/token"
	PasswordTokenPage = "mail/pages/password/token.html"
)

var (
	ErrTokenNotFound = errors.New("token not found")
	ErrTokenUsed     = errors.New("token already used")
	ErrTokenExpired  = errors.New("token expired")
)

type Token struct {
	HashValue string
	Email     string
	Purpose   string
	SentAt    time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
}

func TokenInit(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS tokens (
			hash_value TEXT PRIMARY KEY,
			email      TEXT NOT NULL,
			purpose    TEXT NOT NULL,
			sent_at    INTEGER NOT NULL,
			expires_at INTEGER NOT NULL,
			used_at    INTEGER
		);

		CREATE INDEX IF NOT EXISTS idx_tokens_email
			ON tokens(email);

		CREATE INDEX IF NOT EXISTS idx_tokens_purpose
			ON tokens(purpose);

		CREATE INDEX IF NOT EXISTS idx_tokens_expires_at
			ON tokens(expires_at);
	`)
	if err != nil {
		return fmt.Errorf("failed to initialize tokens table: %w", err)
	}

	return nil
}

func TokenAdd(db *sql.DB, email, purpose string, ttl time.Duration) (string, error) {
	email = strings.TrimSpace(email)
	purpose = strings.TrimSpace(purpose)

	if email == "" {
		return "", fmt.Errorf("missing email")
	}

	if purpose == "" {
		return "", fmt.Errorf("missing token purpose")
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return "", fmt.Errorf("invalid email address: %w", err)
	}

	raw, err := tokenRandom()
	if err != nil {
		return "", err
	}

	now := time.Now()
	hash := TokenHash(raw)

	_, err = db.Exec(`
		INSERT INTO tokens (
			hash_value,
			email,
			purpose,
			sent_at,
			expires_at
		) VALUES (?, ?, ?, ?, ?)
	`,
		hash,
		addr.Address,
		purpose,
		now.Unix(),
		now.Add(ttl).Unix(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to insert token: %w", err)
	}

	return raw, nil
}

func TokenLookup(db *sql.DB, raw, purpose string) (*Token, error) {
	raw = strings.TrimSpace(raw)
	purpose = strings.TrimSpace(purpose)

	if raw == "" {
		return nil, ErrTokenNotFound
	}

	if purpose == "" {
		return nil, fmt.Errorf("missing token purpose")
	}

	token, err := tokenLoad(db, TokenHash(raw), purpose)
	if err != nil {
		return nil, err
	}

	if token.UsedAt != nil {
		return nil, ErrTokenUsed
	}

	if !token.ExpiresAt.After(time.Now()) {
		return nil, ErrTokenExpired
	}

	return token, nil
}

func tokenLoad(db *sql.DB, hash, purpose string) (*Token, error) {
	row := db.QueryRow(`
		SELECT
			hash_value,
			email,
			purpose,
			sent_at,
			expires_at,
			used_at
		FROM tokens
		WHERE hash_value = ?
		  AND purpose = ?
	`, hash, purpose)

	var token Token
	var sentAt int64
	var expiresAt int64
	var usedAt sql.NullInt64

	err := row.Scan(
		&token.HashValue,
		&token.Email,
		&token.Purpose,
		&sentAt,
		&expiresAt,
		&usedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	token.SentAt = time.Unix(sentAt, 0)
	token.ExpiresAt = time.Unix(expiresAt, 0)

	if usedAt.Valid {
		t := time.Unix(usedAt.Int64, 0)
		token.UsedAt = &t
	}

	return &token, nil
}

func tokenRandom() (string, error) {
	buf := make([]byte, 16)

	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to create token: %w", err)
	}

	return hex.EncodeToString(buf), nil
}

func TokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (sm *SessionManager) ServePasswordToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawToken := strings.TrimSpace(r.PathValue("id"))
		if rawToken == "" {
			FlashFailure(w, resetLinkIncomplete)
			http.Redirect(w, r, PasswordResetURL, http.StatusSeeOther)
			return
		}

		db, err := sql.Open("sqlite", sm.Layout.VmailPath("dovecot", CredentialsDatabase))
		if err != nil {
			log.Printf("ERROR: open token database: %v", err)
			sm.serveError(w, r, internalError, http.StatusInternalServerError)
			return
		}
		defer db.Close()

		db.SetMaxOpenConns(1)

		if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
			log.Printf("ERROR: configure token database: %v", err)
			sm.serveError(w, r, internalError, http.StatusInternalServerError)
			return
		}

		if _, err := TokenLookup(db, rawToken, PasswordPurpose); err != nil {
			FlashFailure(w, resetLinkInvalid)
			http.Redirect(w, r, PasswordResetURL, http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			page := Page{
				PageTitle: titleReset,
			}
			sm.ServePage(w, r, PasswordTokenPage, page)

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				FlashFailure(w, resetFormInvalid)
				http.Redirect(w, r, PasswordResetURL, http.StatusSeeOther)
				return
			}

			newPassword := r.FormValue("new_password")
			confirmPassword := r.FormValue("confirm_password")

			page := Page{
				PageTitle: titleReset,
			}

			if message := validateNewPassword(newPassword, confirmPassword); message != "" {
				page.Message = &Message{
					Type: MessageFailure,
					ID:   message,
				}
				sm.ServePage(w, r, PasswordTokenPage, page)
				return
			}

			hash, err := protocol.Argon2id(newPassword)
			if err == nil {
				err = passwordTokenSavePassword(db, rawToken, hash)
			}
			if err != nil {
				log.Printf("ERROR: save password by token: %v", err)
				page.Message = &Message{
					Type: MessageFailure,
					ID:   resetPasswordNotSaved,
				}
				sm.ServePage(w, r, PasswordTokenPage, page)
				return
			}

			FlashSuccess(w, resetPasswordChanged)
			http.Redirect(w, r, "/login", http.StatusSeeOther)

		default:
			sm.serveError(w, r, methodNotAllowed, http.StatusMethodNotAllowed)
		}
	}
}

func passwordTokenSavePassword(db *sql.DB, rawToken, hash string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin password reset transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().Unix()

	var email string
	err = tx.QueryRow(`
		SELECT email FROM tokens
		WHERE hash_value = ?
		  AND purpose = ?
		  AND used_at IS NULL
		  AND expires_at > ?
	`, TokenHash(rawToken), PasswordPurpose, now).Scan(&email)
	if err != nil {
		return fmt.Errorf("load reset token: %w", err)
	}

	result, err := tx.Exec("UPDATE credentials SET user_hash = ? WHERE email = ?", hash, email)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect password update: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("credential not found for %s", email)
	}

	result, err = tx.Exec(`
		UPDATE tokens SET used_at = ?
		WHERE hash_value = ?
		  AND purpose = ?
		  AND used_at IS NULL
		  AND expires_at > ?
	`, now, TokenHash(rawToken), PasswordPurpose, now)
	if err != nil {
		return fmt.Errorf("consume reset token: %w", err)
	}

	rows, err = result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect token update: %w", err)
	}
	if rows != 1 {
		return ErrTokenUsed
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset: %w", err)
	}

	return nil
}
