package server

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/postgresx"
	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

var collectEnvLog = logger.New("cao:server:collectenv")

// collectorProfile identifies which of the two mutually exclusive
// collection profiles CollectorConfigFromEnv selected. It is useful for
// diagnosing a misconfigured deployment without logging any of the
// resolved configuration values themselves.
type collectorProfile string

const (
	collectorProfileActionsSnapshot collectorProfile = "actions-snapshot"
	collectorProfileCollection      collectorProfile = "collection"
)

// classifyCollectorProfile decides which collection profile a raw
// CAO_COLLECT_APP_ID value selects: a blank value selects the default
// published-snapshot Actions profile, and any other value selects the
// collection profile. It is a pure function extracted from
// CollectorConfigFromEnv so this branch is independently testable without
// touching the process environment or requiring a valid App identifier.
func classifyCollectorProfile(rawAppID string) collectorProfile {
	if strings.TrimSpace(rawAppID) == "" {
		return collectorProfileActionsSnapshot
	}
	return collectorProfileCollection
}

func collectorPrivateKeySpec() secretvault.Spec {
	return secretvault.Spec{
		Name:               "CAO_COLLECT_PRIVATE_KEY",
		AllowBase64Env:     "CAO_COLLECT_PRIVATE_KEY_BASE64",
		DirectoryFileNames: []string{"CAO_COLLECT_PRIVATE_KEY", "private-key.pem"},
	}
}

// CollectorConfigFromEnv reads the optional collection profile from the
// environment for local bearer serving.
//
// It returns nil when CAO_COLLECT_APP_ID is unset, which selects the default
// Actions profile. Secrets are read from the environment only; they are never
// written to policy, logs, or status.
//
//nolint:nilnil // a nil config with a nil error is the documented "Actions profile selected" result.
func CollectorConfigFromEnv() (*CollectorConfig, error) {
	return collectorConfigFromEnv(context.Background(), secretvault.LocalFromEnv(), false)
}

// HostedCollectorConfigFromEnv reads the optional collection profile for
// hosted serving and standalone collection workers, requiring any App private
// key to resolve from Key Vault or a confined secret mount.
//
//nolint:nilnil // a nil config with a nil error is the documented "Actions profile selected" result.
func HostedCollectorConfigFromEnv(ctx context.Context, vault *secretvault.Resolver) (*CollectorConfig, error) {
	if vault == nil {
		vault = secretvault.HostedFromEnv()
	}
	return collectorConfigFromEnv(ctx, vault, true)
}

//nolint:nilnil // a nil config with a nil error is the documented "Actions profile selected" result.
func collectorConfigFromEnv(ctx context.Context, vault *secretvault.Resolver, hosted bool) (*CollectorConfig, error) {
	if hosted && (strings.TrimSpace(os.Getenv("CAO_COLLECT_PRIVATE_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("CAO_COLLECT_PRIVATE_KEY_BASE64")) != "") {
		return nil, errors.New("hosted mode forbids inline environment secret CAO_COLLECT_PRIVATE_KEY; configure Key Vault or a confined secret mount")
	}
	native, err := collectorFeatureBool("CAO_COLLECT_NATIVE")
	if err != nil {
		return nil, err
	}
	values, err := collectorFeatureBool("CAO_COLLECT_NATIVE_VALUES")
	if err != nil {
		return nil, err
	}
	inventoryDigest := strings.TrimSpace(os.Getenv("CAO_COLLECT_NATIVE_INVENTORY_DIGEST"))
	rawAppID := strings.TrimSpace(os.Getenv("CAO_COLLECT_APP_ID"))
	profile := classifyCollectorProfile(rawAppID)
	if profile == collectorProfileActionsSnapshot {
		if native || values || inventoryDigest != "" || strings.TrimSpace(os.Getenv("CAO_COLLECT_NATIVE_INVENTORY_REVISION")) != "" {
			return nil, errors.New("native collection features require CAO_COLLECT_APP_ID")
		}
		collectEnvLog.Printf("collector profile resolved profile=%s", profile)
		return nil, nil
	}
	appID, err := strconv.ParseInt(rawAppID, 10, 64)
	if err != nil || appID <= 0 {
		return nil, errors.New("CAO_COLLECT_APP_ID must be a positive GitHub App identifier")
	}
	if !native {
		return nil, errors.New("app-backed collection requires CAO_COLLECT_NATIVE=true; the filesystem collector is retired")
	}
	if err := rejectRetiredCollectorEnvironment(os.Getenv); err != nil {
		return nil, err
	}
	admitOnly, err := collectorFeatureBool("CAO_COLLECT_ADMIT_ONLY")
	if err != nil {
		return nil, err
	}
	var privateKey []byte
	if !admitOnly {
		if hosted {
			key, _, resolveErr := vault.ResolveRequiredBytes(ctx, collectorPrivateKeySpec())
			if resolveErr != nil {
				return nil, resolveErr
			}
			privateKey = key
		} else {
			key, resolveErr := collectorPrivateKey()
			if resolveErr != nil {
				return nil, resolveErr
			}
			privateKey = key
		}
	}
	collectEnvLog.Printf("collector profile resolved profile=%s admit_only=%t", profile, admitOnly)
	config := &CollectorConfig{
		NativeAcquisition:         native,
		NativeValues:              values,
		NativeInventoryDigest:     inventoryDigest,
		AppID:                     appID,
		AdmitOnly:                 admitOnly,
		PrivateKeyPEM:             privateKey,
		BaseURL:                   strings.TrimSpace(os.Getenv("CAO_COLLECT_GITHUB_API_URL")),
		UploadURL:                 strings.TrimSpace(os.Getenv("CAO_COLLECT_GITHUB_UPLOAD_URL")),
		CatalogRoot:               strings.TrimSpace(os.Getenv("CAO_COLLECT_CATALOG_ROOT")),
		ControlRepository:         strings.TrimSpace(os.Getenv("CAO_COLLECT_CONTROL_REPOSITORY")),
		PolicyPath:                strings.TrimSpace(os.Getenv("CAO_POLICY_PATH")),
		Consumer:                  strings.TrimSpace(os.Getenv("CAO_COLLECT_CONSUMER")),
		WindowDays:                envInt("CAO_COLLECT_WINDOW_DAYS"),
		RunLimit:                  envInt("CAO_COLLECT_RUN_LIMIT"),
		MaxStorageMB:              envInt("CAO_COLLECT_MAX_STORAGE_MB"),
		RequestTimeoutMinutes:     envInt("CAO_COLLECT_REQUEST_TIMEOUT_MINUTES"),
		RateLimitFloor:            envInt("CAO_COLLECT_RATE_LIMIT_FLOOR"),
		Workers:                   envInt("CAO_COLLECT_WORKERS"),
		QueueMaxLength:            envInt("CAO_COLLECT_QUEUE_MAX_LENGTH"),
		InventoryLimit:            envInt("CAO_COLLECT_INVENTORY_LIMIT"),
		MinValueInterval:          envDuration("CAO_COLLECT_PROJECTION_INTERVAL"),
		CollectionTimeout:         envDuration("CAO_COLLECT_TIMEOUT"),
		RecoverDeliveries:         envBool("CAO_COLLECT_RECOVER_DELIVERIES"),
		RepositoryRefreshInterval: envStrictDuration("CAO_COLLECT_REPOSITORY_REFRESH_INTERVAL"),
	}
	if err := config.ApplyNativeEnvironment(os.Getenv); err != nil {
		return nil, err
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return config, nil
}

func collectorFeatureBool(name string) (bool, error) {
	return collectorFeatureBoolWithLookup(name, os.Getenv)
}

func collectorFeatureBoolWithLookup(name string, lookup func(string) string) (bool, error) {
	raw := strings.TrimSpace(lookup(name))
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return value, nil
}

// collectorPrivateKey prefers a mounted secret file, then a single-line base64
// value for hosts that cannot preserve multiline environment variables, then
// the inline PEM used by deployments that do preserve it.
func collectorPrivateKey() ([]byte, error) {
	if path := strings.TrimSpace(os.Getenv("CAO_COLLECT_PRIVATE_KEY_FILE")); path != "" {
		// #nosec G304,G703 -- the operator explicitly configures the private-key file path.
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read CAO_COLLECT_PRIVATE_KEY_FILE: %w", err)
		}
		return content, nil
	}
	if encoded := strings.TrimSpace(os.Getenv("CAO_COLLECT_PRIVATE_KEY_BASE64")); encoded != "" {
		content, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, fmt.Errorf("decode CAO_COLLECT_PRIVATE_KEY_BASE64: %w", err)
		}
		if len(strings.TrimSpace(string(content))) == 0 {
			return nil, errors.New("CAO_COLLECT_PRIVATE_KEY_BASE64 decodes to an empty private key")
		}
		return content, nil
	}
	inline := strings.TrimSpace(os.Getenv("CAO_COLLECT_PRIVATE_KEY"))
	if inline == "" {
		return nil, errors.New(
			"collection requires CAO_COLLECT_PRIVATE_KEY_FILE, CAO_COLLECT_PRIVATE_KEY_BASE64, or CAO_COLLECT_PRIVATE_KEY")
	}
	return []byte(inline), nil
}

func envInt(name string) int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name)))
	if err != nil {
		return 0
	}
	return value
}

func envDuration(name string) time.Duration {
	value, err := time.ParseDuration(strings.TrimSpace(os.Getenv(name)))
	if err != nil {
		return 0
	}
	return value
}

// envStrictDuration returns -1 for a malformed value so validation fails
// closed instead of silently applying a default.
func envStrictDuration(name string) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return 0
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return -1
	}
	return value
}

func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// NewCollectorFromEnv assembles the collection profile for the worker roles,
// which run the same binary without serving the dashboard.
func NewCollectorFromEnv(ctx context.Context, databaseQueriesPath string) (*Collector, error) {
	for _, name := range []string{"CAO_SESSION_ARCHIVE_ENABLED", "CAO_SESSION_ARCHIVE_BLOB_ENABLED"} {
		if value := os.Getenv(name); value != "" && value != "false" {
			return nil, errors.New("session archive requires an owning persistent server, not standalone collect/backfill roles")
		}
	}
	if value := os.Getenv("CAO_ADX_TRACES_ENABLED"); value != "" && value != "false" {
		return nil, errors.New("unified traces require the OAuth server with co-resident collection workers, not standalone collect/backfill roles")
	}
	vault := secretvault.HostedFromEnv()
	config, err := HostedCollectorConfigFromEnv(ctx, vault)
	if err != nil {
		return nil, err
	}
	if config == nil {
		return nil, errors.New("collection is not configured; CAO_COLLECT_APP_ID is required")
	}
	if config.AdmitOnly {
		return nil, errors.New(
			"the collect and backfill roles require collection credentials; " +
				"unset CAO_COLLECT_ADMIT_ONLY")
	}
	if strings.TrimSpace(os.Getenv("CAO_SOURCE_DIRECTORY")) != "" {
		return nil, errors.New(
			"collection and published-snapshot ingestion are alternatives: " +
				"unset CAO_SOURCE_DIRECTORY to run the collection profile")
	}
	host, err := loadHostedPolicyFromEnv(ctx, vault)
	if err != nil {
		return nil, err
	}
	if err := validateStandaloneOperational(host); err != nil {
		return nil, err
	}
	postgresURL, _, err := vault.ResolvePostgresDSN(ctx, "", "CAO_POSTGRES_URL")
	if err != nil {
		if errors.Is(err, secretvault.ErrNotConfigured) {
			return nil, errors.New("CAO_POSTGRES_URL is required")
		}
		return nil, fmt.Errorf("resolve CAO_POSTGRES_URL: %w", err)
	}
	if postgresURL == "" {
		return nil, errors.New("CAO_POSTGRES_URL is required")
	}
	store, _, err := newOperationalStore(ctx, host)
	if err != nil {
		return nil, err
	}
	databaseNamespace := strings.TrimSpace(host.DatabaseNamespace)
	if databaseNamespace == "" {
		databaseNamespace = "hosted-dashboard"
	}
	database, err := postgresx.OpenWithNamespace(ctx, postgresURL, databaseNamespace)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("connect to dashboard Postgres failed")
	}
	collector, err := NewCollector(ctx, store, database, *config, databaseQueriesPath)
	if err != nil {
		_ = database.Close()
		_ = store.Close()
	}
	return collector, err
}
