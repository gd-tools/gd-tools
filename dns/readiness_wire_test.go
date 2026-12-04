package dns

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestDNSQueryRetriesTruncatedUDPOverTCP(t *testing.T) {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp4", tcp.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()

	udpResult := make(chan error, 1)
	go func() {
		buffer := make([]byte, 4096)
		n, from, err := udp.ReadFrom(buffer)
		if err == nil {
			data, packErr := dnsTestReply(buffer[:n], true)
			err = packErr
			if err == nil {
				_, err = udp.WriteTo(data, from)
			}
		}
		udpResult <- err
	}()
	tcpResult := make(chan error, 1)
	go func() {
		conn, err := tcp.Accept()
		if err == nil {
			defer conn.Close()
			var length uint16
			err = binary.Read(conn, binary.BigEndian, &length)
			if err == nil {
				request := make([]byte, length)
				_, err = io.ReadFull(conn, request)
				if err == nil {
					reply, packErr := dnsTestReply(request, false)
					err = packErr
					if err == nil {
						_, err = conn.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(reply))), reply...))
					}
				}
			}
		}
		tcpResult <- err
	}()

	answer, err := queryDNS(t.Context(), tcp.Addr().String(), "app.example.test", dnsmessage.TypeA, false)
	if err != nil || !answer.Authoritative || answer.Truncated {
		t.Fatalf("TCP DNS response = %+v, %v", answer, err)
	}
	for _, result := range []chan error{udpResult, tcpResult} {
		if err := <-result; err != nil {
			t.Fatal(err)
		}
	}
}

func dnsTestReply(request []byte, truncated bool) ([]byte, error) {
	var message dnsmessage.Message
	if err := message.Unpack(request); err != nil {
		return nil, err
	}
	if message.RecursionDesired || len(message.Questions) != 1 || message.Questions[0].Name.String() != "app.example.test." {
		return nil, fmt.Errorf("unexpected authoritative DNS question: %v", message.Questions)
	}
	message.Response, message.Authoritative, message.Truncated = true, true, truncated
	return message.Pack()
}
