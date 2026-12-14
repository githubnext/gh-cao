package sessionarchiveblob

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

func TestFromEnvWithVaultRejectsInlineSecretAndResolvesVaultCustody(t *testing.T) {
	dir := t.TempDir()
	secretFile := filepath.Join(dir, "blob.secret")
	if err := os.WriteFile(secretFile, []byte("vault-blob-client-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	inline := map[string]string{ // #nosec G101 -- Synthetic negative fixture, not a credential.
		"CAO_SESSION_ARCHIVE_BLOB_ENABLED":       "false",
		"CAO_SESSION_ARCHIVE_BLOB_CLIENT_SECRET": "inline-blob-secret",
	}
	if _, err := FromEnvWithVault(
		t.Context(),
		func(name string) string { return inline[name] },
		&secretvault.Resolver{
			Mode:      secretvault.ModeHosted,
			LookupEnv: func(name string) (string, bool) { v, ok := inline[name]; return v, ok },
		},
	); err == nil || strings.Contains(err.Error(), "inline-blob-secret") {
		t.Fatalf("expected inline hosted Blob secret to fail closed even when disabled, got %v", err)
	}

	hosted := map[string]string{
		"CAO_SESSION_ARCHIVE_BLOB_ENABLED":            "true",
		"CAO_SESSION_ARCHIVE_BLOB_ACCOUNT":            "caosessionarchive",
		"CAO_SESSION_ARCHIVE_BLOB_CONTAINER":          "archives",
		"CAO_SESSION_ARCHIVE_BLOB_PREFIX":             "v1",
		"CAO_SESSION_ARCHIVE_BLOB_ADX_ENDPOINT":       "https://synthetic.northcentralus.kusto.windows.net",
		"CAO_SESSION_ARCHIVE_BLOB_ADX_DATABASE":       "CAO",
		"CAO_SESSION_ARCHIVE_BLOB_ADX_TABLE":          "SessionArchives",
		"CAO_SESSION_ARCHIVE_BLOB_NAMESPACE":          "default",
		"CAO_SESSION_ARCHIVE_BLOB_REPOSITORY_IDS":     "repo",
		"CAO_SESSION_ARCHIVE_BLOB_TENANT_ID":          "11111111-1111-1111-1111-111111111111",
		"CAO_SESSION_ARCHIVE_BLOB_CLIENT_ID":          "22222222-2222-2222-2222-222222222222",
		"CAO_SESSION_ARCHIVE_BLOB_DATA_APPROVED":      "true",
		"CAO_SESSION_ARCHIVE_BLOB_SINGLE_REPLICA":     "true",
		"CAO_SESSION_ARCHIVE_BLOB_CLIENT_SECRET_FILE": secretFile,
	}
	config, err := FromEnvWithVault(
		t.Context(),
		func(name string) string { return hosted[name] },
		&secretvault.Resolver{
			Mode:      secretvault.ModeHosted,
			LookupEnv: func(name string) (string, bool) { v, ok := hosted[name]; return v, ok },
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if config.ClientSecret != "vault-blob-client-secret" {
		t.Fatalf("unexpected resolved client secret: %q", config.ClientSecret)
	}
}
