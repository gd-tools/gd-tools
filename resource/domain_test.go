package resource

import (
	"strings"
	"testing"
)

func TestDomainSPFUsesHostingServerAndIncludes(t *testing.T) {
	dom := Domain{Server: &Server{IPv4Addr: "192.0.2.10", IPv6Addr: "2001:db8::10"}, Includes: "first.example.test,second.example.test"}
	want := "v=spf1 ip4:192.0.2.10 ip6:2001:db8::10 include:first.example.test include:second.example.test -all"
	if got := dom.GetSPF(); got != want {
		t.Errorf("SPF = %q, want %q", got, want)
	}
	dom.Server.IPv6Addr = ""
	if got := dom.GetSPF(); strings.Contains(got, "ip6:") {
		t.Errorf("SPF unexpectedly includes IPv6: %q", got)
	}
}
