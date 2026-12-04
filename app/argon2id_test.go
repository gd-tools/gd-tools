package app

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestArgon2idVerifiesPasswordAndUsesFreshSalt(t *testing.T) {
	const password = "synthetic-password"
	first, err := Argon2id(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Argon2id(password)
	if err != nil {
		t.Fatal(err)
	}
	firstParts := strings.Split(first, "$")
	secondParts := strings.Split(second, "$")
	if len(firstParts) != 6 || len(secondParts) != 6 || firstParts[1] != "argon2id" || firstParts[2] != "v=19" {
		t.Fatal("expected PHC-formatted Argon2id hashes")
	}
	if firstParts[4] == secondParts[4] {
		t.Fatal("independent hashes reused their salt")
	}
	for _, hash := range []string{first, second} {
		if ok, err := Argon2idVerify(password, hash); err != nil || !ok {
			t.Fatalf("correct password was not accepted: %v", err)
		}
	}
	if ok, err := Argon2idVerify("wrong-password", first); err != nil || ok {
		t.Fatalf("wrong-password verification = %v, %v", ok, err)
	}
}

func TestArgon2idRejectsEmptyPassword(t *testing.T) {
	if hash, err := Argon2id(""); err == nil || hash != "" {
		t.Fatal("expected an error and no hash")
	}
}

func TestArgon2idVerifyRejectsMalformedEncoding(t *testing.T) {
	for _, tt := range []struct {
		name, hash, want string
	}{
		{"missing fields", "not-a-phc-string", "invalid argon2id hash format"},
		{"wrong algorithm", "$unknown$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA", "unsupported algorithm"},
		{"invalid parameters", "$argon2id$v=19$m=bad,t=3,p=2$c2FsdA$aGFzaA", "invalid argon2 parameters"},
		{"invalid salt encoding", "$argon2id$v=19$m=65536,t=3,p=2$!$aGFzaA", "invalid salt"},
		{"invalid hash encoding", "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$!", "invalid hash"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := (User{Login: "alice", Password: "synthetic-password", PswdHash: tt.hash}).ValidatePasswordData(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("structural validation = %v, want %q", err, tt.want)
			}
			ok, err := Argon2idVerify("synthetic-password", tt.hash)
			if ok || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("verification = %v, %v, want %q", ok, err, tt.want)
			}
		})
	}
}

func TestArgon2idVerifyRejectsUnsupportedHashInputs(t *testing.T) {
	encode := base64.RawStdEncoding.EncodeToString
	salt := encode([]byte("synthetic-salt"))
	hash := encode(make([]byte, 32))
	for _, tt := range []struct {
		name    string
		encoded string
		want    string
	}{
		{"unsupported version", "$argon2id$v=16$m=65536,t=3,p=2$" + salt + "$" + hash, "unsupported argon2id version"},
		{"noncanonical parameter format", "$argon2id$v=19$m=65536,t=3,p=2,extra=1$" + salt + "$" + hash, "invalid argon2 parameters"},
		{"zero passes", "$argon2id$v=19$m=65536,t=0,p=2$" + salt + "$" + hash, "parameters out of range"},
		{"too many passes", "$argon2id$v=19$m=65536,t=7,p=2$" + salt + "$" + hash, "parameters out of range"},
		{"zero threads", "$argon2id$v=19$m=65536,t=3,p=0$" + salt + "$" + hash, "parameters out of range"},
		{"too many threads", "$argon2id$v=19$m=65536,t=3,p=9$" + salt + "$" + hash, "parameters out of range"},
		{"not enough memory for threads", "$argon2id$v=19$m=15,t=3,p=2$" + salt + "$" + hash, "parameters out of range"},
		{"too much memory", "$argon2id$v=19$m=131073,t=3,p=2$" + salt + "$" + hash, "parameters out of range"},
		{"short salt", "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$" + hash, "salt length out of range"},
		{"long salt", "$argon2id$v=19$m=65536,t=3,p=2$" + encode(make([]byte, 65)) + "$" + hash, "salt length out of range"},
		{"empty hash", "$argon2id$v=19$m=65536,t=3,p=2$" + salt + "$", "hash length out of range"},
		{"long hash", "$argon2id$v=19$m=65536,t=3,p=2$" + salt + "$" + encode(make([]byte, 65)), "hash length out of range"},
		{"oversized encoding", strings.Repeat("A", 257), "hash encoding is too long"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := (User{Login: "alice", Password: "synthetic-password", PswdHash: tt.encoded}).ValidatePasswordData(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("structural validation = %v, want %q", err, tt.want)
			}
			ok, err := Argon2idVerify("synthetic-password", tt.encoded)
			if ok || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("verification = %v, %v, want %q", ok, err, tt.want)
			}
		})
	}
}
