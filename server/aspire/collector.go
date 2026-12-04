package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// collectorMode selects how the AppHost feeds the dashboard database. The
// native collector always runs inside `cao-dashboard serve`; only its GitHub
// API endpoint and credentials differ between modes.
type collectorMode string

const (
	// collectorSimulator collects from the local `cao-dashboard simulate-api`
	// GitHub REST simulator with a generated App key and synthetic inventory.
	collectorSimulator collectorMode = "simulator"
	// collectorGitHub collects from GitHub with an operator-supplied App.
	collectorGitHub collectorMode = "github"
	// collectorOff serves without collection, for example with CAO_ASPIRE_SOURCE.
	collectorOff collectorMode = "off"
)

const (
	simulatorAppID             = "1"
	simulatorControlRepository = "simulator/repo-00001"
	simulatorNamespace         = "aspire-simulator"
	defaultSimulatorRepos      = 3
	defaultSimulatorRunsPerDay = 4
	simulatorHistoryDays       = 7
)

// resolveCollectorMode chooses the collection mode from the environment.
// Collection and snapshot ingestion are alternatives, so an explicit source
// disables collection by default and conflicts with an explicit mode.
func resolveCollectorMode(getenv func(string) string) (collectorMode, error) {
	source := strings.TrimSpace(getenv("CAO_ASPIRE_SOURCE")) != ""
	switch raw := strings.TrimSpace(getenv("CAO_ASPIRE_COLLECTOR")); raw {
	case "":
		switch {
		case source:
			return collectorOff, nil
		case strings.TrimSpace(getenv("CAO_COLLECT_APP_ID")) != "":
			return collectorGitHub, nil
		default:
			return collectorSimulator, nil
		}
	case string(collectorOff):
		return collectorOff, nil
	case string(collectorSimulator), string(collectorGitHub):
		if source {
			return "", errors.New("CAO_ASPIRE_SOURCE and native collection are alternatives; set CAO_ASPIRE_COLLECTOR=off to ingest a snapshot")
		}
		return collectorMode(raw), nil
	default:
		return "", fmt.Errorf("CAO_ASPIRE_COLLECTOR must be simulator, github or off, not %q", raw)
	}
}

// defaultNamespaceFor keeps synthetic simulator data out of the namespace
// that holds real evidence, because a pinned inventory cannot be swapped.
func defaultNamespaceFor(mode collectorMode) string {
	if mode == collectorSimulator {
		return simulatorNamespace
	}
	return defaultNamespace
}

// nativeCollector is the resolved configuration shared by the inventory pin
// and the co-resident collector in `serve`.
type nativeCollector struct {
	appID             string
	privateKeyFile    string
	controlRepository string
	inventoryFile     string
	inventoryDigest   string
	// optional passes reviewed operator settings through unchanged.
	optional map[string]string
	// simulator files, set only in simulator mode.
	scenarioFile string
}

var optionalCollectorSettings = []string{
	"CAO_COLLECT_GITHUB_API_URL",
	"CAO_COLLECT_GITHUB_UPLOAD_URL",
	"CAO_COLLECT_INVENTORY_LIMIT",
	"CAO_COLLECT_WINDOW_DAYS",
	"CAO_COLLECT_WORKERS",
	"CAO_COLLECT_REPOSITORY_REFRESH_INTERVAL",
	"CAO_COLLECT_TIMEOUT",
}

// githubCollector reads an operator-supplied GitHub App configuration. The
// inventory digest is the independently reviewed value; `provision-inventory`
// rejects bytes that do not match it, so the AppHost never derives it.
func githubCollector(getenv func(string) string, layout repositoryLayout) (nativeCollector, error) {
	required := map[string]string{}
	var missing []string
	for _, name := range []string{
		"CAO_COLLECT_APP_ID",
		"CAO_COLLECT_PRIVATE_KEY_FILE",
		"CAO_COLLECT_CONTROL_REPOSITORY",
		"CAO_COLLECT_NATIVE_INVENTORY_DIGEST",
		"CAO_ASPIRE_NATIVE_INVENTORY",
	} {
		value := strings.TrimSpace(getenv(name))
		if value == "" {
			missing = append(missing, name)
		}
		required[name] = value
	}
	if len(missing) > 0 {
		return nativeCollector{}, fmt.Errorf("GitHub native collection requires %s", strings.Join(missing, ", "))
	}
	if id, err := strconv.ParseInt(required["CAO_COLLECT_APP_ID"], 10, 64); err != nil || id <= 0 {
		return nativeCollector{}, errors.New("CAO_COLLECT_APP_ID must be a positive GitHub App identifier")
	}
	collector := nativeCollector{
		appID:             required["CAO_COLLECT_APP_ID"],
		privateKeyFile:    layout.resolve(required["CAO_COLLECT_PRIVATE_KEY_FILE"]),
		controlRepository: required["CAO_COLLECT_CONTROL_REPOSITORY"],
		inventoryFile:     layout.resolve(required["CAO_ASPIRE_NATIVE_INVENTORY"]),
		inventoryDigest:   required["CAO_COLLECT_NATIVE_INVENTORY_DIGEST"],
		optional:          map[string]string{},
	}
	for _, path := range []string{collector.privateKeyFile, collector.inventoryFile} {
		if _, err := os.Stat(path); err != nil {
			return nativeCollector{}, fmt.Errorf("native collection input: %w", err)
		}
	}
	for _, name := range optionalCollectorSettings {
		if value := strings.TrimSpace(getenv(name)); value != "" {
			collector.optional[name] = value
		}
	}
	return collector, nil
}

// simulatorCollector writes the synthetic inputs for the local GitHub API
// simulator under the ignored .tmp directory. The scenario is regenerated on
// every run so its history ends now and stays inside the retention window;
// the inventory bytes are fixed so re-pinning the same namespace is a no-op.
func simulatorCollector(getenv func(string) string, directory string, now time.Time) (nativeCollector, error) {
	repositories, err := positiveSetting(getenv, "CAO_ASPIRE_SIMULATOR_REPOSITORIES", defaultSimulatorRepos)
	if err != nil {
		return nativeCollector{}, err
	}
	runsPerDay, err := positiveSetting(getenv, "CAO_ASPIRE_SIMULATOR_RUNS_PER_DAY", defaultSimulatorRunsPerDay)
	if err != nil {
		return nativeCollector{}, err
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nativeCollector{}, fmt.Errorf("create %s: %w", directory, err)
	}
	scenario, err := json.Marshal(map[string]any{
		"name":         "aspire-local",
		"repositories": repositories,
		"seed":         1,
		"history": map[string]any{
			"days":         simulatorHistoryDays,
			"runs_per_day": runsPerDay,
			"as_of":        now.UTC().Add(-time.Minute).Format(time.RFC3339),
		},
	})
	if err != nil {
		return nativeCollector{}, err
	}
	collector := nativeCollector{
		appID:             simulatorAppID,
		privateKeyFile:    filepath.Join(directory, "app-key.pem"),
		controlRepository: simulatorControlRepository,
		inventoryFile:     filepath.Join(directory, "inventory.json"),
		scenarioFile:      filepath.Join(directory, "scenario.json"),
		optional: map[string]string{
			"CAO_COLLECT_WINDOW_DAYS": strconv.Itoa(simulatorHistoryDays),
		},
	}
	// The simulator does not verify App JWT signatures; a throwaway key only
	// satisfies the production client's key parsing.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nativeCollector{}, errors.New("generate simulator App key")
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	inventory := simulatorInventory()
	sum := sha256.Sum256(inventory)
	collector.inventoryDigest = hex.EncodeToString(sum[:])
	for path, content := range map[string][]byte{
		collector.privateKeyFile: keyPEM,
		collector.inventoryFile:  inventory,
		collector.scenarioFile:   scenario,
	} {
		if err := writePrivateFile(path, content); err != nil {
			return nativeCollector{}, err
		}
	}
	return collector, nil
}

// simulatorInventory is a bare-monitoring inventory for the simulator's
// control repository: a reviewed version 1 policy with no campaigns,
// workflows or operations, so collection observes repositories and runs only.
func simulatorInventory() []byte {
	const policy = `{"version":1,"control-plane":{"campaigns":{}}}`
	revision := strings.Repeat("0", 40)
	document := map[string]any{
		"version":           1,
		"sourceRepository":  simulatorControlRepository,
		"sourceSHA":         revision,
		"policySHA":         revision,
		"controlRepository": simulatorControlRepository,
		"policyResolution":  "available",
		"sources": map[string]any{
			"campaigns":    map[string]any{"source": "campaigns", "rows": []any{}},
			"repositories": map[string]any{"source": "repositories", "rows": []any{}},
			"workflows":    map[string]any{"source": "workflows", "rows": []any{}},
			"configuration-policy": map[string]any{"source": "configuration-policy", "rows": []any{map[string]any{
				"path":        ".github/workflows/cao.json",
				"raw":         policy,
				"document":    json.RawMessage(policy),
				"diagnostics": []any{map[string]any{"severity": "valid", "title": "Synthetic local simulator policy"}},
			}}},
		},
	}
	content, err := json.Marshal(document)
	if err != nil {
		panic(err)
	}
	return append(content, '\n')
}

func positiveSetting(getenv func(string) string, name string, fallback int) (int, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return value, nil
}

func writePrivateFile(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	// WriteFile keeps the mode of an existing file; enforce owner-only access.
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("restrict %s: %w", path, err)
	}
	return nil
}
