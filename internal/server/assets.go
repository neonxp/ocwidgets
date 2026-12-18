package server

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxAssetBytes = 4 << 20

// SaaS is the shared-host mode: local files and private networks are forbidden.
var SaaS bool

func loadBytes(u string, base string) ([]byte, error) {
	var b []byte
	var err error
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		b, err = fetchURL(u)
	} else {
		if SaaS {
			return nil, fmt.Errorf("local files are unavailable in saas mode (%s)", u)
		}
		b, err = os.ReadFile(resolvePath(strings.TrimPrefix(u, "file://"), base))
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", u, err)
	}
	if len(b) > maxAssetBytes {
		return nil, fmt.Errorf("%s exceeds %d MB", u, maxAssetBytes>>20)
	}
	return b, nil
}

func isPrivate(ip netip.Addr) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast()
}

func saasDial(ctx context.Context, dialer *net.Dialer, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if isPrivate(ip) {
			return nil, fmt.Errorf("access to private address %s is forbidden", ip)
		}
	}
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
}

func fetchURL(u string) ([]byte, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if SaaS {
		d := &net.Dialer{Timeout: 10 * time.Second}
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return saasDial(ctx, d, network, addr)
		}
	}
	cl := &http.Client{Timeout: 20 * time.Second, Transport: tr}
	resp, err := cl.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxAssetBytes {
		return nil, fmt.Errorf("response exceeds %d MB", maxAssetBytes>>20)
	}
	return b, nil
}

func resolvePath(p, base string) string {
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
		return p
	}
	if filepath.IsAbs(p) || base == "" {
		return p
	}
	return filepath.Join(base, p)
}

func sessionBase(ctx context.Context, ss *mcp.ServerSession) string {
	if ss == nil {
		return ""
	}
	res, err := ss.ListRoots(ctx, nil)
	if err != nil || len(res.Roots) == 0 {
		return ""
	}
	u, err := url.Parse(res.Roots[0].URI)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return u.Path
}
