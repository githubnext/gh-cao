package server

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/redisx"
)

func TestPlatformHealthServesProbesWithoutProxyPolicyOrDetails(t *testing.T) {
	address, closeRedis := fakeRedis(t)
	t.Cleanup(closeRedis)
	client, err := redisx.New("redis://" + address)
	if err != nil {
		t.Fatal(err)
	}
	app, err := New(t.Context(), redisx.NewStore(client, "probe-test"), Config{
		Database:      integrationDatabase(t),
		HostProfile:   platformHostProfile(),
		SiteDirectory: hostedTestSite(t),
		Proxy:         ProxyPolicy{AllowedHosts: []string{"dashboard.example.com"}, RequireHTTPS: true},
		GitHubOAuth:   validOAuthConfig("https://github.test"),
	})
	if err != nil {
		t.Fatal(err)
	}
	app.accessToken = "probe-test-access-token"
	probe := func(handler http.Handler, path string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://10.45.0.12:8081"+path, nil)
		request.RemoteAddr = "203.0.113.9:40000"
		request.Header.Set("Authorization", "Bearer probe-test-access-token")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	if response := probe(app.Handler(), "/api/v1/health"); response.Code != http.StatusMisdirectedRequest {
		t.Fatalf("main listener accepted a direct pod probe: %d", response.Code)
	}
	health := app.PlatformHealthHandler()
	for _, path := range []string{"/startupz", "/livez"} {
		if response := probe(health, path); response.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, response.Code)
		}
	}
	ready := probe(health, "/readyz")
	if ready.Code != http.StatusOK && ready.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness returned %d", ready.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(ready.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"revision", "counts", "sourceCount", "rowCount"} {
		if _, ok := payload[key]; ok {
			t.Fatalf("probe listener disclosed health detail %q", key)
		}
	}
	if response := probe(health, "/api/v1/query"); response.Code != http.StatusNotFound {
		t.Fatalf("probe listener served a non-probe route: %d", response.Code)
	}
}

func TestSetPlatformHealthListenRejectsInvalidAddresses(t *testing.T) {
	app := newAzureTestApp(t, fakeGitHub(t, fakeGitHubOptions{membershipState: "active", accessExpiresIn: 3600}).URL)
	app.config.Listen = "0.0.0.0:8080"
	for _, address := range []string{"8081", "localhost:8081", "0.0.0.0:http", "0.0.0.0:8080"} {
		if err := app.SetPlatformHealthListen(address); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	if err := app.SetPlatformHealthListen("0.0.0.0:8081"); err != nil {
		t.Fatal(err)
	}
}

func TestServePlatformHealthStartsAndStopsListener(t *testing.T) {
	var listenConfig net.ListenConfig
	reserved, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := reserved.Addr().String()
	app := &App{config: Config{HealthListen: address}}
	if _, err := app.servePlatformHealth(t.Context()); err == nil {
		t.Fatal("started on an address already in use")
	}
	if err := reserved.Close(); err != nil {
		t.Fatal(err)
	}
	stop, err := app.servePlatformHealth(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 2 * time.Second}
	get := func() (*http.Response, error) {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+address+"/livez", nil)
		if err != nil {
			t.Fatal(err)
		}
		return client.Do(request)
	}
	response, err := get()
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("/livez returned %d", response.StatusCode)
	}
	stop()
	if response, err := get(); err == nil {
		_ = response.Body.Close()
		t.Fatal("platform health listener still served after stop")
	}
}
