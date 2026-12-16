package acme

import (
	"crypto/tls"
	"crypto/x509"
	"time"
)

const RenewalPeriod = 30 * 24 * time.Hour

// ValidCertificate checks the key pair, validity period and domain names.
func ValidCertificate(certPEM, keyPEM []byte, domains []string) bool {
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return false
	}

	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return false
	}

	now := time.Now()
	if now.Before(cert.NotBefore) ||
		cert.NotAfter.Before(now.Add(RenewalPeriod)) {
		return false
	}

	for _, domain := range domains {
		if err := cert.VerifyHostname(domain); err != nil {
			return false
		}
	}

	return true
}
