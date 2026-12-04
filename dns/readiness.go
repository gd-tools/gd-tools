package dns

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"golang.org/x/net/dns/dnsmessage"
)

var publicResolvers = []string{"1.1.1.1:53", "8.8.8.8:53"}

type readinessQuery func(context.Context, string, string, dnsmessage.Type, bool) (dnsmessage.Message, error)

// CheckPublic checks authoritative publication before consulting public caches.
func CheckPublic(ctx context.Context, records []protocol.PublicDNS) error {
	return checkPublic(ctx, records, publicResolvers, queryDNS)
}

type recordCheck struct {
	name, zone, value string
	kind              dnsmessage.Type
}

func checkPublic(ctx context.Context, records []protocol.PublicDNS, resolvers []string, query readinessQuery) error {
	var authoritative, recursive []recordCheck
	for _, record := range records {
		target, zone := record.Name, record.Zone
		if record.Target != "" {
			alias := recordCheck{record.Name, record.Zone, record.Target, dnsmessage.TypeCNAME}
			authoritative = append(authoritative, alias)
			recursive = append(recursive, alias)
			target, zone = record.Target, record.TargetZone
		}
		for _, address := range []struct {
			value string
			kind  dnsmessage.Type
		}{{record.IPv4, dnsmessage.TypeA}, {record.IPv6, dnsmessage.TypeAAAA}} {
			authoritative = append(authoritative, recordCheck{target, zone, address.value, address.kind})
			recursive = append(recursive, recordCheck{record.Name, record.Zone, address.value, address.kind})
		}
	}

	zones := make(map[string][][]string)
	seen := make(map[recordCheck]bool)
	for _, check := range authoritative {
		if seen[check] {
			continue
		}
		seen[check] = true
		servers, ok := zones[check.zone]
		if !ok {
			var err error
			servers, err = authoritativeServers(ctx, query, resolvers[0], check.zone)
			if err != nil {
				return err
			}
			zones[check.zone] = servers
		}
		for _, server := range servers {
			answer, endpoint, err := queryAuthority(ctx, query, server, check)
			if err != nil {
				return err
			}
			if err := checkAnswer(answer, check, endpoint, true); err != nil {
				return err
			}
		}
	}

	clear(seen)
	for _, check := range recursive {
		if seen[check] {
			continue
		}
		seen[check] = true
		for _, resolver := range resolvers {
			answer, err := query(ctx, resolver, check.name, check.kind, true)
			if err != nil {
				return fmt.Errorf("recursive DNS %s: %s %s: %w", resolver, check.name, check.kind, err)
			}
			if err := checkAnswer(answer, check, resolver, false); err != nil {
				return err
			}
		}
	}
	return nil
}

func authoritativeServers(ctx context.Context, query readinessQuery, resolver, zone string) ([][]string, error) {
	answer, err := query(ctx, resolver, zone, dnsmessage.TypeNS, true)
	if err != nil {
		return nil, fmt.Errorf("discover DNS nameservers for %s: %w", zone, err)
	}
	if answer.RCode != dnsmessage.RCodeSuccess {
		return nil, fmt.Errorf("discover DNS nameservers for %s via %s: %s", zone, resolver, dnsStatus(answer.RCode))
	}
	var servers [][]string
	for _, rr := range answer.Answers {
		ns, ok := rr.Body.(*dnsmessage.NSResource)
		if !ok || dnsName(rr.Header.Name.String()) != dnsName(zone) {
			continue
		}
		var endpoints []string
		for _, kind := range []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA} {
			ips, err := query(ctx, resolver, ns.NS.String(), kind, true)
			if err != nil || ips.RCode != dnsmessage.RCodeSuccess {
				continue
			}
			for _, ip := range answerValues(ips, ns.NS.String(), kind, true) {
				if address, err := netip.ParseAddr(ip); err == nil {
					endpoints = append(endpoints, netip.AddrPortFrom(address, 53).String())
				}
			}
		}
		if len(endpoints) == 0 {
			return nil, fmt.Errorf("no public address for nameserver %s of %s", ns.NS, zone)
		}
		servers = append(servers, endpoints)
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("no public nameservers for %s", zone)
	}
	return servers, nil
}

func queryAuthority(ctx context.Context, query readinessQuery, endpoints []string, check recordCheck) (dnsmessage.Message, string, error) {
	var err error
	for _, endpoint := range endpoints {
		var answer dnsmessage.Message
		answer, err = query(ctx, endpoint, check.name, check.kind, false)
		if err == nil {
			return answer, endpoint, nil
		}
	}
	return dnsmessage.Message{}, "", fmt.Errorf("authoritative DNS %v: %s %s: %w", endpoints, check.name, check.kind, err)
}

func checkAnswer(answer dnsmessage.Message, check recordCheck, endpoint string, authoritative bool) error {
	scope := "recursive"
	if authoritative {
		scope = "authoritative"
	}
	if answer.RCode != dnsmessage.RCodeSuccess || (authoritative && !answer.Authoritative) {
		return fmt.Errorf("%s DNS %s: %s %s expected %q, got %s (authoritative=%t)",
			scope, endpoint, check.name, strings.TrimPrefix(check.kind.String(), "Type"), check.value, dnsStatus(answer.RCode), answer.Authoritative)
	}
	got := answerValues(answer, check.name, check.kind, !authoritative)
	want := check.value
	if check.kind == dnsmessage.TypeCNAME {
		want = dnsName(want)
	} else if addr, err := netip.ParseAddr(want); err == nil {
		want = addr.String()
	}
	if (want == "" && len(got) == 0) || (len(got) == 1 && got[0] == want) {
		return nil
	}
	return fmt.Errorf("%s DNS %s: %s %s expected %q, got %v", scope, endpoint, check.name, strings.TrimPrefix(check.kind.String(), "Type"), want, got)
}

func answerValues(answer dnsmessage.Message, name string, kind dnsmessage.Type, follow bool) []string {
	name = dnsName(name)
	// Recursive address answers can include the complete CNAME chain.
	for range len(answer.Answers) {
		previous := name
		if follow && kind != dnsmessage.TypeCNAME {
			for _, rr := range answer.Answers {
				if target, ok := rr.Body.(*dnsmessage.CNAMEResource); ok && dnsName(rr.Header.Name.String()) == name {
					name = dnsName(target.CNAME.String())
					break
				}
			}
		}
		if name == previous {
			break
		}
	}
	var values []string
	for _, rr := range answer.Answers {
		if rr.Header.Type != kind || dnsName(rr.Header.Name.String()) != name {
			continue
		}
		var value string
		switch record := rr.Body.(type) {
		case *dnsmessage.AResource:
			value = netip.AddrFrom4(record.A).String()
		case *dnsmessage.AAAAResource:
			value = netip.AddrFrom16(record.AAAA).String()
		case *dnsmessage.CNAMEResource:
			value = dnsName(record.CNAME.String())
		}
		if value != "" && !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	return values
}

func dnsName(name string) string {
	return strings.ToLower(strings.TrimSuffix(name, "."))
}

func dnsStatus(code dnsmessage.RCode) string {
	switch code {
	case dnsmessage.RCodeSuccess:
		return "NOERROR"
	case dnsmessage.RCodeNameError:
		return "NXDOMAIN"
	case dnsmessage.RCodeServerFailure:
		return "SERVFAIL"
	case dnsmessage.RCodeRefused:
		return "REFUSED"
	default:
		return code.String()
	}
}
