package main

import (
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
)

func TestIsolatedHandoff(t *testing.T) {
	if os.Getenv("MS_TEST_ISOLATED") != "1" {
		t.Skip("requires an isolated Linux network namespace")
	}
	interfaces, err := net.Interfaces()
	if err != nil || len(interfaces) == 0 {
		t.Fatal("could not verify network interfaces")
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback == 0 {
			t.Fatal("non-loopback interface present")
		}
	}
	// UDP connect checks the route without sending a datagram. Numeric
	// documentation addresses avoid DNS and real service endpoints.
	for _, target := range []struct{ network, ip string }{
		{"udp4", "192.0.2.1"},
		{"udp6", "2001:db8::1"},
	} {
		conn, err := net.DialUDP(target.network, nil, &net.UDPAddr{IP: net.ParseIP(target.ip), Port: 443})
		if conn != nil {
			conn.Close()
		}
		if !routeUnavailable(target.network, err) {
			t.Fatalf("missing evidence of %s route isolation", target.network)
		}
	}
	t.Run("handoff", TestDemo)
}

func routeUnavailable(network string, err error) bool {
	return errors.Is(err, syscall.ENETUNREACH) ||
		(network == "udp6" && errors.Is(err, syscall.EAFNOSUPPORT))
}

func TestIsolationRouteEvidence(t *testing.T) {
	for _, tc := range []struct {
		network string
		err     error
		want    bool
	}{
		{"udp4", nil, false},
		{"udp4", &net.OpError{Err: syscall.ENETUNREACH}, true},
		{"udp6", syscall.ENETUNREACH, true},
		{"udp6", syscall.EAFNOSUPPORT, true},
		{"udp4", syscall.EAFNOSUPPORT, false},
		{"udp6", syscall.EMFILE, false},
		{"udp4", syscall.EPERM, false},
	} {
		if routeUnavailable(tc.network, tc.err) != tc.want {
			t.Errorf("unexpected isolation verdict for %s, %v", tc.network, tc.err)
		}
	}
}
