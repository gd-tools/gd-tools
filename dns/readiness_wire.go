package dns

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func queryDNS(ctx context.Context, endpoint, name string, kind dnsmessage.Type, recursive bool) (dnsmessage.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	qname, err := dnsmessage.NewName(dnsName(name) + ".")
	if err != nil {
		return dnsmessage.Message{}, err
	}
	var id [2]byte
	if _, err := rand.Read(id[:]); err != nil {
		return dnsmessage.Message{}, err
	}
	request := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: binary.BigEndian.Uint16(id[:]), RecursionDesired: recursive},
		Questions: []dnsmessage.Question{{Name: qname, Type: kind, Class: dnsmessage.ClassINET}},
	}
	wire, err := request.Pack()
	if err != nil {
		return dnsmessage.Message{}, err
	}
	answer, err := exchangeDNS(ctx, "udp", endpoint, wire)
	if err == nil && answer.Truncated {
		answer, err = exchangeDNS(ctx, "tcp", endpoint, wire)
	}
	if err != nil {
		return dnsmessage.Message{}, err
	}
	if !answer.Response || answer.ID != request.ID || answer.Truncated || len(answer.Questions) != 1 ||
		answer.Questions[0].Type != kind || answer.Questions[0].Class != dnsmessage.ClassINET ||
		dnsName(answer.Questions[0].Name.String()) != dnsName(name) {
		return dnsmessage.Message{}, fmt.Errorf("invalid DNS response")
	}
	return answer, nil
}

func exchangeDNS(ctx context.Context, network, endpoint string, request []byte) (dnsmessage.Message, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, network, endpoint)
	if err != nil {
		return dnsmessage.Message{}, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	var response []byte
	if network == "tcp" {
		request = append(binary.BigEndian.AppendUint16(nil, uint16(len(request))), request...)
	}
	if _, err := conn.Write(request); err != nil {
		return dnsmessage.Message{}, err
	}
	if network == "tcp" {
		var length uint16
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return dnsmessage.Message{}, err
		}
		response = make([]byte, length)
		if _, err := io.ReadFull(conn, response); err != nil {
			return dnsmessage.Message{}, err
		}
	} else {
		response = make([]byte, 4096)
		n, err := conn.Read(response)
		if err != nil {
			return dnsmessage.Message{}, err
		}
		response = response[:n]
		if n >= 12 && response[2]&0x02 != 0 {
			return dnsmessage.Message{Header: dnsmessage.Header{Truncated: true}}, nil
		}
	}
	var answer dnsmessage.Message
	err = answer.Unpack(response)
	return answer, err
}
