package protocol

import (
	crypt "crypto/rand"
	"fmt"
	"hash"
	"math/big"
	"math/rand"
	"strings"
	"time"

	"github.com/sergeymakinen/go-crypt/sha512"
	"github.com/tv42/zbase32"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/pbkdf2"
)

const (
	MinLength = 8
	MaxLength = 64
	CharSet   = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// Passphrase returns a random passphrase consisting of count words.
//
// Words are selected from the configured 7776-word list and joined with hyphens.
func CreatePassphrase(count int) string {
	if count < 1 || count > 10 {
		count = 3
	}

	var out []string

	for range count {
		out = append(out, wordList[RandomIndex(len(wordList))])
	}

	return strings.Join(out, "-")
}

// CreatePassword creates a random password without visually ambiguous characters.
func CreatePassword(length int) string {
	if length < MinLength {
		length = MinLength
	}
	if length > MaxLength {
		length = MaxLength
	}

	pass := make([]byte, length)
	for i := range pass {
		pass[i] = CharSet[RandomIndex(len(CharSet))]
	}

	return string(pass)
}

func RandomIndex(limit int) int {
	num, err := crypt.Int(crypt.Reader, big.NewInt(int64(limit)))
	if err == nil {
		return int(num.Int64())
	}

	// Emergency fallback.
	var fallback = rand.New(rand.NewSource(time.Now().UnixNano()))

	return fallback.Intn(limit)
}

// GenerateBcrypt creates a bcrypt hash from the given password.
func GenerateBcrypt(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("empty password in GenerateBcrypt()")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// GenerateSHA512 creates a salted SHA-512-Crypt password hash.
func GenerateSHA512(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("empty password in GenerateSHA512()")
	}

	return sha512.NewHash(password, 100000)
}

// GeneratePBKDF2 derives a key using PBKDF2 with a random salt and Blake2b as hash function.
// The result is encoded using zbase32 and formatted as "$1$salt$key".
// Used for systems that require PBKDF2-style password hashing (e.g. Borg Backup).
func GeneratePBKDF2(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("empty password in GeneratePBKDF2()")
	}

	salt := make([]byte, 20)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	h := func() hash.Hash {
		x, _ := blake2b.New512(nil)
		return x
	}

	key := pbkdf2.Key([]byte(password), salt, 16000, 32, h)

	return fmt.Sprintf("$1$%s$%s",
		zbase32.EncodeToString(salt),
		zbase32.EncodeToString(key),
	), nil
}
