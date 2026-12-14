package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

func TestHostedSecretsRejectInlineEnvAndAcceptKeyVaultAndConfinedFiles(t *testing.T) {
	dir := t.TempDir()
	policyPath := filepath.Join(dir, "cao.json")
	if err := os.WriteFile(policyPath, []byte(`{"control-plane":{"web":{"host":{
		"target":{"module":"container","replicas":1},
		"operational-store":{"backend":"memory","single-process":true,"allow-volatile":true}
	}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	queriesPath := filepath.Join(dir, "queries.json")
	if err := os.WriteFile(queriesPath, []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	kvSecrets := map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
		"github-client-secret": "kv-oauth-client-secret",
		"session-secret":       strings.Repeat("k", 32),
		"webhook-secret":       strings.Repeat("h", 32),
	}
	kvClient := &http.Client{
		Transport: secretVaultRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "cao-test.vault.azure.net" || r.URL.Query().Get("api-version") != "7.4" {
				t.Fatalf("unexpected Key Vault request URL: %s", r.URL)
			}
			if r.Header.Get("Authorization") != "Bearer mi-token" {
				return &http.Response{
					StatusCode: http.StatusUnauthorized,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) < 2 || parts[0] != "secrets" {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}
			val, ok := kvSecrets[parts[1]]
			if !ok {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}
			payload, err := json.Marshal(map[string]string{"value": val})
			if err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(string(payload))),
			}, nil
		}),
	}

	resetHostedEnv := func() {
		for _, k := range []string{
			"CAO_POLICY_PATH",
			"CAO_POSTGRES_URL",
			"CAO_POSTGRES_URL_FILE",
			"PGPASSWORD",
			"CAO_REDIS_URL",
			"CAO_REDIS_URL_FILE",
			"CAO_SOURCE_DIRECTORY",
			"CAO_EXTERNAL_INGESTION",
			"CAO_COLLECT_APP_ID",
			"CAO_COLLECT_PRIVATE_KEY",
			"CAO_COLLECT_PRIVATE_KEY_FILE",
			"CAO_HOSTED_CLI_GITHUB_APP_ID",
			"CAO_HOSTED_CLI_GITHUB_PRIVATE_KEY",
			"CAO_TOKEN_BROKER_GITHUB_APP_ID",
			"CAO_TOKEN_BROKER_GITHUB_PRIVATE_KEY",
			"CAO_ALLOWED_HOSTS",
			"CAO_TRUSTED_PROXY_CIDRS",
			"CAO_GITHUB_CLIENT_ID",
			"CAO_GITHUB_CLIENT_SECRET",
			"CAO_GITHUB_CLIENT_SECRET_KEY_VAULT_SECRET_URL",
			"CAO_GITHUB_REDIRECT_URL",
			"CAO_GITHUB_ALLOWED_ORGS",
			"CAO_GITHUB_ADMIN_USERS",
			"CAO_SESSION_SECRET",
			"CAO_SESSION_SECRET_PREVIOUS",
			"CAO_GITHUB_WEBHOOK_SECRET",
			"CAO_GITHUB_WEBHOOK_SECRET_PREVIOUS",
			"CAO_SECRET_VAULT_DIR",
			"CAO_SECRET_VAULT_URL",
			"CREDENTIALS_DIRECTORY",
		} {
			t.Setenv(k, "")
		}
		t.Setenv("CAO_POLICY_PATH", policyPath)
		t.Setenv("CAO_EXTERNAL_INGESTION", "true")
		t.Setenv("CAO_ALLOWED_HOSTS", "dashboard.example")
		t.Setenv("CAO_TRUSTED_PROXY_CIDRS", "10.45.0.0/23")
		t.Setenv("CAO_GITHUB_CLIENT_ID", "oauth-client-id")
		t.Setenv("CAO_GITHUB_REDIRECT_URL", "https://dashboard.example/auth/callback")
		t.Setenv("CAO_GITHUB_ALLOWED_ORGS", "octo-org")
		t.Setenv("CAO_GITHUB_ADMIN_USERS", "octo-admin")
	}

	vaultDir := filepath.Join(dir, "vault")
	if err := os.Mkdir(vaultDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeVault := func(files map[string]string) {
		entries, _ := os.ReadDir(vaultDir)
		for _, e := range entries {
			_ = os.Remove(filepath.Join(vaultDir, e.Name()))
		}
		for name, val := range files {
			if err := os.WriteFile(filepath.Join(vaultDir, name), []byte(val), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	inlineCases := []struct {
		name      string
		envKey    string
		envVal    string
		extraEnv  map[string]string
		vaultSeed map[string]string
	}{
		{
			name:   "OAuthClientSecret",
			envKey: "CAO_GITHUB_CLIENT_SECRET",
			envVal: "inline-oauth-secret-leak-probe",
			vaultSeed: map[string]string{
				"CAO_SESSION_SECRET":        strings.Repeat("s", 32),
				"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("w", 32),
			},
		},
		{
			name:   "SessionSecret",
			envKey: "CAO_SESSION_SECRET",
			envVal: strings.Repeat("i", 32),
			vaultSeed: map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
				"CAO_GITHUB_CLIENT_SECRET":  "vault-oauth",
				"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("w", 32),
			},
		},
		{
			name:   "PreviousSessionSecret",
			envKey: "CAO_SESSION_SECRET_PREVIOUS",
			envVal: strings.Repeat("p", 32),
			vaultSeed: map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
				"CAO_GITHUB_CLIENT_SECRET":  "vault-oauth",
				"CAO_SESSION_SECRET":        strings.Repeat("s", 32),
				"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("w", 32),
			},
		},
		{
			name:   "WebhookSecret",
			envKey: "CAO_GITHUB_WEBHOOK_SECRET",
			envVal: strings.Repeat("z", 32),
			vaultSeed: map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
				"CAO_GITHUB_CLIENT_SECRET": "vault-oauth",
				"CAO_SESSION_SECRET":       strings.Repeat("s", 32),
			},
		},
		{
			name:   "PreviousWebhookSecret",
			envKey: "CAO_GITHUB_WEBHOOK_SECRET_PREVIOUS",
			envVal: strings.Repeat("q", 32),
			vaultSeed: map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
				"CAO_GITHUB_CLIENT_SECRET":  "vault-oauth",
				"CAO_SESSION_SECRET":        strings.Repeat("s", 32),
				"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("w", 32),
			},
		},
		{
			name:     "CollectorPrivateKey",
			envKey:   "CAO_COLLECT_PRIVATE_KEY",
			envVal:   string(pemKey),
			extraEnv: map[string]string{"CAO_COLLECT_APP_ID": "99", "CAO_EXTERNAL_INGESTION": ""},
			vaultSeed: map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
				"CAO_GITHUB_CLIENT_SECRET":  "vault-oauth",
				"CAO_SESSION_SECRET":        strings.Repeat("s", 32),
				"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("w", 32),
			},
		},
	}

	for _, tc := range inlineCases {
		t.Run("RejectInline_"+tc.name, func(t *testing.T) {
			resetHostedEnv()
			writeVault(tc.vaultSeed)
			t.Setenv("CAO_SECRET_VAULT_DIR", vaultDir)
			for k, v := range tc.extraEnv {
				t.Setenv(k, v)
			}
			t.Setenv(tc.envKey, tc.envVal)
			_, err := NewHostedAppFromEnv(
				t.Context(),
				"0.0.0.0:8080",
				"",
				"",
				hostedTestSite(t),
				queriesPath,
				queriesPath,
				false,
				"",
				"",
				log.New(io.Discard, "", 0),
				"memory",
			)
			if err == nil {
				t.Fatalf("expected inline %s to be rejected in hosted mode", tc.envKey)
			}
			if len(tc.envVal) >= 12 && strings.Contains(err.Error(), tc.envVal[:12]) {
				t.Fatalf("error disclosed inline secret material for %s: %v", tc.envKey, err)
			}
		})
	}

	t.Run("RejectInlinePostgresAndRedisPasswords", func(t *testing.T) {
		resetHostedEnv()
		pgPolicy := filepath.Join(dir, "cao.postgres.json")
		if err := os.WriteFile(pgPolicy, []byte(`{"control-plane":{"web":{"host":{
			"target":{"module":"container","replicas":1},
			"operational-store":{"backend":"postgres"}
		}}}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CAO_POLICY_PATH", pgPolicy)
		t.Setenv("CAO_POSTGRES_URL", "postgresql://runtime:inline-pg-pass@127.0.0.1:5432/cao?sslmode=disable")
		if _, err := StoreFromEnv(t.Context()); err == nil || strings.Contains(err.Error(), "inline-pg-pass") {
			t.Fatalf("expected inline Postgres password rejection without disclosure, got %v", err)
		}
		t.Setenv("CAO_POSTGRES_URL", "")

		redisPolicy := filepath.Join(dir, "cao.redis.json")
		if err := os.WriteFile(redisPolicy, []byte(`{"control-plane":{"web":{"host":{
			"target":{"module":"container","replicas":1},
			"operational-store":{"backend":"redis"}
		}}}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CAO_POLICY_PATH", redisPolicy)
		t.Setenv("CAO_REDIS_URL", "rediss://default:inline-redis-pass@cache.example:6380/0")
		if _, err := OperationalEnvironmentFromEnv(); err == nil || strings.Contains(err.Error(), "inline-redis-pass") {
			t.Fatalf("expected inline Redis password rejection without disclosure, got %v", err)
		}
	})

	t.Run("ResolveFromAzureKeyVaultManagedIdentity", func(t *testing.T) {
		resolver := &secretvault.Resolver{
			Mode:       secretvault.ModeHosted,
			HTTPClient: kvClient,
			Identity: tokenSourceFunc(func(context.Context) (string, error) {
				return "mi-token", nil
			}),
			LookupEnv: func(key string) (string, bool) {
				m := map[string]string{ // #nosec G101 -- Synthetic secret names, not credentials.
					"CAO_SECRET_VAULT_URL":                  "https://cao-test.vault.azure.net",
					"CAO_GITHUB_CLIENT_SECRET_SECRET_NAME":  "github-client-secret",
					"CAO_SESSION_SECRET_SECRET_NAME":        "session-secret",
					"CAO_GITHUB_WEBHOOK_SECRET_SECRET_NAME": "webhook-secret",
				}
				v, ok := m[key]
				return v, ok
			},
		}
		for envName, want := range map[string]string{ // #nosec G101 -- Synthetic test fixture, not a credential.
			"CAO_GITHUB_CLIENT_SECRET":  "kv-oauth-client-secret",
			"CAO_SESSION_SECRET":        strings.Repeat("k", 32),
			"CAO_GITHUB_WEBHOOK_SECRET": strings.Repeat("h", 32),
		} {
			got, _, err := resolver.ResolveRequiredString(t.Context(), secretvault.Spec{
				Name:      envName,
				TrimSpace: true,
			})
			if err != nil {
				t.Fatalf("resolve %s from Key Vault: %v", envName, err)
			}
			if got != want {
				t.Fatalf("resolved %s = %q, want %q", envName, got, want)
			}
		}
	})
}

type tokenSourceFunc func(context.Context) (string, error)

func (f tokenSourceFunc) AccessToken(ctx context.Context) (string, error) {
	return f(ctx)
}

type secretVaultRoundTripFunc func(*http.Request) (*http.Response, error)

func (f secretVaultRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
