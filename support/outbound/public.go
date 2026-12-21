package outbound

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// PublicOnly fetches documents from addresses that clients name, such as OAuth client metadata. It refuses private,
// loopback and link-local addresses and doesn't follow redirects, so a client can't point Waystation at its own network.
func PublicOnly() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if ip := addrPort.Addr().Unmap(); !ip.IsGlobalUnicast() || ip.IsPrivate() || sharedAddressSpace.Contains(ip) {
				return fmt.Errorf("outbound: %s isn't a public address", ip)
			}

			return nil
		},
	}

	return &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("outbound: redirects aren't followed")
		},
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, address)
			},
			ForceAttemptHTTP2: true,
			TLSClientConfig: &tls.Config{
				MinVersion:       tls.VersionTLS12,
				CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
			},
		},
	}
}

// sharedAddressSpace is carrier-grade NAT space, which netip doesn't count as private.
var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")
