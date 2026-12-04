package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (transport roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func mockHTTP(t *testing.T, transport roundTripFunc) {
	t.Helper()
	previous := client
	client = &http.Client{Transport: transport}
	t.Cleanup(func() { client = previous })
}

func reply(status int, content string) *http.Response {
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(content))}
}

func TestGenerate(t *testing.T) {
	const tag = "v1.0.2"
	metadata := release{Tag: tag}
	files := make(map[string]string)
	var manifest strings.Builder
	addAsset := func(name, data string) {
		url := project + "/releases/download/" + tag + "/" + name
		metadata.Assets = append(metadata.Assets, asset{
			Name: name, URL: url, State: "uploaded",
			Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))),
		})
		files[url] = data
	}
	for _, platform := range []string{"darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64", "source"} {
		name := "gd-tools_1.0.2_" + platform + ".tar.gz"
		addAsset(name, platform)
		fmt.Fprintf(&manifest, "%x  %s\n", sha256.Sum256([]byte(platform)), name)
	}
	addAsset("checksums.txt", manifest.String())
	mockHTTP(t, func(req *http.Request) (*http.Response, error) {
		if data, exists := files[req.URL.String()]; exists {
			return reply(http.StatusOK, data), nil
		}
		return reply(http.StatusNotFound, ""), nil
	})
	formula, err := generate(tag, metadata)
	if err != nil {
		t.Fatal(err)
	}
	again, err := generate(tag, metadata)
	if err != nil || again != formula {
		t.Fatalf("generation was not deterministic: %v", err)
	}
	incomplete := metadata
	incomplete.Assets = incomplete.Assets[1:]
	if got, err := generate(tag, incomplete); got != "" || err == nil {
		t.Fatal("generated a formula from an incomplete release")
	}
	entry := &metadata.Assets[0]
	digest := entry.Digest
	entry.Digest = "sha256:" + strings.Repeat("0", 64)
	if got, err := generate(tag, metadata); got != "" || err == nil || !strings.Contains(err.Error(), "inconsistent SHA-256") {
		t.Fatalf("expected a manifest mismatch, got %v", err)
	}
	entry.Digest = digest
	files[entry.URL] = "corrupted archive"
	if got, err := generate(tag, metadata); got != "" || err == nil || !strings.Contains(err.Error(), "downloaded SHA-256 mismatch") {
		t.Fatalf("expected a download mismatch, got %v", err)
	}
}

func TestPublishFormula(t *testing.T) {
	const formula = "  version \"1.0.2\"\n"
	current := tapContent{
		Content: base64.StdEncoding.EncodeToString([]byte("  version \"1.0.1\"\n")),
		SHA:     "previous-sha",
	}
	writes := 0
	mockHTTP(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != tapFile || req.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatal("unexpected tap request")
		}
		if req.Method == http.MethodGet {
			data, err := json.Marshal(current)
			if err != nil {
				t.Fatal(err)
			}
			return reply(http.StatusOK, string(data)), nil
		}
		var update tapUpdate
		if err := json.NewDecoder(req.Body).Decode(&update); err != nil {
			t.Fatal(err)
		}
		if req.Method != http.MethodPut || update.SHA != current.SHA {
			t.Fatal("tap update does not protect the existing formula")
		}
		current.Content = update.Content
		writes++
		return reply(http.StatusOK, ""), nil
	})
	for range 2 {
		if err := publishFormula("v1.0.2", "test-token", formula); err != nil {
			t.Fatal(err)
		}
	}
	if err := publishFormula("v1.0.1", "test-token", "  version \"1.0.1\"\n"); err == nil {
		t.Fatal("retrying an older release downgraded the formula")
	}
	if writes != 1 {
		t.Fatalf("sent %d tap updates, want one", writes)
	}
}
