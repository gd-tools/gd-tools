package acme

import (
	"fmt"

	"github.com/go-acme/lego/v4/challenge"
	"github.com/go-acme/lego/v4/providers/dns/cloudflare"
	"github.com/go-acme/lego/v4/providers/dns/hetzner"
	"github.com/go-acme/lego/v4/providers/dns/ionos"
)

func newDNSProvider(provider, token string) (challenge.Provider, error) {
	if token == "" {
		return nil, fmt.Errorf("missing API token for %q", provider)
	}

	switch provider {
	case "cloudflare":
		config := cloudflare.NewDefaultConfig()
		config.AuthToken = token
		config.ZoneToken = token
		return cloudflare.NewDNSProviderConfig(config)

	case "hetzner":
		config := hetzner.NewDefaultConfig()
		config.APIToken = token
		return hetzner.NewDNSProviderConfig(config)

	case "ionos":
		config := ionos.NewDefaultConfig()
		config.APIKey = token
		return ionos.NewDNSProviderConfig(config)

	default:
		return nil, fmt.Errorf("unsupported ACME DNS provider %q", provider)
	}
}
