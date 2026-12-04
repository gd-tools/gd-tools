package password

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"golang.org/x/crypto/bcrypt"

	"github.com/gd-tools/gd-tools/layout"
)

func executePassword(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	previous := ui.Default
	t.Cleanup(func() { ui.Default = previous })
	ui.Default = ui.New(&output, io.Discard)
	cmd := PasswordCommand(layout.Test(t.TempDir()))
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return output.String(), err
}

func TestPasswordCommandRandomPassword(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		length int
	}{
		{"default", nil, 20},
		{"minimum", []string{"--length=8"}, protocol.MinLength},
		{"maximum", []string{"--length=64"}, protocol.MaxLength},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := executePassword(t, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			value, ok := strings.CutSuffix(out, "\n")
			if !ok || len(value) != tc.length {
				t.Fatalf("expected a newline-terminated password of length %d", tc.length)
			}
			for _, char := range value {
				if !strings.ContainsRune(protocol.CharSet, char) {
					t.Fatal("password contains a character outside the supported alphabet")
				}
			}
		})
	}
}

func TestPasswordCommandPassphrase(t *testing.T) {
	for _, tc := range []struct {
		flag  string
		count int
	}{
		{"--phrase", 3},
		{"--phrase=1", 1},
		{"--phrase=6", 6},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			out, err := executePassword(t, tc.flag)
			if err != nil {
				t.Fatal(err)
			}
			value, ok := strings.CutSuffix(out, "\n")
			words := strings.Split(value, "-")
			if !ok || len(words) != tc.count {
				t.Fatalf("expected a newline-terminated passphrase of %d words", tc.count)
			}
			for _, word := range words {
				if word == "" || strings.ContainsAny(word, " \t\r\n") {
					t.Fatal("passphrase contains an empty word or whitespace")
				}
			}
		})
	}
}

func TestPasswordCommandRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--length=7"}, "length must be between"},
		{[]string{"--length=65"}, "length must be between"},
		{[]string{"--length=abc"}, "invalid argument"},
		{[]string{"--phrase=0"}, "phrase word count must be between"},
		{[]string{"--phrase=7"}, "phrase word count must be between 1 and 6"},
		{[]string{"--phrase=abc"}, "invalid phrase word count"},
		{[]string{"--phrase", "4"}, "unknown command"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			out, err := executePassword(t, tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out != "" {
				t.Fatalf("error = %v, want %q with no password output (got %d bytes)", err, tc.want, len(out))
			}
		})
	}
}

func TestPasswordCommandHashes(t *testing.T) {
	out, err := executePassword(t, "--phrase=6", "--bcrypt", "--argon2id")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d output lines, want 3", len(lines))
	}
	if err := bcrypt.CompareHashAndPassword([]byte(lines[1]), []byte(lines[0])); err != nil {
		t.Fatal("bcrypt hash does not match the emitted password")
	}
	if ok, err := app.Argon2idVerify(lines[0], lines[2]); err != nil || !ok {
		t.Fatal("Argon2id hash does not match the emitted password")
	}
}

func TestPasswordCommandHashErrors(t *testing.T) {
	hashErr := errors.New("hash failed")
	for _, tc := range []struct {
		flag      string
		generator *func(string) (string, error)
		want      string
	}{
		{"--bcrypt", &generateBcrypt, "generate bcrypt hash"},
		{"--argon2id", &generateArgon2id, "generate argon2id hash"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			original := *tc.generator
			t.Cleanup(func() { *tc.generator = original })
			*tc.generator = func(string) (string, error) { return "", hashErr }
			args := []string{tc.flag}
			if tc.flag == "--argon2id" {
				args = append(args, "--bcrypt")
			}
			out, err := executePassword(t, args...)
			if out != "" {
				t.Errorf("hash failure produced %d bytes of output", len(out))
			}
			if !errors.Is(err, hashErr) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("hash error = %v, want %q wrapping %v", err, tc.want, hashErr)
			}
		})
	}
}
