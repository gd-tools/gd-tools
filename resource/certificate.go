package resource

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/acme"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/spf13/cobra"
)

const (
	CertificatesDir    = "certificates"
	CertificateFile    = "fullchain.pem"
	CertificateKeyFile = "privkey.pem"
)

// CertificateNames returns the names of all locally stored certificates.
func (org *Organization) CertificateNames() ([]string, error) {
	entries, err := org.Layout.ReadDir(CertificatesDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}

	return names, nil
}

// ReadCertificate reads the leaf certificate for a FQDN.
func (org *Organization) ReadCertificate(fqdn string) (*x509.Certificate, error) {
	path := filepath.Join(CertificatesDir, fqdn, CertificateFile)

	data, err := org.Layout.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("invalid certificate in %q", path)
	}

	return x509.ParseCertificate(block.Bytes)
}

// CollectCertificates scans the local certificates.
func (org *Organization) CollectCertificates() ([]string, error) {
	if org == nil {
		panic("missing Organization in CollectCertificates()")
	}

	names, err := org.CertificateNames()
	if err != nil {
		return nil, err
	}

	type certRow struct {
		Domain   string
		NotAfter time.Time
		SAN      string
	}

	var rows []certRow
	width := len("DOMAIN")

	for _, fqdn := range names {
		cert, err := org.ReadCertificate(fqdn)
		if err != nil {
			return nil, err
		}

		rows = append(rows, certRow{
			Domain:   fqdn,
			NotAfter: cert.NotAfter,
			SAN:      strings.Join(cert.DNSNames, ", "),
		})

		width = max(width, len(fqdn))
	}

	if len(rows) == 0 {
		return nil, nil
	}

	// Sort by expiry (soonest last), then by domain.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].NotAfter.Equal(rows[j].NotAfter) {
			return rows[i].Domain < rows[j].Domain
		}
		return rows[i].NotAfter.After(rows[j].NotAfter)
	})

	var bld protocol.Builder
	now := time.Now()
	for _, row := range rows {
		days := int(row.NotAfter.Sub(now).Hours() / 24)
		bld.Addf("%-*s (%2d days) %s", width, row.Domain, days, row.SAN)
	}

	return bld.Lines(), nil
}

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

func (org *Organization) CompleteCertificates(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteCertificates()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	if len(args) == 0 {
		certificates, err := org.CertificateNames()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		for _, fqdn := range certificates {
			if strings.HasPrefix(fqdn, toComplete) {
				names = append(names, fqdn)
			}
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
