package server

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	operationalpostgres "github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/query"
	"github.com/githubnext/gh-cao/server/internal/testutil"
)

func hostedNativeInventory(t *testing.T) collectnative.InventorySnapshot {
	t.Helper()
	return nativeInventoryFor(t, "octo", "api")
}

func nativeInventoryFor(t *testing.T, owner, repository string) collectnative.InventorySnapshot {
	t.Helper()
	control := owner + "/" + repository
	provenance := collectnative.InventoryProvenance{
		SourceRepository: control, SourceSHA: strings.Repeat("a", 40), PolicySHA: strings.Repeat("b", 40),
	}
	content := []byte(fmt.Sprintf(`{
		"version":1,"controlRepository":%[1]q,"policyResolution":"available",
		"sourceRepository":%[1]q,"sourceSHA":%[4]q,"policySHA":%[5]q,
		"sources":{
			"campaigns":{"source":"campaigns","rows":[{"campaign":"security","campaign-name":"Security","campaign-mode":"review","campaign-enabled":false,"campaign-source":"octo/catalog/security","campaign-version":"aaaaaaaaaaaa","campaign-current-version":"unknown","campaign-update-state":"unknown"}]},
			"repositories":{"source":"repositories","rows":[{"organization":%[2]q,"repository":%[3]q,"visibility":"private"}]},
			"workflows":{"source":"workflows","rows":[{"organization":%[2]q,"repository":%[3]q,"workflow":".github/workflows/test.md","workflow-name":"Test","workflow-role":"worker","workflow-source-kind":"source-managed","campaign":"security","inventory-ready":false,"admission-status":"blocked","admission-reason":"worker-disabled","gh-aw-version":"unknown","rollout-mode":"review"}]},
			"configuration-policy":{"source":"configuration-policy","rows":[{"path":".github/workflows/cao.json","raw":"synthetic reviewed policy","document":{"control-plane":{"mode":"review"}},"diagnostics":[{"severity":"valid","title":"Policy is valid"}]}]}
		}}`, control, owner, repository, provenance.SourceSHA, provenance.PolicySHA))
	sum := sha256.Sum256(content)
	snapshot, err := collectnative.NewInventorySnapshot(content, hex.EncodeToString(sum[:]), provenance)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestNativeHostedAssemblyRunsWithoutLegacyFilesOrExecutables(t *testing.T) {
	data, pgconfig := testutil.PostgresWithConfig(t, t.Context(), "CAO_TEST_POSTGRES_URL", "POSTGRES_URL")
	endpoint, err := url.Parse(pgconfig.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	parameters := endpoint.Query()
	parameters.Set("search_path", pgconfig.RuntimeParams["search_path"])
	endpoint.RawQuery = parameters.Encode()
	operational, err := operationalpostgres.New(t.Context(), endpoint.String(), "native-hosted-assembly", operationalpostgres.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = operational.Close() }()
	session, err := os.ReadFile("../../../dashboard/site/test/fixtures/unified-telemetry-session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session = []byte(strings.ReplaceAll(string(session), "2026-10-15T10:00:", time.Now().UTC().Format("2006-01-02T15:04:")))
	var artifact bytes.Buffer
	writer := zip.NewWriter(&artifact)
	for _, file := range []struct {
		name    string
		content []byte
	}{
		{"aw_info.json", []byte(`{"repository":"octo/api","run_id":303,"run_attempt":"1","engine_id":"copilot"}`)},
		{"aw_session.jsonl", session},
	} {
		entry, err := writer.Create(file.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(file.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "5000")
		w.Header().Set("X-RateLimit-Remaining", "4900")
		w.Header().Set("X-RateLimit-Reset", fmt.Sprint(time.Now().Add(time.Hour).Unix()))
		path := strings.TrimPrefix(r.URL.Path, "/api/v3")
		switch path {
		case "/app/installations":
			_, _ = w.Write([]byte(`[{"id":7,"account":{"login":"octo"}}]`))
		case "/app/installations/7/access_tokens":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "synthetic-installation-token", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
		case "/installation/repositories":
			_, _ = w.Write([]byte(`{"total_count":1,"repositories":[{"id":11,"full_name":"octo/api","private":true,"visibility":"private"}]}`))
		case "/rate_limit":
			_ = json.NewEncoder(w).Encode(map[string]any{"resources": map[string]any{"core": map[string]any{
				"limit": 5000, "remaining": 4900, "reset": time.Now().Add(time.Hour).Unix(),
			}}})
		case "/repos/octo/api":
			_, _ = w.Write([]byte(`{"full_name":"octo/api","private":true,"visibility":"private"}`))
		case "/repos/octo/api/contents/work-queue.jsonl":
			// No work-queue branch: inventory records the queue as unavailable.
			http.NotFound(w, r)
		case "/repos/octo/api/actions/workflows":
			_, _ = w.Write([]byte(`{"total_count":1,"workflows":[{"id":1,"name":"Test","path":".github/workflows/test.lock.yml","state":"active"}]}`))
		case "/repos/octo/api/actions/workflows/1/runs":
			_, _ = w.Write([]byte(`{"total_count":0,"workflow_runs":[]}`))
		case "/repos/octo/api/actions/runs/303/attempts/1":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 303, "run_attempt": 1, "path": ".github/workflows/test.lock.yml",
				"repository": map[string]any{"full_name": "octo/api"}, "status": "completed", "conclusion": "success",
				"created_at": time.Now().UTC().Format(time.RFC3339)})
		case "/repos/octo/api/actions/runs/303/artifacts":
			_, _ = w.Write([]byte(`{"total_count":1,"artifacts":[{"id":100,"name":"usage","expired":false,"workflow_run":{"id":303}}]}`))
		case "/repos/octo/api/actions/artifacts/100/zip":
			_, _ = w.Write(artifact.Bytes())
		case "/repos/octo/api/actions/runs/303/attempts/1/jobs":
			_, _ = w.Write([]byte(`{"total_count":0,"jobs":[]}`))
		case "/repos/github/gh-aw/releases/latest":
			http.NotFound(w, r)
		case "/repos/github/gh-aw/releases":
			_, _ = w.Write([]byte(`[]`))
		default:
			t.Errorf("unexpected native hosted endpoint: %s", path)
			http.NotFound(w, r)
		}
	}))
	defer api.Close()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := hostedNativeInventory(t)
	config := CollectorConfig{NativeAcquisition: true, NativeInventory: &snapshot, AppID: 42, Workers: 1, WindowDays: 7,
		PrivateKeyPEM: pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		BaseURL:       api.URL + "/api/v3/", ControlRepository: "octo/api",
		CatalogRoot: "/must-not-read", PolicyPath: "/must-not-read"}
	t.Setenv("PATH", "/nonexistent")
	collector, err := NewCollector(t.Context(), operational, data, config, "")
	if err != nil {
		t.Fatal(err)
	}
	if collector.native == nil || collector.native.inventory == nil || collector.native.worker.Runs.Collector == nil {
		t.Fatal("native hosted assembly omitted the acquisition worker")
	}
	replicaConfig := config
	replicaConfig.NativeInventory = nil
	replicaConfig.NativeInventoryDigest = snapshot.Digest
	replica, err := NewCollector(t.Context(), operational, data, replicaConfig, "")
	if err != nil || replica == nil || replica.config.NativeInventory == nil ||
		replica.config.NativeInventory.Digest != snapshot.Digest {
		t.Fatalf("replica could not restore reviewed configuration without local files: %v", err)
	}
	valueConfig := replicaConfig
	valueConfig.NativeValues = true
	valueConfig.CatalogRoot, err = filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	valueConfig.PolicyPath = filepath.Join(valueConfig.CatalogRoot, ".github", "workflows", "cao.json")
	valueCollector, err := NewCollector(t.Context(), operational, data, valueConfig, "")
	if err != nil || valueCollector.native.values == nil {
		t.Fatalf("selected Go Value execution required Node or omitted the worker: %v", err)
	}
	if _, err := collector.Rebuild(t.Context()); err != nil {
		t.Fatal("native cold-start assembly:", err)
	}
	payload := []byte(`{"action":"completed","installation":{"id":7},"repository":{"full_name":"octo/api"},
		"workflow_run":{"id":303,"run_attempt":1,"path":".github/workflows/test.lock.yml","status":"completed"}}`)
	if result, err := collector.Admit(t.Context(), GitHubWebhook{Provider: "github", Event: "workflow_run", Delivery: "native-hosted-completion", Payload: payload}); err != nil || result["queued"] != true {
		t.Fatalf("native webhook assembly: %+v %v", result, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- collector.Worker("native-hosted-runtime").Run(ctx) }()
	defer func() {
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("native runtime did not join: %v", err)
		}
	}()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		rows, _, err := data.ExecuteSQLPlan(ctx, []query.Definition{{
			Name: "native-runs", From: "$runs", Select: []query.SelectedField{
				{Field: "id"}, {Field: "inputTokens"}, {Field: "outputTokens"},
			},
		}}, []string{"native-runs"})
		if err != nil {
			t.Fatal(err)
		}
		if len(rows["native-runs"].Rows) == 1 {
			if row := rows["native-runs"].Rows[0]; fmt.Sprint(row["inputTokens"]) != "12" || fmt.Sprint(row["outputTokens"]) != "3" {
				t.Fatalf("public native N01/N02/N03 did not preserve canonical session usage: %+v", row)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("native hosted worker did not activate an admitted exact attempt")
		case <-ticker.C:
		}
	}
	admission, err := NewCollector(t.Context(), operational, data,
		CollectorConfig{NativeAcquisition: true, AppID: 42, AdmitOnly: true}, "")
	if err != nil || admission.native == nil || admission.client != nil ||
		admission.native.inventory != nil || admission.native.worker.Client != nil {
		t.Fatalf("native admission acquired worker credentials or inventory: %v", err)
	}
	unsupported := config
	unsupported.MaxStorageMB = 1
	if _, err := NewCollector(t.Context(), operational, data, unsupported, ""); !errors.Is(err, collectnative.ErrUnsupported) {
		t.Fatalf("public native profile silently ignored a legacy-only option: %v", err)
	}
}
