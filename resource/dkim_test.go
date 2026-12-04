package resource

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
)

func TestGenerateDKIMMatchesPublicAndPrivateKeys(t *testing.T) {
	entry, err := GenerateDKIM("")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(entry.PrivKey)
	if block == nil || entry.Selector != DefaultSelector {
		t.Fatal("invalid DKIM identity")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	public, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(entry.PubValue, "k=rsa; p="))
	if err != nil {
		t.Fatal(err)
	}
	want, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil || !bytes.Equal(public, want) {
		t.Fatal("public DKIM record does not match the private key")
	}
	dom := Domain{DomName: "example.test", DKIMs: []DKIM{*entry}}
	if err := dom.SetLocalDKIM(); err != nil || len(dom.DKIMs) != 1 {
		t.Fatalf("existing DKIM key was not reused: %v", err)
	}
	if selector, _, err := dom.GetLocalDKIM(); err != nil || selector != DefaultSelector {
		t.Errorf("local selector = %q, %v", selector, err)
	}
}
