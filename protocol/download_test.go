package protocol

import "testing"

func TestDownloadEnsureFilename(t *testing.T) {
	for _, tc := range []struct {
		url, filename, want string
		valid               bool
	}{
		{"https://example.test/releases/file.tar.gz", "", "file.tar.gz", true},
		{"https://example.test/original", "explicit", "explicit", true},
		{"DOCKER", "", "", true},
		{"", "", "", false},
	} {
		d := Download{DownloadURL: tc.url, Filename: tc.filename}
		err := d.EnsureFilename()
		if (err == nil) != tc.valid || (tc.valid && d.Filename != tc.want) {
			t.Errorf("EnsureFilename(%q) = %q, %v", tc.url, d.Filename, err)
		}
	}
}

func TestAddDownloadAndWireFields(t *testing.T) {
	d := Download{DownloadURL: "https://example.test/file", Filename: "file", CacheDir: "local-dir", CacheFile: "local-file"}
	var req Request
	req.AddDownload(d)
	if len(req.Downloads) != 1 || req.Downloads[0] != d {
		t.Fatal("download not added")
	}
	assertWireJSON(t, d, &Download{}, `{"download_url":"https://example.test/file","filename":"file","directory":"","binary":false,"md5":"","sha256":"","sha512":""}`)
	var missing *Request
	missing.AddDownload(d)
}
