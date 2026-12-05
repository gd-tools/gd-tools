package protocol

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const argon2idVersion = "v=19"

// Argon2id generates a PHC-formatted hash compatible with Dovecot.
// Example output:
// $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>
func Argon2id(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("empty password in Argon2id()")
	}

	// Parameters (good baseline)
	const (
		time    uint32 = 3
		memory  uint32 = 64 * 1024 // 64 MB
		threads uint8  = 2
		keyLen  uint32 = 32
		saltLen        = 16
	)

	// Generate random salt
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key
	hash := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)

	// Base64 encode without padding (PHC standard)
	b64 := base64.RawStdEncoding
	saltB64 := b64.EncodeToString(salt)
	hashB64 := b64.EncodeToString(hash)

	// Build PHC string
	result := fmt.Sprintf(
		"$argon2id$%s$m=%d,t=%d,p=%d$%s$%s",
		argon2idVersion, memory, time, threads,
		saltB64, hashB64,
	)

	return result, nil
}

// Argon2idVerify verifies a password against a PHC-formatted Argon2id hash.
func Argon2idVerify(password, encodedHash string) (bool, error) {
	parsed, err := parseArgon2id(encodedHash)
	if err != nil {
		return false, err
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		parsed.salt,
		parsed.time,
		parsed.memory,
		parsed.threads,
		uint32(len(parsed.hash)),
	)

	if subtle.ConstantTimeCompare(actualHash, parsed.hash) != 1 {
		return false, nil
	}

	return true, nil
}

type argon2idHash struct {
	memory, time uint32
	threads      uint8
	salt, hash   []byte
}

func parseArgon2id(encodedHash string) (argon2idHash, error) {
	var parsed argon2idHash
	// Bound the work before decoding or using parameters from stored hashes.
	const (
		expectedParts = 6
		maxEncodedLen = 256
		maxMemoryKiB  = 128 * 1024
		maxPasses     = 6
		maxThreads    = 8
		minSaltLen    = 8
		maxSaltLen    = 64
		minHashLen    = 16
		maxHashLen    = 64
	)

	if len(encodedHash) > maxEncodedLen {
		return parsed, fmt.Errorf("argon2id hash encoding is too long")
	}

	parts := strings.Split(encodedHash, "$")
	if len(parts) != expectedParts || parts[0] != "" {
		return parsed, fmt.Errorf("invalid argon2id hash format")
	}

	if parts[1] != "argon2id" {
		return parsed, fmt.Errorf("unsupported algorithm %q", parts[1])
	}
	if parts[2] != argon2idVersion {
		return parsed, fmt.Errorf("unsupported argon2id version")
	}

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &parsed.memory, &parsed.time, &parsed.threads); err != nil {
		return parsed, fmt.Errorf("invalid argon2 parameters: %w", err)
	}

	if parts[3] != fmt.Sprintf("m=%d,t=%d,p=%d", parsed.memory, parsed.time, parsed.threads) {
		return parsed, fmt.Errorf("invalid argon2 parameters")
	}
	if parsed.time < 1 || parsed.time > maxPasses || parsed.threads < 1 || parsed.threads > maxThreads ||
		parsed.memory < 8*uint32(parsed.threads) || parsed.memory > maxMemoryKiB {
		return parsed, fmt.Errorf("argon2id parameters out of range")
	}

	b64 := base64.RawStdEncoding.Strict()

	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return parsed, fmt.Errorf("invalid salt: %w", err)
	}

	expectedHash, err := b64.DecodeString(parts[5])
	if err != nil {
		return parsed, fmt.Errorf("invalid hash: %w", err)
	}

	if len(salt) < minSaltLen || len(salt) > maxSaltLen {
		return parsed, fmt.Errorf("argon2id salt length out of range")
	}
	if len(expectedHash) < minHashLen || len(expectedHash) > maxHashLen {
		return parsed, fmt.Errorf("argon2id hash length out of range")
	}

	parsed.salt, parsed.hash = salt, expectedHash
	return parsed, nil
}
