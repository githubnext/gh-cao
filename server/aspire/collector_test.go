package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestResolveCollectorMode(t *testing.T) {
	cases := []struct {
		name    string
		values  map[string]string
		want    collectorMode
		wantErr string
	}{
		{name: "defaults to simulator", values: nil, want: collectorSimulator},
		{name: "app id selects github", values: map[string]string{"CAO_COLLECT_APP_ID": "7"}, want: collectorGitHub},
		{name: "source disables collection", values: map[string]string{"CAO_ASPIRE_SOURCE": "snap", "CAO_COLLECT_APP_ID": "7"}, want: collectorOff},
		{name: "explicit off", values: map[string]string{"CAO_ASPIRE_COLLECTOR": "off"}, want: collectorOff},
		{name: "explicit simulator wins over app id", values: map[string]string{"CAO_ASPIRE_COLLECTOR": "simulator", "CAO_COLLECT_APP_ID": "7"}, want: collectorSimulator},
		{name: "source conflicts with explicit collector", values: map[string]string{"CAO_ASPIRE_SOURCE": "snap", "CAO_ASPIRE_COLLECTOR": "github"}, wantErr: "alternatives"},
		{name: "unknown mode", values: map[string]string{"CAO_ASPIRE_COLLECTOR": "collect"}, wantErr: "must be simulator"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveCollectorMode(env(tc.values))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("mode = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestGitHubCollectorFailsClosedOnPartialConfiguration(t *testing.T) {
	root := t.TempDir()
	layout := newRepositoryLayout(filepath.Join(root, "server", "aspire"))
	_, err := githubCollector(env(map[string]string{"CAO_COLLECT_APP_ID": "7"}), layout)
	if err == nil || !strings.Contains(err.Error(), "CAO_COLLECT_NATIVE_INVENTORY_DIGEST") {
		t.Fatalf("partial configuration error = %v", err)
	}

	for _, name := range []string{"key.pem", "inventory.json"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	values := map[string]string{
		"CAO_COLLECT_APP_ID":                  "7",
		"CAO_COLLECT_PRIVATE_KEY_FILE":        "key.pem",
		"CAO_COLLECT_CONTROL_REPOSITORY":      "octo/ops",
		"CAO_COLLECT_NATIVE_INVENTORY_DIGEST": strings.Repeat("a", 64),
		"CAO_ASPIRE_NATIVE_INVENTORY":         "inventory.json",
		"CAO_COLLECT_INVENTORY_LIMIT":         "10",
	}
	collector, err := githubCollector(env(values), layout)
	if err != nil {
		t.Fatal(err)
	}
	if collector.privateKeyFile != filepath.Join(root, "key.pem") || collector.scenarioFile != "" ||
		collector.optional["CAO_COLLECT_INVENTORY_LIMIT"] != "10" {
		t.Fatalf("collector = %+v", collector)
	}

	values["CAO_COLLECT_APP_ID"] = "0"
	if _, err := githubCollector(env(values), layout); err == nil {
		t.Fatal("non-positive App ID was accepted")
	}
}

func TestSimulatorCollectorWritesPrivateInputs(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "collector")
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	collector, err := simulatorCollector(env(map[string]string{"CAO_ASPIRE_SIMULATOR_REPOSITORIES": "2"}), directory, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{collector.privateKeyFile, collector.inventoryFile, collector.scenarioFile} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, want 0600", path, info.Mode().Perm())
		}
	}

	key, _ := os.ReadFile(collector.privateKeyFile)
	block, _ := pem.Decode(key)
	if block == nil {
		t.Fatal("private key is not PEM")
	}
	if _, err := x509.ParsePKCS1PrivateKey(block.Bytes); err != nil {
		t.Fatal(err)
	}

	inventory, _ := os.ReadFile(collector.inventoryFile)
	sum := sha256.Sum256(inventory)
	if collector.inventoryDigest != hex.EncodeToString(sum[:]) {
		t.Fatal("inventory digest does not match the written bytes")
	}

	var scenario struct {
		Repositories int `json:"repositories"`
		History      struct {
			Days  int    `json:"days"`
			AsOf  string `json:"as_of"`
			Daily int    `json:"runs_per_day"`
		} `json:"history"`
	}
	content, _ := os.ReadFile(collector.scenarioFile)
	if err := json.Unmarshal(content, &scenario); err != nil {
		t.Fatal(err)
	}
	if scenario.Repositories != 2 || scenario.History.Days != simulatorHistoryDays ||
		scenario.History.Daily != defaultSimulatorRunsPerDay || scenario.History.AsOf != "2026-09-18T11:59:00Z" {
		t.Fatalf("scenario = %+v", scenario)
	}

	if _, err := simulatorCollector(env(map[string]string{"CAO_ASPIRE_SIMULATOR_RUNS_PER_DAY": "0"}), directory, now); err == nil {
		t.Fatal("zero runs per day was accepted")
	}
}

// The bare-monitoring contract itself is asserted against the production
// validator by TestAspireSimulatorInventoryPassesProductionValidation in
// server/internal/collectnative, which reads the same checked-in file. This
// test covers only the AppHost coupling: the inventory must name the control
// repository the simulator collector is configured with.
func TestSimulatorInventoryMatchesCollectorControlRepository(t *testing.T) {
	var document struct {
		ControlRepository string `json:"controlRepository"`
		SourceRepository  string `json:"sourceRepository"`
	}
	if err := json.Unmarshal(simulatorInventory(), &document); err != nil {
		t.Fatal(err)
	}
	if document.ControlRepository != simulatorControlRepository || document.SourceRepository != simulatorControlRepository {
		t.Fatalf("inventory repositories = %+v, want %s", document, simulatorControlRepository)
	}
}

func TestResolveNamespace(t *testing.T) {
	cases := []struct {
		name    string
		mode    collectorMode
		values  map[string]string
		want    string
		wantErr string
	}{
		{name: "simulator default", mode: collectorSimulator, want: simulatorNamespace},
		{name: "github default", mode: collectorGitHub, want: defaultNamespace},
		{name: "off default", mode: collectorOff, want: defaultNamespace},
		{name: "simulator variant", mode: collectorSimulator, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulator-large"}, want: "aspire-simulator-large"},
		{name: "simulator rejects real namespace", mode: collectorSimulator, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire"}, wantErr: "synthetic evidence only"},
		{name: "simulator rejects lookalike", mode: collectorSimulator, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulatorx"}, wantErr: "synthetic evidence only"},
		{name: "github custom", mode: collectorGitHub, values: map[string]string{"CAO_DATABASE_NAMESPACE": "octo-ops"}, want: "octo-ops"},
		{name: "github rejects simulator", mode: collectorGitHub, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulator"}, wantErr: "reserved simulator namespace"},
		{name: "github rejects simulator variant", mode: collectorGitHub, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulator-2"}, wantErr: "reserved simulator namespace"},
		{name: "snapshot rejects simulator", mode: collectorOff, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulator", "CAO_ASPIRE_SOURCE": "snap"}, wantErr: "snapshot ingestion"},
		{name: "off without source may view simulator", mode: collectorOff, values: map[string]string{"CAO_DATABASE_NAMESPACE": "aspire-simulator"}, want: "aspire-simulator"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveNamespace(env(tc.values), tc.mode)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("namespace = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
