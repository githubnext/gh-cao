package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	operationalpostgres "github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/testutil"
)

func TestNativeHostedBuildsCampaignInventoryUsingSharedCache(t *testing.T) {
	data, pgconfig := testutil.PostgresWithConfig(t, t.Context(), "CAO_TEST_POSTGRES_URL", "POSTGRES_URL")
	endpoint, err := url.Parse(pgconfig.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	parameters := endpoint.Query()
	parameters.Set("search_path", pgconfig.RuntimeParams["search_path"])
	endpoint.RawQuery = parameters.Encode()
	store, err := operationalpostgres.New(t.Context(), endpoint.String(), "hosted-inventory-build", operationalpostgres.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	files := hostedInventoryFiles(t)
	revision, tree := strings.Repeat("a", 40), strings.Repeat("c", 40)
	var builds, reads, visibilityChecks atomic.Int64
	var denyVisibility atomic.Bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "5000")
		w.Header().Set("X-RateLimit-Remaining", "4900")
		w.Header().Set("X-RateLimit-Reset", fmt.Sprint(time.Now().Add(time.Hour).Unix()))
		switch path := strings.TrimPrefix(r.URL.Path, "/api/v3"); {
		case path == "/app/installations":
			_, _ = w.Write([]byte(`[{"id":7,"account":{"login":"octo"}}]`))
		case path == "/app/installations/7/access_tokens":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "synthetic-installation-token", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
		case path == "/installation/repositories":
			visibilityChecks.Add(1)
			if denyVisibility.Load() {
				_, _ = w.Write([]byte(`{"total_count":0,"repositories":[]}`))
			} else {
				_, _ = w.Write([]byte(`{"total_count":1,"repositories":[{"id":11,"full_name":"octo/api","private":true,"visibility":"private"}]}`))
			}
		case path == "/repos/octo/api/installation":
			_, _ = w.Write([]byte(`{"id":7}`))
		case path == "/rate_limit":
			_ = json.NewEncoder(w).Encode(map[string]any{"resources": map[string]any{"core": map[string]any{
				"limit": 5000, "remaining": 4900, "reset": time.Now().Add(time.Hour).Unix(),
			}}})
		case strings.HasPrefix(path, "/repos/octo/api/git/commits/"):
			builds.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"sha": strings.TrimPrefix(path, "/repos/octo/api/git/commits/"), "tree": map[string]string{"sha": tree}})
		case path == "/repos/octo/api/git/trees/"+tree:
			entries := make([]map[string]string, 0, len(files))
			for name := range files {
				entries = append(entries, map[string]string{"path": name, "type": "blob", "mode": "100644"})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"sha": tree, "truncated": false, "tree": entries})
		case strings.HasPrefix(path, "/repos/octo/api/contents/"):
			reads.Add(1)
			if len(r.URL.Query().Get("ref")) != 40 {
				t.Error("hosted inventory read an unpinned file")
			}
			content, ok := files[strings.TrimPrefix(path, "/repos/octo/api/contents/")]
			if !ok {
				t.Errorf("unexpected inventory file %s", path)
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"type": "file", "encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(content))})
		default:
			t.Errorf("unexpected hosted inventory endpoint %s", path)
			http.NotFound(w, r)
		}
	}))
	defer api.Close()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	config := CollectorConfig{NativeAcquisition: true, NativeInventoryRevision: revision, AppID: 42, Workers: 1,
		PrivateKeyPEM: pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		BaseURL:       api.URL + "/api/v3/", ControlRepository: "octo/api"}
	t.Setenv("PATH", "/nonexistent")
	first, err := NewCollector(t.Context(), store, data, config, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot := first.config.NativeInventory
	if snapshot == nil || !strings.Contains(string(snapshot.Bytes()), `"campaign-name":"Demo Campaign"`) {
		t.Fatal("hosted collector did not resolve declared campaigns through the Go builder")
	}
	local, err := BuildInventory(t.Context(), fixtureInventorySource(files), config.ControlRepository, revision)
	if err != nil || local.Digest != snapshot.Digest {
		t.Fatalf("hosted and in-process builders differ: %v", err)
	}
	sourceReads := reads.Load()
	replica, err := NewCollector(t.Context(), store, data, config, "")
	if err != nil || replica.config.NativeInventory.Digest != snapshot.Digest || builds.Load() != 1 || reads.Load() != sourceReads {
		t.Fatalf("replica repeated acquisition: %v, builds=%d, reads=%d", err, builds.Load(), reads.Load())
	}
	if visibilityChecks.Load() != 2 {
		t.Fatal("cache hit bypassed App repository visibility validation")
	}
	denyVisibility.Store(true)
	if _, err := NewCollector(t.Context(), store, data, config, ""); err == nil {
		t.Fatal("cache hit bypassed revoked repository visibility")
	}
	denyVisibility.Store(false)
	config.NativeInventoryRevision = strings.Repeat("b", 40)
	if _, err := NewCollector(t.Context(), store, data, config, ""); err == nil {
		t.Fatal("different source silently replaced immutable inventory pin")
	}
	config.NativeInventoryRevision = revision
	config.NativeInventoryDigest = strings.Repeat("0", 64)
	if _, err := NewCollector(t.Context(), store, data, config, ""); err == nil {
		t.Fatal("cache hit bypassed explicitly reviewed expected digest")
	}
}

func hostedInventoryFiles(t *testing.T) map[string]string {
	t.Helper()
	workflow := "---\nname: Demo Orchestrator\n---\n"
	record, err := json.Marshal(map[string]any{
		"schemaVersion": 1, "package": "githubnext/gh-cao/demo", "source": "githubnext/gh-cao/demo@v1.0.0",
		"resolvedCommit": strings.Repeat("a", 40), "installer": "gh-aw v1.4.8",
		"files": []map[string]string{{"source": "demo.md", "destination": ".github/workflows/demo.md",
			"sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(workflow)))}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		".github/workflows/cao.json":         `{"version":1,"control-plane":{"campaigns":{"demo":{"mode":"review"}}}}`,
		".github/aw/packages/opaque-id.json": string(record),
		"demo/aw.yml":                        "name: Demo Campaign\nmin-version: v1.4.8\n",
		".github/workflows/demo.md":          workflow,
		".github/workflows/demo.lock.yml":    "compiled workflow",
	}
}

type fixtureInventorySource map[string]string

func (fixtureInventorySource) ValidateCommit(context.Context, string) error { return nil }
func (s fixtureInventorySource) ReadFile(_ context.Context, _, name string) ([]byte, error) {
	content, ok := s[name]
	if !ok {
		return nil, fmt.Errorf("missing fixture file %s", name)
	}
	return []byte(content), nil
}
func (s fixtureInventorySource) ListFiles(_ context.Context, _, prefix string) ([]string, error) {
	var paths []string
	for name := range s {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			paths = append(paths, name)
		}
	}
	return paths, nil
}
