package protocol

import "testing"

func TestAppsInfoJSON(t *testing.T) {
	value := AppsInfo{Language: "en", Port: 8010, FQDN: "apps.example.test", DisplayName: "Example", ImprintURL: "https://example.test/imprint", PrivacyURL: "https://example.test/privacy"}
	assertWireJSON(t, value, &AppsInfo{}, `{"has_favicon":false,"language":"en","port":8010,"fqdn":"apps.example.test","display_name":"Example","imprint_url":"https://example.test/imprint","privacy_url":"https://example.test/privacy"}`)
}
