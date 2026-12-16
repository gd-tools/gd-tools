package resource

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gd-tools/gd-tools/acme"
	"github.com/go-acme/lego/v4/certcrypto"
)

const (
	CertificatesDir    = "certificates"
	CertificateFile    = "fullchain.pem"
	CertificateKeyFile = "privkey.pem"
)

// EnsureCertificate obtains or renews a certificate if necessary.
// The first domain determines the certificate directory.
func (org *Organization) EnsureCertificate(provider string, domains ...string) error {
	if org == nil {
		panic("missing Organization in EnsureCertificate()")
	}
	if org.Layout == nil {
		panic("missing Layout in EnsureCertificate()")
	}

	if len(domains) == 0 {
		return fmt.Errorf("missing domains in certificate request")
	}

	dir := filepath.Join(CertificatesDir, domains[0])
	certPath := filepath.Join(dir, CertificateFile)
	keyPath := filepath.Join(dir, CertificateKeyFile)

	certPEM, certErr := org.Layout.ReadFile(certPath)
	keyPEM, keyErr := org.Layout.ReadFile(keyPath)

	if certErr != nil && !os.IsNotExist(certErr) {
		return certErr
	}
	if keyErr != nil && !os.IsNotExist(keyErr) {
		return keyErr
	}

	if certErr == nil && keyErr == nil {
		if acme.ValidCertificate(certPEM, keyPEM, domains) {
			return nil
		}
	}

	if provider == "" {
		provider = org.Provider
	}

	var token string
	switch provider {
	case "cloudflare":
		token = org.CloudflareKey
	case "hetzner":
		token = org.HetznerKey
	case "ionos":
		token = org.IonosKey
	default:
		return fmt.Errorf("unsupported ACME DNS provider %q", provider)
	}

	key, err := certcrypto.ParsePEMPrivateKey([]byte(org.ACMEAccountKey))
	if err != nil {
		return fmt.Errorf("parse ACME account key: %w", err)
	}

	cert, err := acme.GetCertificate(provider, token, org.AdminEmail(), domains, key)
	if err != nil {
		return fmt.Errorf("obtain certificate for %q: %w", domains[0], err)
	}

	if !acme.ValidCertificate(cert.Certificate, cert.PrivateKey, domains) {
		return fmt.Errorf("obtained invalid certificate for %q", domains[0])
	}

	if err := org.Layout.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	if err := org.Layout.WriteFile(certPath, cert.Certificate, 0o644); err != nil {
		return err
	}
	if err := org.Layout.WriteFile(keyPath, cert.PrivateKey, 0o600); err != nil {
		return err
	}

	return nil
}
