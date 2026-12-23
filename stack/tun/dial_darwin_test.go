package tun

import (
	"context"
	"net"
	"testing"

	"github.com/mythologyli/zju-connect/client"
)

type stubNoTCPTunnelClient struct {
	client.Client
}

func (stubNoTCPTunnelClient) CanUseTCPTunnel() bool { return false }

// TestDialWithoutAddRouteDoesNotPanic verifies that DialUDP and DialTCP do not
// panic on macOS when TUN mode starts without calling AddRoute (nil ipSet).
func TestDialWithoutAddRouteDoesNotPanic(t *testing.T) {
	s := &Stack{
		endpoint: &Endpoint{
			client: stubNoTCPTunnelClient{},
		},
	}

	udpConn, err := s.DialUDP(context.Background(), &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 53,
	})
	if err == nil && udpConn != nil {
		_ = udpConn.Close()
	}

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen loopback tcp: %v", err)
	}
	defer ln.Close()

	tcpConn, err := s.DialTCP(context.Background(), ln.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatalf("DialTCP failed unexpectedly: %v", err)
	}
	_ = tcpConn.Close()
}
