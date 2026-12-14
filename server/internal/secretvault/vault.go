// Package secretvault resolves server credentials through explicit vault
// backends without importing cloud identity or secret-management SDKs.
//
// In hosted mode every credential must originate from Azure Key Vault (via
// Managed Identity over HTTPS) or a confined, non-world-readable secret mount
// validated with os.OpenRoot. Raw inline environment variables are rejected
// when hosted and permitted only in explicitly local development modes.
package secretvault

import (
	"context"
	"errors"
)

// MaxSecretBytes bounds secret responses and mounted secret files so an
// unexpected payload cannot exhaust process memory.
const MaxSecretBytes = 64 * 1024

// Mode controls whether inline environment variables may supply secrets when no
// vault backend is configured for a secret.
type Mode int

const (
	// ModeHosted requires every secret to come from Key Vault or a confined
	// secret file/directory mount and rejects raw inline environment values.
	ModeHosted Mode = iota
	// ModeLocal prefers configured vault sources (failing closed if a
	// configured vault source fails) and falls back to inline environment
	// variables for local development and loopback testing.
	ModeLocal
)

// SourceKind classifies which backend supplied a resolved secret without
// exposing secret material, file paths, or URLs in logs or diagnostics.
type SourceKind string

const (
	SourceNone      SourceKind = "none"
	SourceKeyVault  SourceKind = "key-vault"
	SourceFile      SourceKind = "file"
	SourceDirectory SourceKind = "vault-directory"
	SourceEnv       SourceKind = "environment"
)

// ErrNotConfigured indicates that no source was configured for an optional
// secret.
var ErrNotConfigured = errors.New("secret is not configured")

// SecretReader reads the current secret bytes on demand without caching
// credential material in the adapter.
type SecretReader interface {
	ReadSecret(context.Context) ([]byte, error)
}

// Resolved carries a resolved secret and its non-sensitive provenance kind.
type Resolved struct {
	Value  []byte
	Source SourceKind
}

// String returns Value as a string.
func (r Resolved) String() string {
	return string(r.Value)
}

// Wipe overwrites b in place so transient key buffers do not linger after
// parsing.
func Wipe(b []byte) {
	clear(b)
}

// Spec declares how a named secret is located across Key Vault, confined file
// mounts, confined vault directories, and (in ModeLocal only) inline
// environment variables.
type Spec struct {
	// Name is the canonical identifier used in sanitized error messages and
	// default environment variable derivations (for example
	// "CAO_SESSION_SECRET").
	Name string

	// KeyVaultURLEnv overrides the default "<Name>_KEY_VAULT_SECRET_URL"
	// variable holding a full Key Vault secret URI.
	KeyVaultURLEnv string
	// KeyVaultURLEnvAliases lists additional environment variable names that
	// may supply the full Key Vault secret URI (checked in order after
	// KeyVaultURLEnv).
	KeyVaultURLEnvAliases []string

	// SecretNameEnv overrides the default "<Name>_SECRET_NAME" variable naming
	// a secret inside CAO_SECRET_VAULT_URL or CAO_SECRET_VAULT_DIR.
	SecretNameEnv string

	// FileEnv overrides the default "<Name>_FILE" variable holding a path to a
	// confined secret file.
	FileEnv string
	// FileEnvAliases lists additional environment variable names that may
	// supply a confined secret file path.
	FileEnvAliases []string

	// DirectoryFileNames lists candidate file names inside CAO_SECRET_VAULT_DIR
	// or CREDENTIALS_DIRECTORY. Defaults to []string{Name}.
	DirectoryFileNames []string

	// InlineEnv lists raw value environment variables. Defaults to
	// []string{Name}. In ModeHosted, non-empty values without an active vault
	// source fail closed.
	InlineEnv []string

	// AllowBase64Env optionally names a base64-encoded inline environment
	// variable accepted only in ModeLocal and rejected in ModeHosted.
	AllowBase64Env string

	// TrimSpace strips leading and trailing ASCII/Unicode whitespace (such as
	// trailing newlines in mounted secret files) from resolved values.
	TrimSpace bool
}
