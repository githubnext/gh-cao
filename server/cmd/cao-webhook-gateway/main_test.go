package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gateway "github.com/githubnext/gh-cao/server/internal/webhookgateway"
)

func TestProviderSecretsAreReceiveOnly(t *testing.T) {
	t.Setenv("CAO_GATEWAY_SOURCE_JIRA", strings.Repeat("x", 32))
	for _, role := range []string{"dispatch", "discover", "local"} {
		if err := validateRoleCredentials(role); err == nil || strings.Contains(err.Error(), strings.Repeat("x", 32)) {
			t.Fatal("provider credential escaped receive process or appeared in an error", role)
		}
	}
	t.Setenv("CAO_GATEWAY_RECEIVE_KEY_FILE", "")
	t.Setenv("CAO_GATEWAY_DISPATCH_KEY_FILE", "")
	if err := validateRoleCredentials("receive"); err != nil {
		t.Fatal("receive role rejected its native verification secret", err)
	}
}

func TestRoleCredentialIsolation(t *testing.T) {
	for _, name := range []string{"CAO_GATEWAY_RECEIVE_KEY_FILE", "CAO_GATEWAY_DISPATCH_KEY_FILE",
		"CAO_GATEWAY_WEBHOOK_SECRET", "CAO_GATEWAY_PREVIOUS_WEBHOOK_SECRET"} {
		t.Setenv(name, "")
	}
	for _, name := range []string{"CAO_GATEWAY_RECEIVE_KEY_FILE", "CAO_GATEWAY_DISPATCH_KEY_FILE"} {
		t.Setenv(name, "/secret/not-for-ingress")
		err := validateRoleCredentials("receive")
		if err == nil || strings.Contains(err.Error(), "/secret") {
			t.Fatal("receiving credential separation failed")
		}
		t.Setenv(name, "")
	}
	t.Setenv("CAO_GATEWAY_WEBHOOK_SECRET", strings.Repeat("x", 32))
	if err := validateRoleCredentials("dispatch"); err == nil {
		t.Fatal("dispatch process accepted webhook secret")
	}
}

func TestGatewayListenerRequiresTLSOutsideLoopback(t *testing.T) {
	for _, address := range []string{"0.0.0.0:8081", "localhost:8081", "[::]:8081"} {
		err := serve(t.Context(), address, "", "", gateway.PolicySnapshot{}, gateway.PolicyLoader{}, nil, nil)
		if err == nil {
			t.Fatal("unencrypted public listener accepted")
		}
	}
}

func TestValidateListenerTransport(t *testing.T) {
	tests := []struct {
		name, address, certificate, key string
		wantErr                         string
	}{
		{name: "tls on any address", address: "0.0.0.0:8443", certificate: "cert.pem", key: "key.pem"},
		{name: "plaintext ipv4 loopback", address: "127.0.0.1:8081"},
		{name: "plaintext ipv6 loopback", address: "[::1]:8081"},
		{name: "certificate without key", address: "127.0.0.1:8081", certificate: "cert.pem", wantErr: "both certificate and private key"},
		{name: "key without certificate", address: "127.0.0.1:8081", key: "key.pem", wantErr: "both certificate and private key"},
		{name: "plaintext wildcard", address: "0.0.0.0:8081", wantErr: "numeric loopback"},
		{name: "plaintext hostname", address: "localhost:8081", wantErr: "numeric loopback"},
		{name: "plaintext without port", address: "127.0.0.1", wantErr: "numeric loopback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateListenerTransport(tt.address, tt.certificate, tt.key)
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("unexpected rejection: %v", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Fatalf("error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestPrivateKeyReadIsBounded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oversized.pem")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", (64<<10)+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadKey(path); err == nil {
		t.Fatal("oversized private key accepted")
	}
}

func TestGatewayRejectsMissingRoleWithoutInfrastructure(t *testing.T) {
	if err := run(t.Context(), []string{"--role=combined"}); err == nil {
		t.Fatal("combined credential role accepted")
	}
}

func TestIncompatibleRoleOptions(t *testing.T) {
	tests := []struct {
		name              string
		discover, local   bool
		receive, dispatch bool
	}{
		{"role", false, false, false, false},
		{"workflow", false, true, true, true},
		{"policy", true, true, false, false},
		{"listen", true, true, false, false},
		{"tls-cert", true, true, false, false},
		{"tls-key", true, true, false, false},
		{"repository", true, false, true, true},
		{"namespace", true, false, true, true},
		{"events", true, false, true, true},
		{"poll-interval", true, false, true, true},
		{"once", true, false, true, true},
		{"api-url", true, false, true, true},
		{"unknown", true, false, true, true},
	}
	for _, tt := range tests {
		for role, want := range map[string]bool{
			"discover": tt.discover, "local": tt.local, "receive": tt.receive, "dispatch": tt.dispatch,
		} {
			t.Run(role+"/"+tt.name, func(t *testing.T) {
				if got := incompatibleRoleOptions(role, tt.name); got != want {
					t.Errorf("incompatibleRoleOptions(%q, %q) = %t, want %t", role, tt.name, got, want)
				}
			})
		}
	}
}

func TestGatewayRejectsExplicitIncompatibleOptions(t *testing.T) {
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "CAO_GATEWAY_SOURCE_") {
			t.Setenv(name, "")
		}
	}
	for _, name := range []string{"CAO_GATEWAY_RECEIVE_KEY_FILE", "CAO_GATEWAY_DISPATCH_KEY_FILE",
		"CAO_GATEWAY_WEBHOOK_SECRET", "CAO_GATEWAY_PREVIOUS_WEBHOOK_SECRET"} {
		t.Setenv(name, "")
	}
	for _, args := range [][]string{
		{"--role=discover", "--listen=127.0.0.1:8081"},
		{"--role=local", "--policy="},
		{"--role=receive", "--workflow=example"},
		{"--role=dispatch", "--once=false"},
	} {
		err := run(t.Context(), args)
		if err == nil || err.Error() != "gateway discovery, local simulation, and production options cannot be combined" {
			t.Errorf("run(%q) = %v, want incompatible options error", args, err)
		}
	}
}

func TestIngressConcurrencyIsBoundedAndSlotsRecover(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	handler := boundedIngress(make(chan struct{}, 1), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, bounded := r.Context().Deadline(); !bounded {
			t.Error("ingress storage work lacks a deadline")
		}
		entered <- struct{}{}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	first := httptest.NewRecorder()
	go func() {
		defer close(done)
		handler.ServeHTTP(first, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	}()
	<-entered
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if rejected.Code != http.StatusServiceUnavailable {
		t.Fatal("saturated ingress did not backpressure")
	}
	close(release)
	<-done
	if first.Code != http.StatusNoContent {
		t.Fatal("admitted request failed")
	}
	recovered := httptest.NewRecorder()
	handler.ServeHTTP(recovered, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if recovered.Code != http.StatusNoContent {
		t.Fatal("ingress slot leaked")
	}
}
