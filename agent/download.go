package agent

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

// DownloadHandler installs a Download.
func DownloadHandler(lyt *layout.Layout, dl protocol.Download) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if dl.DownloadURL == "" {
		return nil, fmt.Errorf("missing URL in DownloadHandler()")
	}

	var result []string

	filename := dl.Filename
	if filename == "" {
		filename = path.Base(dl.DownloadURL)
		if filename == "." || filename == "/" || filename == "" {
			return nil, fmt.Errorf("cannot derive filename from %q", dl.DownloadURL)
		}
	}

	dl.CacheDir = lyt.DownloadsPath()
	if err := lyt.FS.MkdirAll(dl.CacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("create download cache dir: %w", err)
	}
	dl.CacheFile = filepath.Join(dl.CacheDir, filename)

	if status, err := downloadToCache(lyt.FS, dl); err != nil {
		return nil, err
	} else {
		if dl.Binary {
			if err := lyt.FS.Chmod(dl.CacheFile, 0o755); err != nil {
				return nil, fmt.Errorf("chmod dir %q: %w", dl.CacheFile, err)
			}
			status += " (binary)"
		}

		result = append(result, status)
	}

	return result, nil
}

// downloadToCache performs the actual download into dl.CacheFile.
func downloadToCache(fs afero.Fs, dl protocol.Download) (string, error) {
	if ok, err := afero.Exists(fs, dl.CacheFile); err != nil {
		return "", fmt.Errorf("check cached file %q: %w", dl.CacheFile, err)
	} else if ok {
		if err := verifyChecksum(fs, dl); err == nil {
			return fmt.Sprintf("[ok] download %q is available", dl.CacheFile), nil
		}
	}

	resp, err := http.Get(dl.DownloadURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected http status: %s", resp.Status)
	}

	f, err := fs.Create(dl.CacheFile)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}

	if err := verifyChecksum(fs, dl); err != nil {
		return "", fmt.Errorf("verify %q: %w", dl.CacheFile, err)
	}

	return fmt.Sprintf("[do] download %q has been fetched", dl.CacheFile), nil
}

// verifyChecksum computes hashes once and compares against dl.
func verifyChecksum(fs afero.Fs, dl protocol.Download) error {
	if dl.MD5 == "" && dl.SHA256 == "" && dl.SHA512 == "" {
		return nil // nothing to verify
	}

	f, err := fs.Open(dl.CacheFile)
	if err != nil {
		return err
	}
	defer f.Close()

	hMD5 := md5.New()
	hSHA256 := sha256.New()
	hSHA512 := sha512.New()

	if _, err := io.Copy(io.MultiWriter(hMD5, hSHA256, hSHA512), f); err != nil {
		return err
	}

	md5sum := hex.EncodeToString(hMD5.Sum(nil))
	sha256sum := hex.EncodeToString(hSHA256.Sum(nil))
	sha512sum := hex.EncodeToString(hSHA512.Sum(nil))

	if dl.MD5 != "" && !strings.EqualFold(dl.MD5, md5sum) {
		return fmt.Errorf("MD5 mismatch for %s", dl.CacheFile)
	}
	if dl.SHA256 != "" && !strings.EqualFold(dl.SHA256, sha256sum) {
		return fmt.Errorf("SHA256 mismatch for %s", dl.CacheFile)
	}
	if dl.SHA512 != "" && !strings.EqualFold(dl.SHA512, sha512sum) {
		return fmt.Errorf("SHA512 mismatch for %s", dl.CacheFile)
	}

	return nil
}
