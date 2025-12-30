package sshlib

import (
	"context"
	"fmt"
	"net"
	"time"

	"golang.org/x/net/proxy"
)

// createSOCKS5Dialer creates a dialer that routes through a SOCKS5 proxy
// proxyAddress: address of the proxy (e.g., "127.0.0.1:1080")
// username: SOCKS5 username (use "tsnet" for Tailscale)
// password: SOCKS5 password (proxy credential from Tailscale)
func createSOCKS5Dialer(proxyAddress, username, password string) (proxy.Dialer, error) {
	var auth *proxy.Auth
	if username != "" || password != "" {
		auth = &proxy.Auth{
			User:     username,
			Password: password,
		}
	}
	
	dialer, err := proxy.SOCKS5("tcp", proxyAddress, auth, &net.Dialer{
		Timeout: 10 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create SOCKS5 proxy dialer: %w", err)
	}
	return dialer, nil
}

// ContextDialer wraps a proxy.Dialer to provide DialContext
type ContextDialer struct {
	d proxy.Dialer
}

func (cd *ContextDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return cd.d.Dial(network, address)
}

func newContextDialer(d proxy.Dialer) *ContextDialer {
	return &ContextDialer{d: d}
}
