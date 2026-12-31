package acme

import (
	"crypto/tls"
	"crypto/x509"
	"slices"
	"time"

	"github.com/gd-tools/gd-tools/ui"
)

const RenewalPeriod = 30 * 24 * time.Hour

// ValidCertificate checks the key pair, validity period and domain names.
func ValidCertificate(certPEM, keyPEM []byte, domains []string) bool {
	for _, domain := range domains {
		ui.Debug("certificate request: %q", domain)
	}

	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return false
	}

	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return false
	}

	for _, domain := range cert.DNSNames {
		ui.Debug("current certificate: %q", domain)
	}

	now := time.Now()
	if now.Before(cert.NotBefore) ||
		cert.NotAfter.Before(now.Add(RenewalPeriod)) {
		return false
	}

	if len(cert.DNSNames) != len(domains) {
		return false
	}

	for _, domain := range domains {
		if !slices.Contains(cert.DNSNames, domain) {
			return false
		}
		if err := cert.VerifyHostname(domain); err != nil {
			return false
		}
	}

	return true
}
