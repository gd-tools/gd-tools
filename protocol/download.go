package protocol

import (
	"fmt"
	"path"
)

// Download describes a downloadable asset, e.g. zip archive or binary.
type Download struct {
	DownloadURL string `json:"download_url"`
	Filename    string `json:"filename"`
	Directory   string `json:"directory"`
	Binary      bool   `json:"binary"`
	MD5         string `json:"md5"`
	SHA256      string `json:"sha256"`
	SHA512      string `json:"sha512"`

	CacheDir  string `json:"-"`
	CacheFile string `json:"-"`
}

// AddDownload adds a download task to the request.
func (req *Request) AddDownload(download Download) {
	if req == nil {
		return
	}
	req.Downloads = append(req.Downloads, download)
}

// EnsureFilename derives the Filename from DownloadURL if missing.
func (dwn *Download) EnsureFilename() error {
	if dwn.DownloadURL == "DOCKER" {
		return nil
	}

	if dwn.Filename == "" {
		dwn.Filename = path.Base(dwn.DownloadURL)
		if dwn.Filename == "." || dwn.Filename == "/" || dwn.Filename == "" {
			return fmt.Errorf("cannot derive filename from %q", dwn.DownloadURL)
		}
	}

	return nil
}
