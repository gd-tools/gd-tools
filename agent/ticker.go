package agent

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

var serveServices = []string{
	"postfix",
	"dovecot",
}

// Ticker runs periodic maintenance tasks.
//
// Mail services are activated only after certificate synchronization.
// The function exits when ctx is cancelled.
func Ticker(ctx context.Context, lyt *layout.Layout) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Print("agent ticker stopped")
			return

		case <-ticker.C:
			if err := reconcileMailActivation(lyt); err != nil {
				log.Printf("ERROR: mail activation: %v", err)
			}
		}
	}
}

// reconcileMailActivation leaves all restart requests pending while configuration is incomplete.
func reconcileMailActivation(lyt *layout.Layout) error {
	mailActivationMu.Lock()
	defer mailActivationMu.Unlock()

	configuring, err := lyt.Exists(mailConfiguringPath(lyt))
	if err != nil {
		return fmt.Errorf("check mail deployment: %w", err)
	}
	if configuring {
		return nil
	}
	ready, err := certRunSync(lyt)
	if err != nil || !ready {
		return err
	}
	return serveRunSync(lyt)
}

// -----------------------------------------------------------------------------
// Certificate synchronization
// -----------------------------------------------------------------------------

// certMailHosts reads certificate requirements from Caddy site files.
func certMailHosts(lyt *layout.Layout) ([]string, error) {
	caddyMu.Lock()
	defer caddyMu.Unlock()

	pattern := filepath.Join(lyt.CaddySitesDir(), "*.caddy")

	files, err := afero.Glob(lyt.FS, pattern)
	if err != nil {
		return nil, fmt.Errorf("glob Caddy sites: %w", err)
	}

	var hosts []string
	seen := make(map[string]bool)

	for _, path := range files {
		data, err := afero.ReadFile(lyt.FS, path)
		if err != nil {
			return nil, fmt.Errorf("read Caddy site %s: %w", path, err)
		}

		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)

			if !strings.HasPrefix(line, protocol.CertSyncMail) {
				continue
			}

			fqdn := strings.TrimSpace(
				strings.TrimPrefix(line, protocol.CertSyncMail),
			)

			if fqdn == "" || strings.ContainsAny(fqdn, " \t\r\n") {
				return nil, fmt.Errorf(
					"invalid CERTSYNC_MAIL in %s: %q",
					path, fqdn,
				)
			}

			fqdn = strings.ToLower(fqdn)

			if !seen[fqdn] {
				hosts = append(hosts, fqdn)
				seen[fqdn] = true
			}
		}
	}

	return hosts, nil
}

// certRunSync synchronizes certificates and creates restart requests
// for services whose certificate files have changed.
//
// A certificate that Caddy has yet to obtain keeps activation pending.
func certRunSync(lyt *layout.Layout) (bool, error) {
	fqdns, err := certMailHosts(lyt)
	if err != nil {
		return false, err
	}

	var syncFailed, waiting bool

	for _, fqdn := range fqdns {
		crt, key, err := findCaddyCertificate(lyt, fqdn)
		if err != nil {
			log.Printf("ERROR: find certificate for %s: %v", fqdn, err)
			syncFailed = true
			continue
		}
		if crt == nil {
			log.Printf("mail activation waiting for certificate and key for %s", fqdn)
			waiting = true
			continue
		}

		for _, service := range serveServices {
			tlsDir := lyt.EtcPath(service, "tls")

			exists, err := afero.DirExists(lyt.FS, tlsDir)
			if err != nil {
				log.Printf("ERROR: check %s TLS directory: %v", service, err)
				syncFailed = true
				continue
			}

			if !exists {
				continue
			}

			if err := certWrite(lyt, fqdn, service, crt, key); err != nil {
				log.Printf("ERROR: certWrite %s %s: %v", service, fqdn, err)
				syncFailed = true
			}
		}
	}

	if syncFailed {
		return false, fmt.Errorf("certificate synchronization failed")
	}

	return !waiting, nil
}

// -----------------------------------------------------------------------------
// Service restart requests
// -----------------------------------------------------------------------------

// servePendingPath returns the persistent restart marker.
func servePendingPath(lyt *layout.Layout, service string) string {
	return lyt.LibStatePath(service)
}

// serveMarkPending creates or refreshes a persistent restart request.
func serveMarkPending(lyt *layout.Layout, service string) error {
	path := servePendingPath(lyt, service)

	if err := lyt.FS.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	f, err := lyt.FS.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	now := time.Now()
	return lyt.FS.Chtimes(path, now, now)
}

// serveIsPending checks normal and in-progress restart markers.
func serveIsPending(lyt *layout.Layout, service string) (bool, error) {
	path := servePendingPath(lyt, service)

	for _, candidate := range []string{
		path,
		path + ".processing",
	} {
		exists, err := afero.Exists(lyt.FS, candidate)
		if err != nil {
			return false, err
		}

		if exists {
			return true, nil
		}
	}

	return false, nil
}

// serveRestartPending restarts a service and acknowledges its marker.
//
// Renaming the marker before restarting prevents a concurrent deployment
// from losing a newly created restart request.
//
// A leftover .processing marker is retried after an agent crash
// or a failed restart.
func serveRestartPending(lyt *layout.Layout, service string) error {
	path := servePendingPath(lyt, service)
	processing := path + ".processing"

	inProgress, err := afero.Exists(lyt.FS, processing)
	if err != nil {
		return err
	}

	if !inProgress {
		pending, err := afero.Exists(lyt.FS, path)
		if err != nil {
			return err
		}

		if !pending {
			return nil
		}

		if err := lyt.FS.Rename(path, processing); err != nil {
			return fmt.Errorf("claim restart %s: %w", service, err)
		}
	}

	log.Printf("restarting %s (pending request)", service)

	if err := serveRestartService(lyt, service); err != nil {
		return err
	}

	if err := lyt.FS.Remove(processing); err != nil {
		return fmt.Errorf("acknowledge restart %s: %w", service, err)
	}

	log.Printf("%s restarted after pending request", service)
	return nil
}

// serveRunSync processes pending service restart requests.
//
// Postfix requires its SNI database to be rebuilt before restarting.
// A Postfix failure does not prevent Dovecot from being restarted.
func serveRunSync(lyt *layout.Layout) error {
	var failed bool

	for _, service := range serveServices {
		pending, err := serveIsPending(lyt, service)
		if err != nil {
			log.Printf("ERROR: check pending %s: %v", service, err)
			failed = true
			continue
		}

		if !pending {
			continue
		}

		ready, err := mailCertificatesReady(lyt, service)
		if err != nil {
			log.Printf("ERROR: check %s TLS files: %v", service, err)
			failed = true
			continue
		}
		if !ready {
			continue
		}

		if service == "postfix" {
			sniMap := lyt.EtcPath("postfix", "sni_maps")

			exists, err := afero.Exists(lyt.FS, sniMap)
			if err != nil {
				log.Printf("ERROR: check Postfix SNI map: %v", err)
				failed = true
				continue
			}

			if !exists {
				log.Printf("postfix activation waiting for %s", sniMap)
				continue
			}
			if err := buildMailSNIDatabase(lyt, sniMap); err != nil {
				log.Printf("ERROR: postmap -F %s: %v", sniMap, err)
				failed = true
				continue
			}
			log.Print("Postfix SNI database updated")
		}

		if err := serviceValidate(service, ServiceRunner{Layout: lyt}); err != nil {
			log.Printf("ERROR: validate %s configuration: %v", service, err)
			failed = true
			continue
		}
		if err := serveRestartPending(lyt, service); err != nil {
			log.Printf("ERROR: restart %s: %v", service, err)
			failed = true
		}
	}

	if failed {
		return fmt.Errorf("one or more service restarts failed")
	}

	return nil
}

// buildMailSNIDatabase publishes a complete database after postmap succeeds.
func buildMailSNIDatabase(lyt *layout.Layout, path string) (retErr error) {
	content, err := lyt.ReadFile(path)
	if err != nil {
		return err
	}
	dir, err := afero.TempDir(lyt.FS, filepath.Dir(path), ".sni-")
	if err != nil {
		return err
	}
	defer func() {
		if err := lyt.FS.RemoveAll(dir); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("remove temporary SNI database: %w", err))
		}
	}()

	source := filepath.Join(dir, filepath.Base(path))
	if err := lyt.WriteFile(source, content, 0o600); err != nil {
		return err
	}
	if err := (ServiceRunner{Layout: lyt}).Run("postmap", "-F", source); err != nil {
		return err
	}
	database := source + ".db"
	if err := ChOwnGrp(lyt, database, "root", "postfix"); err != nil {
		return err
	}
	if err := lyt.FS.Chmod(database, 0o640); err != nil {
		return err
	}
	return lyt.FS.Rename(database, path+".db")
}

// mailCertificatesReady checks the actual TLS files each service will open.
func mailCertificatesReady(lyt *layout.Layout, service string) (bool, error) {
	hosts, err := certMailHosts(lyt)
	if err != nil {
		return false, err
	}
	if len(hosts) == 0 {
		log.Printf("%s activation waiting for Caddy mail certificate requirements", service)
		return false, nil
	}
	for _, fqdn := range hosts {
		crt := lyt.EtcPath(service, "tls", fqdn, "pubcert.pem")
		key := lyt.EtcPath(service, "tls", fqdn, "privkey.pem")
		certPEM, keyPEM, err := certRead(lyt, crt, key)
		if os.IsNotExist(err) {
			log.Printf("%s activation waiting for certificate and key for %s", service, fqdn)
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("%s: %w", fqdn, err)
		}
		if _, err := mailCertificateExpiry(fqdn, certPEM, keyPEM, time.Now()); err != nil {
			return false, fmt.Errorf("%s: %w", fqdn, err)
		}
	}
	return true, nil
}

// serveRestartService restarts a systemd service.
func serveRestartService(lyt *layout.Layout, service string) error {
	if output, err := lyt.OutputCommandRaw("systemctl", "restart", service); err != nil {
		return fmt.Errorf("restart %s: %w: %s", service, err, output)
	}

	return nil
}

// -----------------------------------------------------------------------------
// Certificate helpers
// -----------------------------------------------------------------------------

// findCaddyCertificate selects the currently valid pair with the latest expiry.
func findCaddyCertificate(lyt *layout.Layout, fqdn string) ([]byte, []byte, error) {
	root := lyt.CaddyPath()
	var bestCert, bestKey []byte
	var bestExpiry time.Time
	var candidateErr error
	now := time.Now()

	err := afero.Walk(lyt.FS, root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			if path == root && os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if !info.Mode().IsRegular() || info.Name() != fqdn+".crt" {
			return nil
		}
		keyPath := filepath.Join(filepath.Dir(path), fqdn+".key")
		crt, key, err := certRead(lyt, path, keyPath)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			candidateErr = err
			return nil
		}
		expiry, err := mailCertificateExpiry(fqdn, crt, key, now)
		if err != nil {
			candidateErr = err
			return nil
		}
		if expiry.After(bestExpiry) {
			bestCert, bestKey, bestExpiry = crt, key, expiry
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if bestCert == nil && candidateErr != nil {
		return nil, nil, candidateErr
	}
	return bestCert, bestKey, nil
}

func mailCertificateExpiry(fqdn string, crt, key []byte, now time.Time) (time.Time, error) {
	pair, err := tls.X509KeyPair(crt, key)
	if err != nil {
		return time.Time{}, err
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return time.Time{}, err
	}
	if err := leaf.VerifyHostname(fqdn); err != nil {
		return time.Time{}, err
	}
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return time.Time{}, fmt.Errorf("certificate is outside its validity period")
	}
	return leaf.NotAfter, nil
}

func certRead(lyt *layout.Layout, crtPath, keyPath string) ([]byte, []byte, error) {
	crtData, err := afero.ReadFile(lyt.FS, crtPath)
	if err != nil {
		return nil, nil, err
	}

	keyData, err := afero.ReadFile(lyt.FS, keyPath)
	if err != nil {
		return nil, nil, err
	}

	return crtData, keyData, nil
}

// certWrite records the restart before changing either member of a TLS pair.
func certWrite(lyt *layout.Layout, fqdn, service string, crt, key []byte) error {

	files := []protocol.File{
		{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.EtcPath(service, "tls", fqdn, "privkey.pem"),
			Content: key,
			Mode:    0o640,
			User:    "root",
			Group:   service,
		},
		{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.EtcPath(service, "tls", fqdn, "pubcert.pem"),
			Content: crt,
			Mode:    0o640,
			User:    "root",
			Group:   service,
		},
	}

	for _, file := range files {
		current, err := lyt.ReadFile(file.Path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if !bytes.Equal(current, file.Content) {
			if err := serveMarkPending(lyt, service); err != nil {
				return err
			}
			log.Printf("%s certificate for %s requires synchronization", service, fqdn)
			break
		}
	}

	for _, file := range files {
		if _, _, err := handleFileWrite(lyt, file); err != nil {
			return err
		}
	}
	return nil
}
