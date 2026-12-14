package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/query"
	"github.com/githubnext/gh-cao/server/internal/simulator"
	"github.com/githubnext/gh-cao/server/internal/testutil"
)

// TestVMCoResidentCollectionIngestsSyntheticGitHub is a functional (not load)
// check of the VM topology: serve-hosted with the documented CAO_COLLECT_*
// environment and a provisioned inventory digest cold-starts the co-resident
// native collector, which ingests synthetic GitHub runs into canonical $runs.
func TestVMCoResidentCollectionIngestsSyntheticGitHub(t *testing.T) {
	database, connection := testutil.PostgresWithConfig(t, t.Context(), "CAO_TEST_POSTGRES_URL", "POSTGRES_URL")
	endpoint, err := url.Parse(connection.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	parameters := endpoint.Query()
	parameters.Set("search_path", connection.RuntimeParams["search_path"])
	endpoint.RawQuery = parameters.Encode()
	dsn := endpoint.String()
	operationalStore, err := postgres.New(t.Context(), dsn, "vm-collection-operational", postgres.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := operationalStore.Close(); err != nil {
		t.Fatal(err)
	}

	const runsPerDay = 2
	api, err := simulator.NewAPIHandler(simulator.Scenario{
		Name: "vm-collection", Repositories: 1,
		History: &simulator.History{Days: 1, RunsPerDay: runsPerDay, AsOf: time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	github := httptest.NewServer(api)
	t.Cleanup(github.Close)

	// Equivalent of `cao-dashboard provision-inventory` on the VM.
	inventory := nativeInventoryFor(t, "simulator", "repo-00001")
	if err := database.Acquisition().PinInventoryConfiguration(t.Context(), inventory); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	directory := t.TempDir()
	policy := filepath.Join(directory, "cao.json")
	if err := os.WriteFile(policy, []byte(`{"control-plane":{"web":{"host":{
		"target":{"module":"container","replicas":1},
		"operational-store":{"backend":"postgres"}
	}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	queries := filepath.Join(directory, "queries.json")
	if err := os.WriteFile(queries, []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}
	vaultDir := filepath.Join(directory, "vault")
	if err := os.Mkdir(vaultDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for secretName, secretValue := range map[string][]byte{
		"CAO_COLLECT_PRIVATE_KEY":   privateKey,
		"CAO_GITHUB_CLIENT_SECRET":  []byte("fixture"),
		"CAO_SESSION_SECRET":        []byte(strings.Repeat("s", 32)),
		"CAO_GITHUB_WEBHOOK_SECRET": []byte(strings.Repeat("w", 32)),
	} {
		if err := os.WriteFile(filepath.Join(vaultDir, secretName), secretValue, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range map[string]string{
		"CAO_POLICY_PATH":                     policy,
		"CAO_POSTGRES_URL":                    dsn,
		"CAO_DATABASE_NAMESPACE":              "default",
		"CAO_OPERATIONAL_NAMESPACE":           "vm-collection-operational",
		"CAO_SOURCE_DIRECTORY":                "",
		"CAO_EXTERNAL_INGESTION":              "",
		"CAO_COLLECT_APP_ID":                  "42",
		"CAO_COLLECT_NATIVE":                  "true",
		"CAO_COLLECT_PRIVATE_KEY":             "",
		"CAO_COLLECT_CONTROL_REPOSITORY":      inventory.ControlRepository(),
		"CAO_COLLECT_NATIVE_INVENTORY_DIGEST": inventory.Digest,
		"CAO_COLLECT_WINDOW_DAYS":             "7",
		"CAO_COLLECT_WORKERS":                 "1",
		"CAO_COLLECT_GITHUB_API_URL":          github.URL + "/api/v3/",
		"CAO_ALLOWED_HOSTS":                   "dashboard.example",
		"CAO_TRUSTED_PROXY_CIDRS":             "10.45.0.0/23",
		"CAO_GITHUB_CLIENT_ID":                "fixture",
		"CAO_GITHUB_CLIENT_SECRET":            "",
		"CAO_GITHUB_REDIRECT_URL":             "https://dashboard.example/auth/callback",
		"CAO_GITHUB_ALLOWED_ORGS":             "simulator",
		"CAO_GITHUB_ADMIN_USERS":              "fixture-admin",
		"CAO_SESSION_SECRET":                  "",
		"CAO_GITHUB_WEBHOOK_SECRET":           "",
		"CAO_SECRET_VAULT_DIR":                vaultDir,
	} {
		t.Setenv(name, value)
	}
	app, err := NewHostedAppFromEnv(t.Context(), "0.0.0.0:8080", "", "", hostedTestSite(t), queries, queries,
		false, "", "", log.New(io.Discard, "", 0), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if app.config.Collector == nil || app.config.Collector.Workers != 1 {
		t.Fatal("VM environment did not assemble the co-resident collector")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 10*time.Second)
		defer cancel()
		if err := app.Stop(ctx); err != nil {
			t.Error(err)
		}
	})
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		result, _, err := database.ExecuteSQLPlan(ctx, []query.Definition{{
			Name: "vm-runs", From: "$runs", Select: []query.SelectedField{{Field: "id"}},
		}}, []string{"vm-runs"})
		if err != nil {
			t.Fatal(err)
		}
		if rows := result["vm-runs"].Rows; len(rows) == runsPerDay {
			for _, row := range rows {
				if !strings.HasPrefix(fmt.Sprint(row["id"]), "github:run:simulator/repo-00001:") {
					t.Fatalf("ingested run has unexpected repository: %+v", row)
				}
			}
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("co-resident collector did not ingest %d synthetic runs; simulator requests=%d", runsPerDay, api.Stats().Requests)
		case <-ticker.C:
		}
	}
}
