package resource

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
)

const (
	DefaultSelector = "gd-tools-1"
)

type DKIM struct {
	Selector string `json:"selector"`
	CNAME    string `json:"cname"`
	PrivKey  []byte `json:"priv_key"`
	PubValue string `json:"pub_value"`
}

func ParseDKIMName(value string) (selector, domain string, err error) {
	selector, domain, found := strings.Cut(value, "._domainkey.")
	if !found || selector == "" || domain == "" {
		return "", "", fmt.Errorf("invalid DKIM record name %q", value)
	}

	return selector, strings.TrimSuffix(domain, "."), nil
}

func GenerateDKIM(selector string) (*DKIM, error) {
	if selector == "" {
		selector = DefaultSelector
	}

	dkim := DKIM{
		Selector: selector,
	}

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate DKIM key: %w", err)
	}
	privData := x509.MarshalPKCS1PrivateKey(privKey)
	privBlk := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privData}
	dkim.PrivKey = pem.EncodeToMemory(privBlk)

	pubDER, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DKIM value: %w", err)
	}
	dkim.PubValue = "k=rsa; p=" + base64.StdEncoding.EncodeToString(pubDER)

	return &dkim, nil
}

func (dom *Domain) SetLocalDKIM() error {
	if dom == nil {
		panic("missing Domain in SetLocalDKIM()")
	}

	if dkim, ok := dom.HasDKIM(DefaultSelector); ok {
		ui.Verified(fmt.Sprintf("local DKIM %q exists in %s", dkim.Selector, dom.DomainName))
		return nil
	}

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate private key for %s: %w", dom.DomainName, err)
	}
	privData := x509.MarshalPKCS1PrivateKey(privKey)
	privBlk := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privData}
	privValue := pem.EncodeToMemory(privBlk)

	pubDER, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		return fmt.Errorf("failed to marshal public key for %s: %w", dom.DomainName, err)
	}
	pubValue := "k=rsa; p=" + base64.StdEncoding.EncodeToString(pubDER)

	ui.Action(fmt.Sprintf("adding local DKIM %q to %s", DefaultSelector, dom.DomainName))
	dkim := DKIM{
		Selector: DefaultSelector,
		PrivKey:  privValue,
		PubValue: pubValue,
	}
	dom.DKIMs = append([]DKIM{dkim}, dom.DKIMs...)

	return nil
}

func (dom *Domain) GetLocalSelector() (string, error) {
	if dom == nil {
		panic("missing Domain in GetLocalSelector()")
	}

	if len(dom.DKIMs) < 1 {
		return "", fmt.Errorf("domain %q has no DKIM", dom.DomainName)
	}
	if dom.DKIMs[0].Selector == "" {
		return "", fmt.Errorf("domain %q has no local DKIM", dom.DomainName)
	}

	return dom.DKIMs[0].Selector, nil
}

func (dom *Domain) GetLocalDKIM() (string, []byte, error) {
	if dom == nil {
		panic("missing Domain in GetLocalDKIM()")
	}

	selector, err := dom.GetLocalSelector()
	if err != nil {
		return "", nil, err
	}

	return selector, []byte(dom.DKIMs[0].PrivKey), nil
}

func (dom *Domain) HasDKIM(value string) (*DKIM, bool) {
	if dom == nil {
		panic("missing Domain in HasDKIM()")
	}

	for _, dkim := range dom.DKIMs {
		if strings.Contains(dkim.Selector, value) {
			return &dkim, true
		}
		if strings.Contains(dkim.CNAME, value) {
			return &dkim, true
		}
	}

	return nil, false
}
