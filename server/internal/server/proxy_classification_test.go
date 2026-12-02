package server

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClassifyProxyRequestAcceptsDirectRequest(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://dashboard.example/", nil)
	request.Host = "dashboard.example"
	request.TLS = &tls.ConnectionState{}

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: true}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionNone {
		t.Fatalf("classifyProxyRequest = %q, want accepted", reason)
	}
}

func TestClassifyProxyRequestRejectsUntrustedPeer(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://internal.example/", nil)
	request.Host = "internal.example"
	request.RemoteAddr = "203.0.113.10:12345"
	request.Header.Set("X-Forwarded-Host", "dashboard.example")
	request.Header.Set("X-Forwarded-Proto", "https")

	prefix := netip.MustParsePrefix("127.0.0.0/8")
	policy := ProxyPolicy{
		AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: true,
		TrustForwarded: true, TrustedProxyPrefixes: []netip.Prefix{prefix},
	}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionUntrustedPeer {
		t.Fatalf("classifyProxyRequest = %q, want %q", reason, proxyRejectionUntrustedPeer)
	}
}

func TestClassifyProxyRequestContainerAppsPeer(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://dashboard.example/", nil)
	request.Host = "dashboard.example"
	request.Header.Set("X-Forwarded-Proto", "https")
	prefixes, err := parseTrustedProxyPrefixes("100.100.0.0/17")
	if err != nil {
		t.Fatal(err)
	}
	policy := ProxyPolicy{
		AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: true,
		TrustForwarded: true, TrustedProxyPrefixes: prefixes,
	}
	request.RemoteAddr = "100.100.0.40:12345"
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionNone {
		t.Fatalf("classifyProxyRequest = %q, want accepted", reason)
	}
	request.RemoteAddr = "100.100.128.1:12345"
	request.Header.Set("X-Forwarded-Host", "dashboard.example")
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionUntrustedPeer {
		t.Fatalf("classifyProxyRequest = %q, want %q", reason, proxyRejectionUntrustedPeer)
	}
}

func TestContainerAppsProxyLoginBoundary(t *testing.T) {
	app := newAzureTestApp(t, "https://github.example")
	prefixes, err := parseTrustedProxyPrefixes("100.100.0.0/17")
	if err != nil {
		t.Fatal(err)
	}
	app.config.Proxy.TrustForwarded = true
	app.config.Proxy.TrustedProxyPrefixes = prefixes
	for _, test := range []struct {
		peer string
		want int
	}{
		{"100.100.0.40:12345", http.StatusFound},
		{"100.100.128.1:12345", http.StatusMisdirectedRequest},
	} {
		t.Run(test.peer, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://dashboard.example.com/auth/login", nil)
			request.RemoteAddr = test.peer
			request.Header.Set("X-Forwarded-Proto", "https")
			response := httptest.NewRecorder()
			app.Handler().ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("login returned %d, want %d: %s", response.Code, test.want, response.Body.String())
			}
		})
	}
}

func TestClassifyProxyRequestRejectsEmptyHost(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://dashboard.example/", nil)
	request.Host = ""

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionEmptyHost {
		t.Fatalf("classifyProxyRequest = %q, want %q", reason, proxyRejectionEmptyHost)
	}
}

func TestClassifyProxyRequestRejectsHostNotAllowed(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://attacker.example/", nil)
	request.Host = "attacker.example"

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionHostNotAllowed {
		t.Fatalf("classifyProxyRequest = %q, want %q", reason, proxyRejectionHostNotAllowed)
	}
}

func TestClassifyProxyRequestRejectsInsecureRequest(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://dashboard.example/", nil)
	request.Host = "dashboard.example"

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: true}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionInsecureRequest {
		t.Fatalf("classifyProxyRequest = %q, want %q", reason, proxyRejectionInsecureRequest)
	}
}

func TestClassifyProxyRequestAcceptsInsecureRequestWhenNotRequired(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://dashboard.example/", nil)
	request.Host = "dashboard.example"

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: false}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionNone {
		t.Fatalf("classifyProxyRequest = %q, want accepted", reason)
	}
}

func TestClassifyProxyRequestPortIsStrippedFromHost(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://dashboard.example:8443/", nil)
	request.Host = "dashboard.example:8443"
	request.TLS = &tls.ConnectionState{}

	policy := ProxyPolicy{AllowedHosts: []string{"dashboard.example"}, RequireHTTPS: true}
	if reason := classifyProxyRequest(request, policy); reason != proxyRejectionNone {
		t.Fatalf("classifyProxyRequest = %q, want accepted", reason)
	}
}
