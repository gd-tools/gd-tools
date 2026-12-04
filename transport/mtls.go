package transport

import (
	"archive/tar"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

const (
	DefaultTLSPort = 5320
)

// LoadAgentTLSConfig loads the agent key pair and requires client certificates issued by the bootstrap CA.
func LoadAgentTLSConfig(lyt *layout.Layout) (*tls.Config, error) {
	if lyt == nil {
		return nil, fmt.Errorf("missing Layout in LoadAgentTLSConfig")
	}

	tarFile := lyt.BootstrapArchive()
	agentCrt, agentKey, caCertBytes, err := readAgentTLSFromTar(lyt.FS, tarFile)
	if err != nil {
		return nil, err
	}

	tlsCert, err := tls.X509KeyPair(agentCrt, agentKey)
	if err != nil {
		return nil, fmt.Errorf("load agent key pair: %w", err)
	}

	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCertBytes) {
		return nil, fmt.Errorf("append ca certificate")
	}

	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{tlsCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caPool,
	}, nil
}

// LoadClientTLSConfig loads the deployment client credentials and pins the trust roots to the target's CA.
func LoadClientTLSConfig(mtls Transport, fqdn string) (*tls.Config, error) {
	if fqdn == "" {
		panic("missing FQDN in LoadClientTLSConfig()")
	}

	tlsCert, err := tls.X509KeyPair(
		[]byte(mtls.ClientCrt),
		[]byte(mtls.ClientKey),
	)
	if err != nil {
		return nil, fmt.Errorf("load client key pair: %w", err)
	}

	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM([]byte(mtls.CACrt)) {
		return nil, fmt.Errorf("append ca certificate")
	}

	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{tlsCert},
		RootCAs:      caPool,
		ServerName:   fqdn,
	}, nil
}

func readAgentTLSFromTar(fs afero.Fs, tarFile string) ([]byte, []byte, []byte, error) {
	f, err := fs.Open(tarFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open %s: %w", tarFile, err)
	}
	defer f.Close()

	tr := tar.NewReader(f)

	var agentCrt []byte
	var agentKey []byte
	var caCrt []byte

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read %s: %w", tarFile, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}

		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read %s from %s: %w", hdr.Name, tarFile, err)
		}

		switch filepath.Base(hdr.Name) {
		case FileAgentCrt:
			agentCrt = data
		case FileAgentKey:
			agentKey = data
		case FileCACrt:
			caCrt = data
		}
	}

	if len(agentCrt) == 0 {
		return nil, nil, nil, fmt.Errorf("missing %s in %s", FileAgentCrt, tarFile)
	}
	if len(agentKey) == 0 {
		return nil, nil, nil, fmt.Errorf("missing %s in %s", FileAgentKey, tarFile)
	}
	if len(caCrt) == 0 {
		return nil, nil, nil, fmt.Errorf("missing %s in %s", FileCACrt, tarFile)
	}

	return agentCrt, agentKey, caCrt, nil
}
