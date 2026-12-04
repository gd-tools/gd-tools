package dns

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
	"golang.org/x/net/dns/dnsmessage"
)

func TestPublicDNSReadiness(t *testing.T) {
	const zone, alias, target = "example.test", "webmail.example.test", "mail.example.test"
	const public, secondary, auth1, auth2 = "public-1", "public-2", "192.0.2.1:53", "192.0.2.2:53"
	const ipv4, ipv6 = "192.0.2.9", "2001:db8::9"
	want := []protocol.PublicDNS{{Name: alias, Zone: zone, Target: target, TargetZone: zone, IPv4: ipv4, IPv6: ipv6}}

	name := func(value string) dnsmessage.Name {
		return dnsmessage.MustNewName(dnsName(value) + ".")
	}
	answer := func(owner string, kind dnsmessage.Type, body dnsmessage.ResourceBody) dnsmessage.Resource {
		return dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: name(owner), Type: kind, Class: dnsmessage.ClassINET}, Body: body}
	}

	for _, tc := range []struct {
		name, fault   string
		wantError     string
		wantRecursion bool
	}{
		{name: "ready"},
		{name: "new record API succeeded but authoritative NXDOMAIN", fault: auth1, wantError: "NXDOMAIN"},
		{name: "last authoritative server propagates late", fault: auth2, wantError: auth2},
		{name: "public negative cache survives authority update", fault: secondary, wantError: "recursive DNS", wantRecursion: true},
		{name: "incorrect CNAME", fault: "cname", wantError: "wrong.example.test"},
		{name: "incorrect IPv4", fault: "ipv4", wantError: "192.0.2.99"},
		{name: "incorrect IPv6", fault: "ipv6", wantError: "2001:db8::99"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fault := tc.fault
			var recursiveSite bool
			query := func(_ context.Context, endpoint, qname string, kind dnsmessage.Type, recursive bool) (dnsmessage.Message, error) {
				qname = dnsName(qname)
				msg := dnsmessage.Message{Header: dnsmessage.Header{Authoritative: !recursive}}
				switch {
				case qname == zone && kind == dnsmessage.TypeNS:
					for _, host := range []string{"ns1.example.test", "ns2.example.test"} {
						msg.Answers = append(msg.Answers, answer(zone, kind, &dnsmessage.NSResource{NS: name(host)}))
					}
				case strings.HasPrefix(qname, "ns"):
					if kind == dnsmessage.TypeA {
						ip := map[string]string{"ns1.example.test": "192.0.2.1", "ns2.example.test": "192.0.2.2"}[qname]
						msg.Answers = append(msg.Answers, answer(qname, kind, &dnsmessage.AResource{A: netip.MustParseAddr(ip).As4()}))
					}
				case qname == alias || qname == target:
					recursiveSite = recursiveSite || recursive
					if fault == endpoint && qname == alias {
						msg.RCode = dnsmessage.RCodeNameError
						return msg, nil
					}
					if qname == alias {
						cname := target
						if fault == "cname" {
							cname = "wrong.example.test"
						}
						msg.Answers = append(msg.Answers, answer(alias, dnsmessage.TypeCNAME, &dnsmessage.CNAMEResource{CNAME: name(cname)}))
					}
					switch kind {
					case dnsmessage.TypeA:
						ip := ipv4
						if fault == "ipv4" {
							ip = "192.0.2.99"
						}
						msg.Answers = append(msg.Answers, answer(target, kind, &dnsmessage.AResource{A: netip.MustParseAddr(ip).As4()}))
					case dnsmessage.TypeAAAA:
						ip := ipv6
						if fault == "ipv6" {
							ip = "2001:db8::99"
						}
						msg.Answers = append(msg.Answers, answer(target, kind, &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr(ip).As16()}))
					}
				default:
					return msg, fmt.Errorf("unexpected query %s %s", qname, kind)
				}
				return msg, nil
			}
			check := func() error { return checkPublic(t.Context(), want, []string{public, secondary}, query) }
			err := check()
			if tc.wantError == "" {
				if err != nil || !recursiveSite {
					t.Fatalf("check = %v, recursive query = %t", err, recursiveSite)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || recursiveSite != tc.wantRecursion {
				t.Fatalf("check = %v, recursive query = %t", err, recursiveSite)
			}
			fault = ""
			if err := check(); err != nil {
				t.Fatalf("record did not become ready after propagation: %v", err)
			}
		})
	}
}
