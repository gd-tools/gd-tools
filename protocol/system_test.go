package protocol

import "testing"

func TestSystemJSON(t *testing.T) {
	value := System{
		Organization: Organization{Name: "Example", ImprintURL: "https://example.test/imprint"},
		Hostname:     "mail.example.test", Timezone: "Europe/Berlin", SwapSize: "4G",
		Repos:    []Repo{{Name: "docker", Key: []byte("key"), Source: "source"}},
		Packages: []string{"caddy"}, Upgrade: true, UbuntuPro: "synthetic",
		Mounts:    []Mount{{Backend: "hetzner", Volume: "42", Path: "/example"}},
		FireRules: []string{"443/tcp"},
	}
	assertWireJSON(t, value, &System{}, `{"organization":{"name":"Example","imprint_url":"https://example.test/imprint","privacy_url":""},"hostname":"mail.example.test","timezone":"Europe/Berlin","swap_size":"4G","repos":[{"name":"docker","key":"a2V5","source":"source","prefs":""}],"packages":["caddy"],"upgrade":true,"ubuntu_pro":"synthetic","mounts":[{"backend":"hetzner","volume":"42","path":"/example"}],"fire_rules":["443/tcp"]}`)
}
