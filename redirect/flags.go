package redirect

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
)

var (
	V_Short = resource.StringFlag{
		Name:  "short",
		Field: "V_Short",
		Usage: "short identifier for the redirect",
	}

	Server = resource.StringFlag{
		Name:  "server",
		Field: "ServerFQDN",
		Usage: "FQDN of the hosting server",
		Valid: resource.ValidateNotEmpty,
	}

	Target = resource.StringFlag{
		Name:  "target",
		Field: "Target",
		Usage: "URL of the redirect target",
		Valid: validateTarget,
	}

	Temporary = resource.BoolFlag{
		Name:  "temporary",
		Field: "Temp",
		Usage: "use a temporary redirect to the target",
	}

	Provider = resource.StringFlag{
		Name:  "provider",
		Field: "Provider",
		Usage: dns.ActualProvider,
	}
)

func validateTarget(field string, value *string) error {
	if err := resource.ValidateNotEmpty(field, value); err != nil {
		return err
	}
	target := strings.TrimSpace(*value)
	scheme, _, explicit := strings.Cut(target, "://")
	if !explicit || strings.ContainsAny(scheme, "/?#") {
		target = "https://" + target
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return fmt.Errorf("%s must be an HTTP or HTTPS URL with a hostname", field)
	}
	*value = target
	return nil
}
