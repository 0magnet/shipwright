//go:build js

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"os"
	"time"

	"cmd/go/internal/vnet"
)

// proxyInstall runs before main, so module downloads use the proxy.
var _ = proxyInstall()

// proxyInstall sends cmd/go's HTTP through the proxy the environment names.
// In a page Go's transport otherwise uses fetch, which CORS stops for
// proxy.golang.org. The proxy listens on the page's loopback (bottle's vnet),
// as in the skywire desk, which exports ALL_PROXY=socks5h://127.0.0.1:4445.
func proxyInstall() bool {
	if all := firstEnv("ALL_PROXY", "all_proxy"); all != "" {
		for _, n := range []string{"HTTPS_PROXY", "HTTP_PROXY"} {
			if firstEnv(n) == "" {
				os.Setenv(n, all)
			}
		}
	}
	if firstEnv("HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy") == "" {
		return false
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM([]byte(proxyRootsPEM))
	t := http.DefaultTransport.(*http.Transport)
	t.Proxy = http.ProxyFromEnvironment
	t.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
		return vnet.DialTimeout(network, address, 20*time.Second)
	}
	t.TLSClientConfig = &tls.Config{RootCAs: roots}
	return true
}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}
