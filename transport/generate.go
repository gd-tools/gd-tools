package transport

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"time"
)

const (
	DefaultValidFor = 10 * 365 * 24 * time.Hour

	DirCA         = "CA"
	FileCAKey     = "ca.key"
	FileCACrt     = "ca.crt"
	FileClientKey = "client.key"
	FileClientCrt = "client.crt"
	FileAgentKey  = "agent.key"
	FileAgentCrt  = "agent.crt"
)

// Transport contains the generated mTLS material as PEM.
type Transport struct {
	CAKey     string `json:"ca_key"`
	CACrt     string `json:"ca_crt"`
	ClientKey string `json:"client_key"`
	ClientCrt string `json:"client_crt"`
	AgentKey  string `json:"agent_key"`
	AgentCrt  string `json:"agent_crt"`
}

// Generate creates a complete transport bundle for one server FQDN.
func Generate(fqdn string) (*Transport, error) {
	if fqdn == "" {
		panic("missing fqdn in Generate()")
	}

	now := time.Now().UTC()

	caKey, caCrt, caPriv, caCert, err := generateCA(now)
	if err != nil {
		return nil, err
	}

	agentKey, agentCrt, err := generateLeaf(caPriv, caCert, now, fqdn, true)
	if err != nil {
		return nil, err
	}

	clientKey, clientCrt, err := generateLeaf(caPriv, caCert, now, "client", false)
	if err != nil {
		return nil, err
	}

	return &Transport{
		CAKey:     caKey,
		CACrt:     caCrt,
		ClientKey: clientKey,
		ClientCrt: clientCrt,
		AgentKey:  agentKey,
		AgentCrt:  agentCrt,
	}, nil
}

func generateCA(now time.Time) (string, string, ed25519.PrivateKey, *x509.Certificate, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", nil, nil, fmt.Errorf("generate ca key: %w", err)
	}

	serial, err := randomSerial()
	if err != nil {
		return "", "", nil, nil, fmt.Errorf("generate ca serial: %w", err)
	}

	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "gd-tools transport CA",
			Organization: []string{"gd-tools"},
		},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(DefaultValidFor),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, pub, priv)
	if err != nil {
		return "", "", nil, nil, fmt.Errorf("create ca certificate: %w", err)
	}

	crt, err := x509.ParseCertificate(der)
	if err != nil {
		return "", "", nil, nil, fmt.Errorf("parse ca certificate: %w", err)
	}

	keyPEM, err := pemPrivateKey(priv)
	if err != nil {
		return "", "", nil, nil, err
	}

	crtPEM := pemCertificate(der)

	return keyPEM, crtPEM, priv, crt, nil
}

func generateLeaf(
	caKey ed25519.PrivateKey,
	caCrt *x509.Certificate,
	now time.Time,
	cn string,
	isServer bool,
) (string, string, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate key for %s: %w", cn, err)
	}

	serial, err := randomSerial()
	if err != nil {
		return "", "", fmt.Errorf("generate serial for %s: %w", cn, err)
	}

	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   cn,
			Organization: []string{"gd-tools"},
		},
		NotBefore: now.Add(-time.Hour),
		NotAfter:  now.Add(DefaultValidFor),
		KeyUsage:  x509.KeyUsageDigitalSignature,
	}

	if isServer {
		tpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		tpl.DNSNames = []string{cn}
	} else {
		tpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, caCrt, pub, caKey)
	if err != nil {
		return "", "", fmt.Errorf("create certificate for %s: %w", cn, err)
	}

	keyPEM, err := pemPrivateKey(priv)
	if err != nil {
		return "", "", err
	}

	crtPEM := pemCertificate(der)

	return keyPEM, crtPEM, nil
}

func randomSerial() (*big.Int, error) {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	return rand.Int(rand.Reader, limit)
}

func pemPrivateKey(key ed25519.PrivateKey) (string, error) {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", fmt.Errorf("marshal private key: %w", err)
	}

	block := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	}

	return string(pem.EncodeToMemory(block)), nil
}

func pemCertificate(der []byte) string {
	block := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: der,
	}

	return string(pem.EncodeToMemory(block))
}
