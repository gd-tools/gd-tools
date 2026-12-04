package baseline

import (
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

func TestProductCatalog(t *testing.T) {
	products := LoadAllProducts()
	if len(products) == 0 {
		t.Fatal("empty product catalog")
	}
	names := make(map[string]bool, len(products))
	for _, product := range products {
		if strings.TrimSpace(product.Name) == "" || names[product.Name] {
			t.Errorf("empty or duplicate product name %q", product.Name)
		}
		names[product.Name] = true

		t.Run(product.Name, func(t *testing.T) {
			versions := make(map[string]bool, len(product.Versions))
			for _, release := range product.Versions {
				if strings.TrimSpace(release.Number) == "" || versions[release.Number] {
					t.Errorf("empty or duplicate release number %q", release.Number)
				}
				versions[release.Number] = true
				download := release.Download
				if download.DownloadURL == "" || (download.DownloadURL != "DOCKER" && download.Filename == "") {
					t.Errorf("release %q has incomplete download metadata: %+v", release.Number, download)
				}
				_, got, err := FindRelease(product.Name, release.Number)
				if err != nil || got == nil || *got != release {
					t.Errorf("FindRelease(%q, %q) = %v, %v", product.Name, release.Number, got, err)
				}
			}
			if product.Default == "" || !versions[product.Default] {
				t.Fatalf("default %q missing from releases", product.Default)
			}
			if got := DefaultVersion(product.Name); got != product.Default {
				t.Errorf("DefaultVersion = %q, want %q", got, product.Default)
			}
		})
	}
}

func TestFindReleaseRejectsUnknownSelection(t *testing.T) {
	for _, tt := range []struct{ name, version, want string }{
		{"unknown-product", "", "unknown-product"},
		{"nextcloud", "unknown-version", "unknown-version"},
	} {
		product, release, err := FindRelease(tt.name, tt.version)
		if product != nil || release != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("FindRelease(%q, %q) = %v, %v, %v", tt.name, tt.version, product, release, err)
		}
	}
}

func TestReleaseCandidates(t *testing.T) {
	product := Product{Default: "2", Versions: []Release{{Number: "1"}, {Number: "2"}}}
	want := []ReleaseCandidate{
		{Value: "1", Description: "1"},
		{Value: "2", Description: "2 (default)", Default: true},
	}
	if got := product.ReleaseCandidates(); !slices.Equal(got, want) {
		t.Errorf("ReleaseCandidates() = %+v, want %+v", got, want)
	}
}

func TestProductInfo(t *testing.T) {
	product := Product{
		Name: "example", SourceURL: "https://example.org", Default: "1",
		Versions: []Release{
			{Number: "1", Download: protocol.Download{
				Filename: "example.tar.gz", Directory: "example", Binary: true,
				MD5: "md5", SHA256: "sha256", SHA512: "sha512", DownloadURL: "https://example.org/example.tar.gz",
			}},
			{Number: "2", Download: protocol.Download{DownloadURL: "DOCKER"}},
		},
	}
	want := []string{
		"Product:    example",
		"Source URL: https://example.org",
		"Known releases:",
		"  - 1 (default)",
		"    File:       example.tar.gz",
		"    Directory:  example",
		"    Binary:     true",
		"    MD5:        md5",
		"    SHA256:     sha256",
		"    SHA512:     sha512",
		"    URL:        https://example.org/example.tar.gz",
		"  - 2",
		"    File:       ",
		"    Binary:     false",
		"    URL:        DOCKER",
	}
	if got := product.Info(); !slices.Equal(got, want) {
		t.Errorf("Info() = %q, want %q", got, want)
	}
}

func TestAddVersionOptions(t *testing.T) {
	product, _, err := FindRelease("nextcloud", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, defaultVersion := range []string{product.Default, ""} {
		cmd := &cobra.Command{Use: "create"}
		cmd.Flags().String("version", defaultVersion, "Application version")
		AddVersionOptions(cmd, product.Name, defaultVersion)

		var versions, want []string
		for _, release := range product.Versions {
			versions = append(versions, release.Number)
			item := release.Number
			if item == defaultVersion {
				item += "\tdefault"
			}
			want = append(want, item)
		}

		usage := cmd.Flags().Lookup("version").Usage
		if expected := "Application version. Available versions: " + strings.Join(versions, ", "); usage != expected {
			t.Errorf("version usage = %q, want %q", usage, expected)
		}
		complete, ok := cmd.GetFlagCompletionFunc("version")
		if !ok {
			t.Fatal("no completion registered for --version")
		}
		got, directive := complete(cmd, nil, "")
		if !slices.Equal(got, want) || directive != cobra.ShellCompDirectiveNoFileComp {
			t.Errorf("completion = %q, %v, want %q, %v", got, directive, want, cobra.ShellCompDirectiveNoFileComp)
		}
	}
}
