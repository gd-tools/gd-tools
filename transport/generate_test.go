package transport

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	tr, err := Generate("mail.example.com")
	if err != nil {
		t.Fatal(err)
	}

	// All stored values must be PEM text.
	for name, value := range map[string]string{
		"CAKey":     tr.CAKey,
		"CACrt":     tr.CACrt,
		"ClientKey": tr.ClientKey,
		"ClientCrt": tr.ClientCrt,
		"AgentKey":  tr.AgentKey,
		"AgentCrt":  tr.AgentCrt,
	} {
		if !strings.HasPrefix(value, "-----BEGIN ") {
			t.Errorf("%s is not PEM", name)
		}
	}

	// Certificates must be valid X.509 PEM.
	for name, value := range map[string]string{
		"CACrt":     tr.CACrt,
		"ClientCrt": tr.ClientCrt,
		"AgentCrt":  tr.AgentCrt,
	} {
		block, rest := pem.Decode([]byte(value))
		if block == nil {
			t.Fatalf("%s: cannot decode PEM", name)
		}
		if len(rest) != 0 {
			t.Errorf("%s: unexpected data after PEM block", name)
		}
		if block.Type != "CERTIFICATE" {
			t.Errorf("%s: unexpected PEM type %q", name, block.Type)
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			t.Errorf("%s: invalid certificate: %v", name, err)
		}
	}

	// JSON must contain the PEM itself, not base64-encoded PEM.
	data, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), `-----BEGIN CERTIFICATE-----\n`) {
		t.Error("JSON does not contain PEM certificate text")
	}
	if !strings.Contains(string(data), `-----BEGIN PRIVATE KEY-----\n`) {
		t.Error("JSON does not contain PEM private key text")
	}
}
