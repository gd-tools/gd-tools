package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

func TestAppDryRunLeavesWorkspaceAndRemoteUntouched(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	calls := make(chan int, 1)
	go func() {
		count := 0
		for {
			conn, err := listener.Accept()
			if err != nil {
				calls <- count
				return
			}
			count++
			conn.Close()
		}
	}()

	config := fmt.Appendf(nil, `{
	  "origin":"example.test",
	  "current_server":"legacy.example.test",
	  "servers":[
	    {"host_name":"mail","domain_name":"example.test","ssh_port":%[1]d,"tls_port":%[1]d,"ipv4_addr":"127.0.0.1","ipv6_addr":"::ffff:127.0.0.1","baseline":"noble-001"},
	    {"host_name":"apps","domain_name":"example.test","ssh_port":%[1]d,"tls_port":%[1]d,"ipv4_addr":"127.0.0.1","ipv6_addr":"::ffff:127.0.0.1","baseline":"noble-001"}
	  ],
	  "domains":[{"dom_name":"example.test","webmail":{"port":8030}}],
	  "nextclouds":[{"host_name":"nextcloud","domain_name":"example.test","server_fqdn":"apps.example.test","provider":"invalid-test-provider","port":8040}],
	  "own_clouds":[{"host_name":"owncloud","domain_name":"example.test","server_fqdn":"apps.example.test","provider":"invalid-test-provider","port":8050}],
	  "word_presses":[{"host_name":"wordpress","domain_name":"example.test","server_fqdn":"apps.example.test","provider":"invalid-test-provider","port":8070}]
	}`, port)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	for _, name := range []string{"nextcloud", "owncloud", "wordpress"} {
		t.Run(name, func(t *testing.T) {
			for _, selection := range []string{"", "unknown.example.test\n"} {
				lyt := layout.Test(t.TempDir())
				if err := lyt.WriteFile(resource.OrganizationFile, config, 0o600); err != nil {
					t.Fatal(err)
				}
				args := []string{"--dry", "deploy", name, name + ".example.test"}
				if selection != "" {
					if err := lyt.WriteFile(resource.CurrentServerFile, []byte(selection), 0o600); err != nil {
						t.Fatal(err)
					}
					args = []string{"deploy", name, name + ".example.test", "--dry=true"}
				}
				if err := execute(lyt, args); err != nil {
					t.Fatal(err)
				}
				if actual, err := lyt.ReadFile(resource.OrganizationFile); err != nil || !bytes.Equal(actual, config) {
					t.Fatalf("dry run changed organization.json: %v", err)
				}
				actual, err := lyt.ReadFile(resource.CurrentServerFile)
				if selection == "" {
					if !errors.Is(err, fs.ErrNotExist) {
						t.Fatalf("expected selection file to stay absent: %v", err)
					}
				} else if err != nil || string(actual) != selection {
					t.Fatalf("dry run changed the invalid selection: %q, %v", actual, err)
				}
				err = execute(lyt, []string{"deploy", name, "missing.example.test", "--dry"})
				if err == nil || !strings.Contains(err.Error(), "missing.example.test") {
					t.Fatalf("dry run did not validate the app identity: %v", err)
				}
			}
		})
	}
	if _, err := os.Stat(filepath.Join(cache, "gd-tools")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("dry run wrote a locale cache: %v", err)
	}
	listener.Close()
	if got := <-calls; got != 0 {
		t.Fatalf("dry run opened %d remote connections", got)
	}
}
