package usermodel

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var errDestination = errors.New("模型服务地址必须是可直接访问的公网 HTTPS 地址")

var specialNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("168.63.129.16/32"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}
var publicIPv6 = netip.MustParsePrefix("2000::/3")

func publicAddress(address netip.Addr) bool {
	if address.Zone() != "" {
		return false
	}
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() || address.Is6() && !publicIPv6.Contains(address) {
		return false
	}
	for _, network := range specialNetworks {
		if network.Contains(address) {
			return false
		}
	}
	return true
}

func normalizeURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || len(raw) > 2048 || u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") {
		return "", errDestination
	}
	if port := u.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return "", errDestination
		}
	}
	host := u.Hostname()
	if ip, err := netip.ParseAddr(host); err == nil {
		if !publicAddress(ip) {
			return "", errDestination
		}
	} else if !strings.Contains(strings.TrimSuffix(host, "."), ".") || strings.ContainsAny(host, "%\\") {
		return "", errDestination
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func NewHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	return &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return errDestination },
		Transport: &http.Transport{
			// This dedicated transport bypasses environment proxies. TLS still checks the original hostname.
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(address)
				if err != nil {
					return nil, errDestination
				}
				addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
				if err != nil || len(addresses) == 0 {
					return nil, errDestination
				}
				locals, err := net.InterfaceAddrs()
				if err != nil {
					return nil, errDestination
				}
				for _, ip := range addresses {
					if !publicAddress(ip) {
						return nil, errDestination
					}
					for _, local := range locals {
						if subnet, err := netip.ParsePrefix(local.String()); err == nil && subnet.Addr().Unmap() == ip.Unmap() {
							return nil, errDestination
						}
					}
				}
				for _, ip := range addresses {
					conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
					if err == nil {
						return conn, nil
					}
				}
				return nil, errDestination
			},
			TLSHandshakeTimeout:    10 * time.Second,
			ResponseHeaderTimeout:  timeout,
			IdleConnTimeout:        60 * time.Second,
			MaxIdleConns:           64,
			MaxIdleConnsPerHost:    2,
			MaxResponseHeaderBytes: 64 << 10,
		},
	}
}
