package secretvault

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func mockResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func validIdentityJSON() string {
	return fmt.Sprintf(`{"access_token":"mi-token-1","token_type":"Bearer","expires_on":"%d"}`, time.Now().Add(time.Hour).Unix())
}

func TestKeyVaultAndManagedIdentity(t *testing.T) {
	envMap := map[string]string{}
	lookup := func(k string) (string, bool) {
		v, ok := envMap[k]
		return v, ok
	}

	calls := 0
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				if r.URL.Host != "169.254.169.254" || r.Header.Get("Metadata") != "true" ||
					r.URL.Query().Get("client_id") != "uami-123" ||
					r.URL.Query().Get("resource") != "https://vault.azure.net" {
					t.Fatalf("unexpected IMDS request: %v headers=%v", r.URL, r.Header)
				}
				return mockResponse(http.StatusOK, validIdentityJSON()), nil
			}
			if r.URL.String() != "https://cao-prod.vault.azure.net/secrets/session-key/v1?api-version=7.4" ||
				r.Header.Get("Authorization") != "Bearer mi-token-1" {
				t.Fatalf("unexpected Key Vault request: %v", r.URL)
			}
			return mockResponse(http.StatusOK, `{"value":"  vault-secret-value\n"}`), nil
		}),
	}

	kv := KeyVault{
		SecretURL:  "https://cao-prod.vault.azure.net/secrets/session-key/v1", // #nosec G101 -- Test fixture URL.
		ClientID:   "uami-123",
		HTTPClient: client,
		LookupEnv:  lookup,
	}
	raw, err := kv.ReadSecret(context.Background())
	if err != nil {
		t.Fatalf("ReadSecret failed: %v", err)
	}
	if string(raw) != "  vault-secret-value\n" {
		t.Fatalf("unexpected raw value: %q", string(raw))
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	if client.CheckRedirect != nil || client.Timeout != 0 {
		t.Fatal("caller HTTP client was mutated")
	}

	deniedKV := KeyVault{
		SecretURL: "https://cao-prod.vault.azure.net/secrets/session-key/v1", // #nosec G101 -- Test fixture URL.
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host == "169.254.169.254" {
					return mockResponse(http.StatusOK, validIdentityJSON()), nil
				}
				return mockResponse(http.StatusForbidden, `{"error":{"code":"Forbidden","message":"sensitive-body"}}`), nil
			}),
		},
		LookupEnv: lookup,
	}
	if _, err := deniedKV.ReadSecret(context.Background()); err == nil || strings.Contains(err.Error(), "sensitive-body") {
		t.Fatalf("expected sanitized HTTP 403 error, got %v", err)
	}
}

func TestBuildAndValidateKeyVaultURLs(t *testing.T) {
	urlStr, err := BuildKeyVaultSecretURL("https://cao-vault.vault.azure.net/", "oauth-client-secret/ver1")
	if err != nil {
		t.Fatalf("BuildKeyVaultSecretURL failed: %v", err)
	}
	if urlStr != "https://cao-vault.vault.azure.net/secrets/oauth-client-secret/ver1" {
		t.Fatalf("got %q", urlStr)
	}

	for _, badBase := range []string{
		"",
		"http://cao-vault.vault.azure.net",
		"https://evil.example",
		"https://cao-vault.vault.azure.net/extra",
		"https://cao-vault.vault.azure.net:443",
		"https://bad--vault.vault.azure.net",
		"https://cao-vault.vault.azure.net?x=1",
		"https://cao-vault.vault.azure.net#frag",
	} {
		if _, err := ValidateKeyVaultBaseURL(badBase); err == nil {
			t.Fatalf("accepted unsafe base URL %q", badBase)
		}
	}

	for _, badName := range []string{"", "../secret", "secret?x=1", "secret#frag", "a/b/c", "secret with space"} {
		if _, err := BuildKeyVaultSecretURL("https://cao-vault.vault.azure.net", badName); err == nil {
			t.Fatalf("accepted unsafe secret name %q", badName)
		}
	}
}

func TestConfinedFileVault(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced identically on Windows")
	}

	vaultDir := filepath.Join(t.TempDir(), "vault")
	if err := os.Mkdir(vaultDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Simulate Kubernetes atomic ..data/<secret> intra-directory symlink projection.
	dataDir := filepath.Join(vaultDir, "..2026_09_01")
	if err := os.Mkdir(dataDir, 0o755); err != nil { // #nosec G301 -- Simulates Kubernetes Secret ..data projection directory mode.
		t.Fatal(err)
	}
	backing := filepath.Join(dataDir, "CAO_SESSION_SECRET")
	if err := os.WriteFile(backing, []byte("projected-secret\n"), 0o440); err != nil { // #nosec G306 -- Simulates Kubernetes Secret defaultMode 0440.
		t.Fatal(err)
	}
	if err := os.Symlink("..2026_09_01", filepath.Join(vaultDir, "..data")); err != nil {
		t.Fatal(err)
	}
	projected := filepath.Join(vaultDir, "CAO_SESSION_SECRET")
	if err := os.Symlink(filepath.Join("..data", "CAO_SESSION_SECRET"), projected); err != nil {
		t.Fatal(err)
	}

	got, err := ReadFile(projected)
	if err != nil || string(got) != "projected-secret\n" {
		t.Fatalf("ReadFile projected symlink = %q, %v", string(got), err)
	}
	gotDir, found, err := ReadFromDir(vaultDir, "CAO_SESSION_SECRET")
	if err != nil || !found || string(gotDir) != "projected-secret\n" {
		t.Fatalf("ReadFromDir projected symlink = %q, found=%v, err=%v", string(gotDir), found, err)
	}
	if _, found, err := ReadFromDir(vaultDir, "ABSENT_SECRET"); err != nil || found {
		t.Fatalf("absent optional secret should return found=false, nil; got found=%v err=%v", found, err)
	}

	// Escaping symlink outside the confined directory must be blocked by os.OpenRoot.
	outsideDir := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(outsideDir, 0o700); err != nil {
		t.Fatal(err)
	}
	outsideSecret := filepath.Join(outsideDir, "secret")
	if err := os.WriteFile(outsideSecret, []byte("escaped"), 0o400); err != nil {
		t.Fatal(err)
	}
	escapeLink := filepath.Join(vaultDir, "ESCAPE")
	if err := os.Symlink(outsideSecret, escapeLink); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(escapeLink); err == nil {
		t.Fatal("escaping symlink was accepted")
	}
	if _, _, err := ReadFromDir(vaultDir, "../outside/secret"); err == nil {
		t.Fatal("traversal fileName was accepted")
	}

	// World-readable file (0644) and group-writable file (0660) must be rejected.
	for _, perm := range []os.FileMode{0o644, 0o604, 0o660} {
		badFile := filepath.Join(vaultDir, fmt.Sprintf("perm-%04o", perm))
		if err := os.WriteFile(badFile, []byte("secret"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(badFile, perm); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadFile(badFile); err == nil {
			t.Fatalf("accepted insecure file mode %04o", perm)
		}
	}

	// Empty and oversized files must be rejected.
	emptyFile := filepath.Join(vaultDir, "empty")
	if err := os.WriteFile(emptyFile, nil, 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(emptyFile); err == nil {
		t.Fatal("accepted empty secret file")
	}
	oversized := filepath.Join(vaultDir, "oversized")
	if err := os.WriteFile(oversized, make([]byte, MaxSecretBytes+1), 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(oversized); err == nil {
		t.Fatal("accepted oversized secret file")
	}

	// Group- or world-writable vault directory must be rejected.
	insecureDir := filepath.Join(t.TempDir(), "world-writable")
	if err := os.Mkdir(insecureDir, 0o700); err != nil {
		t.Fatal(err)
	}
	validFile := filepath.Join(insecureDir, "SECRET")
	if err := os.WriteFile(validFile, []byte("secret"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(insecureDir, 0o777); err != nil { // #nosec G302 -- Negative test verifying world-writable parent rejection.
		t.Fatal(err)
	}
	if _, err := ReadFile(validFile); err == nil {
		t.Fatal("accepted secret inside world-writable parent directory")
	}
}

func TestResolverHostedRejectsInlineSecretsAndHonorsPrecedence(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced identically on Windows")
	}

	dir := filepath.Join(t.TempDir(), "secrets")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	fileSecret := filepath.Join(dir, "explicit-file")
	if err := os.WriteFile(fileSecret, []byte("from-file\n"), 0o400); err != nil {
		t.Fatal(err)
	}
	dirSecret := filepath.Join(dir, "CAO_SESSION_SECRET")
	if err := os.WriteFile(dirSecret, []byte("from-dir\n"), 0o440); err != nil { // #nosec G306 -- Simulates Kubernetes Secret defaultMode 0440.
		t.Fatal(err)
	}

	env := map[string]string{ // #nosec G101 -- Synthetic fixture, not a credential.
		"CAO_SESSION_SECRET": "raw-inline-secret-value",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "169.254.169.254" {
				if r.URL.Query().Get("client_id") != "azure-uami" {
					t.Fatalf("expected AZURE_CLIENT_ID fallback, got %q", r.URL.Query().Get("client_id"))
				}
				return mockResponse(http.StatusOK, validIdentityJSON()), nil
			}
			return mockResponse(http.StatusOK, `{"value":"from-key-vault\n"}`), nil
		}),
	}
	spec := Spec{
		Name:           "CAO_SESSION_SECRET",
		AllowBase64Env: "CAO_SESSION_SECRET_BASE64",
		TrimSpace:      true,
	}

	// Hosted mode rejects raw inline env secrets and never leaks the secret value in error messages.
	hosted := &Resolver{Mode: ModeHosted, LookupEnv: lookup, HTTPClient: client}
	if _, _, err := hosted.ResolveRequiredString(context.Background(), spec); err == nil || strings.Contains(err.Error(), "raw-inline-secret-value") {
		t.Fatalf("expected sanitized hosted inline error, got %v", err)
	}

	// Hosted mode also rejects base64 inline env secrets.
	delete(env, "CAO_SESSION_SECRET")
	env["CAO_SESSION_SECRET_BASE64"] = base64.StdEncoding.EncodeToString([]byte("inline-b64"))
	if _, _, err := hosted.ResolveRequiredString(context.Background(), spec); err == nil || strings.Contains(err.Error(), "inline-b64") {
		t.Fatalf("expected hosted base64 inline rejection, got %v", err)
	}

	// Local mode permits inline fallback.
	local := &Resolver{Mode: ModeLocal, LookupEnv: lookup, HTTPClient: client}
	val, src, err := local.ResolveRequiredString(context.Background(), spec)
	if err != nil || val != "inline-b64" || src != SourceEnv {
		t.Fatalf("local base64 fallback = %q, %v, %v", val, src, err)
	}

	// Precedence: vault directory beats inline env (and satisfies hosted mode even if inline env is also present).
	env["CAO_SESSION_SECRET"] = "raw-inline-secret-value"
	env[VaultDirEnv] = dir
	val, src, err = hosted.ResolveRequiredString(context.Background(), spec)
	if err != nil || val != "from-dir" || src != SourceDirectory {
		t.Fatalf("vault dir resolution = %q, %v, %v", val, src, err)
	}

	// Missing file in vault directory while inline env is set still fails closed in hosted mode!
	otherSpec := Spec{Name: "CAO_GITHUB_CLIENT_SECRET", TrimSpace: true}
	env["CAO_GITHUB_CLIENT_SECRET"] = "inline-oauth-secret"
	if _, _, err := hosted.ResolveRequiredString(context.Background(), otherSpec); err == nil {
		t.Fatal("missing vault-dir file fell back to inline env in hosted mode")
	}

	// Precedence: explicit <Name>_FILE beats vault directory.
	env["CAO_SESSION_SECRET_FILE"] = fileSecret
	val, src, err = hosted.ResolveRequiredString(context.Background(), spec)
	if err != nil || val != "from-file" || src != SourceFile {
		t.Fatalf("file resolution = %q, %v, %v", val, src, err)
	}

	// Precedence: CAO_SECRET_VAULT_URL + <Name>_SECRET_NAME beats file.
	env["AZURE_CLIENT_ID"] = "azure-uami"
	env[VaultURLEnv] = "https://cao-vault.vault.azure.net"
	env["CAO_SESSION_SECRET_SECRET_NAME"] = "session-secret"
	val, src, err = hosted.ResolveRequiredString(context.Background(), spec)
	if err != nil || val != "from-key-vault" || src != SourceKeyVault {
		t.Fatalf("named Key Vault resolution = %q, %v, %v", val, src, err)
	}

	// Precedence: explicit <Name>_KEY_VAULT_SECRET_URL beats all others.
	env["CAO_SESSION_SECRET_KEY_VAULT_SECRET_URL"] = "https://cao-vault.vault.azure.net/secrets/override-secret" // #nosec G101 -- Test fixture URL.
	val, src, err = hosted.ResolveRequiredString(context.Background(), spec)
	if err != nil || val != "from-key-vault" || src != SourceKeyVault {
		t.Fatalf("explicit Key Vault URL resolution = %q, %v, %v", val, src, err)
	}
}

func TestResolvePostgresAndRedisDSNs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced identically on Windows")
	}

	vaultDir := filepath.Join(t.TempDir(), "vault")
	if err := os.Mkdir(vaultDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "PGPASSWORD"), []byte("vault-db-pass\n"), 0o440); err != nil { // #nosec G306 -- Simulates Kubernetes Secret defaultMode 0440.
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "REDIS_PASSWORD"), []byte("vault-redis-pass\n"), 0o440); err != nil { // #nosec G306 -- Simulates Kubernetes Secret defaultMode 0440.
		t.Fatal(err)
	}

	// Inline password in hosted mode must fail closed for URI, query, keyword/value, and PGPASSWORD.
	for _, tc := range []map[string]string{
		{"CAO_POSTGRES_URL": "postgresql://cao:inline-pass@db.example.internal:5432/cao?sslmode=verify-full"}, // #nosec G101 -- Synthetic negative fixture, not a credential.
		{"CAO_POSTGRES_URL": "postgresql://cao@db.example.internal:5432/cao?password=inline-pass&sslmode=verify-full"},
		{"CAO_POSTGRES_URL": "host=db.example.internal user=cao password='inline-pass' dbname=cao sslmode=verify-full"},
		{"CAO_POSTGRES_URL": "postgresql://cao@db.example.internal:5432/cao?sslmode=verify-full", "PGPASSWORD": "inline-pass"},
		{"CAO_POSTGRES_URL": "postgresql://cao@db.example.internal:5432/cao?sslmode=verify-full", "PGPASSFILE": "/tmp/.pgpass"}, // #nosec G101 -- Synthetic negative fixture, not a credential.
	} {
		envCopy := tc
		r := &Resolver{
			Mode: ModeHosted,
			LookupEnv: func(k string) (string, bool) {
				v, ok := envCopy[k]
				return v, ok
			},
		}
		if _, _, err := r.ResolvePostgresDSN(context.Background(), "", "CAO_POSTGRES_URL"); err == nil {
			t.Fatalf("hosted ResolvePostgresDSN accepted unvaulted credentials: %v", envCopy)
		}
	}

	// Credential-free CAO_POSTGRES_URL + vault-mounted PGPASSWORD succeeds in hosted mode.
	env := map[string]string{ // #nosec G101 -- Synthetic fixture, not a credential.
		VaultDirEnv:        vaultDir,
		"CAO_POSTGRES_URL": "postgresql://",
		"PGHOST":           "cao-postgres.cao-local-system.svc.cluster.local",
		"PGDATABASE":       "cao",
		"PGUSER":           "cao_runtime_login",
		"PGPASSWORD":       "stale-or-envfrom-pass",
		"REDIS_HOST":       "redis.example.internal",
		"REDIS_PORT":       "6380",
	}
	hosted := &Resolver{
		Mode: ModeHosted,
		LookupEnv: func(k string) (string, bool) {
			v, ok := env[k]
			return v, ok
		},
	}
	dsn, src, err := hosted.ResolvePostgresDSN(context.Background(), "", "CAO_POSTGRES_URL")
	if err != nil || src != SourceDirectory {
		t.Fatalf("ResolvePostgresDSN failed: src=%v err=%v", src, err)
	}
	if dsn != "postgresql://cao_runtime_login:vault-db-pass@cao-postgres.cao-local-system.svc.cluster.local/cao" { // #nosec G101 -- Synthetic fixture, not a credential.
		t.Fatalf("unexpected injected DSN: %q", dsn)
	}

	// Hosted Redis rejects inline password in REDIS_URL, accepts vault-backed REDIS_PASSWORD.
	env["REDIS_URL"] = "rediss://:inline-secret@redis.example.internal:6380"
	delete(env, VaultDirEnv)
	if _, err := hosted.ResolveRedisURL(context.Background(), "REDIS_URL", "REDIS_HOST", "REDIS_PORT", "REDIS_USERNAME", "REDIS_PASSWORD", true); err == nil {
		t.Fatal("accepted inline password in hosted REDIS_URL")
	}
	env[VaultDirEnv] = vaultDir
	delete(env, "REDIS_URL")
	redisURL, err := hosted.ResolveRedisURL(context.Background(), "REDIS_URL", "REDIS_HOST", "REDIS_PORT", "REDIS_USERNAME", "REDIS_PASSWORD", true)
	if err != nil || redisURL != "rediss://:vault-redis-pass@redis.example.internal:6380" {
		t.Fatalf("ResolveRedisURL = %q, %v", redisURL, err)
	}

	// Loopback target classification.
	if !IsLoopbackPostgresTarget("postgresql://postgres:pw@127.0.0.1:5432/cao", nil) {
		t.Fatal("127.0.0.1 must be classified as loopback")
	}
	if !IsLoopbackPostgresTarget("postgresql:///cao?host=/var/run/postgresql", nil) {
		t.Fatal("unix socket must be classified as loopback")
	}
	if IsLoopbackPostgresTarget("postgresql://cao@cao-postgres.cao-local-system.svc.cluster.local/cao", nil) {
		t.Fatal("cluster DNS host must not be classified as loopback")
	}
	if IsLoopbackPostgresTarget("postgresql://", func(k string) (string, bool) {
		if k == "PGHOST" {
			return "db.postgres.database.azure.com", true
		}
		return "", false
	}) {
		t.Fatal("remote PGHOST must not be classified as loopback")
	}
}

func TestLoadTLSKeyPairRequiresConfinedKeyWhenHosted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced identically on Windows")
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	dir := filepath.Join(t.TempDir(), "tls")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(dir, "tls.crt")
	keyPath := filepath.Join(dir, "tls.key")
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(keyPath, 0o644); err != nil { // #nosec G302 -- Negative test verifying world-readable TLS private key rejection.
		t.Fatal(err)
	}

	hosted := &Resolver{Mode: ModeHosted, LookupEnv: func(string) (string, bool) { return "", false }}
	if _, err := hosted.LoadTLSKeyPair(context.Background(), certPath, keyPath, Spec{Name: "CAO_TLS_PRIVATE_KEY"}); err == nil {
		t.Fatal("world-readable TLS private key was accepted in hosted mode")
	}
	if err := os.Chmod(keyPath, 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := hosted.LoadTLSKeyPair(context.Background(), certPath, keyPath, Spec{Name: "CAO_TLS_PRIVATE_KEY"}); err != nil {
		t.Fatalf("confined TLS private key was rejected: %v", err)
	}
}
