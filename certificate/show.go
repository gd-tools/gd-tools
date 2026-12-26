package certificate

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showCertificateDescribe = `Show an existing TLS certificate.

Without an argument, list all locally stored certificates with their
remaining validity in days and subject alternative names.

With a FQDN, display detailed information about the certificate.`

func ShowCertificateCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "certificate [fqdn]",
		Short: "Show an existing TLS certificate, or list all",
		Long:  showCertificateDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showCertificateRun(args)
		},
		ValidArgsFunction: org.CompleteCertificates,
	}

	return cmd
}

func showCertificateRun(args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		certs, err := org.CollectCertificates()
		if err != nil {
			return err
		}

		if len(certs) > 0 {
			for _, cert := range certs {
				ui.Printf("  %s\n", cert)
			}
		}

		return nil
	}

	fqdn := args[0]
	cert, err := org.ReadCertificate(fqdn)
	if err != nil {
		return err
	}

	dir := filepath.Join(resource.CertificatesDir, fqdn)
	certPath := filepath.Join(dir, resource.CertificateFile)
	keyPath := filepath.Join(dir, resource.CertificateKeyFile)

	ui.Printf("FQDN:                 %s\n", fqdn)
	ui.Printf("Subject:              %s\n", cert.Subject)
	ui.Printf("Issuer:               %s\n", cert.Issuer)
	ui.Printf("Serial number:        %X\n", cert.SerialNumber)
	ui.Printf("Not before:           %s\n", cert.NotBefore.UTC())
	ui.Printf("Not after:            %s\n", cert.NotAfter.UTC())
	ui.Printf("Days left:            %d\n", int(time.Until(cert.NotAfter).Hours()/24))
	ui.Printf("DNS names:            %s\n", strings.Join(cert.DNSNames, ", "))
	ui.Printf("Public key algorithm: %s\n", cert.PublicKeyAlgorithm)
	ui.Printf("Signature algorithm:  %s\n", cert.SignatureAlgorithm)

	switch key := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		ui.Printf("Public key size:      %d bits\n", key.N.BitLen())
	case *ecdsa.PublicKey:
		ui.Printf("Public key size:      %d bits\n", key.Params().BitSize)
	}

	ui.Printf("SHA-256 fingerprint:  %X\n", sha256.Sum256(cert.Raw))
	ui.Printf("Certificate file:     %s\n", certPath)
	ui.Printf("Private key file:     %s\n", keyPath)

	certPEM, err := org.Layout.ReadFile(certPath)
	if err != nil {
		return err
	}

	keyPEM, err := org.Layout.ReadFile(keyPath)
	if err != nil {
		return err
	}

	if _, err := tls.X509KeyPair(certPEM, keyPEM); err != nil {
		return fmt.Errorf("invalid certificate key pair: %w", err)
	}

	ui.Printf("Private key matches:  yes\n")

	return nil
}
