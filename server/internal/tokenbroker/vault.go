package tokenbroker

import (
	"context"
	"net/http"

	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

const vaultResponseLimit = secretvault.MaxSecretBytes

// KeyVault reads a private key secret using Azure managed identity.
type KeyVault struct {
	SecretURL  string
	ClientID   string
	HTTPClient *http.Client
	Identity   ManagedIdentityTokenSource
}

// ManagedIdentityTokenSource supplies a current token for the Key Vault audience.
// Implementations must honor cancellation, reject stale tokens and sanitize errors.
type ManagedIdentityTokenSource = secretvault.ManagedIdentityTokenSource

// ManagedIdentity implements the App Service and IMDS credential protocols.
type ManagedIdentity struct {
	ClientID   string
	HTTPClient *http.Client
}

var _ PrivateKeyReader = KeyVault{}
var _ ManagedIdentityTokenSource = ManagedIdentity{}

// PrivateKey reads the current secret value without caching credentials or keys.
func (v KeyVault) PrivateKey(ctx context.Context) ([]byte, error) {
	return (secretvault.KeyVault{
		SecretURL:  v.SecretURL,
		ClientID:   v.ClientID,
		HTTPClient: v.HTTPClient,
		Identity:   v.Identity,
	}).ReadSecret(ctx)
}

func (v ManagedIdentity) AccessToken(ctx context.Context) (string, error) {
	return (secretvault.ManagedIdentity{
		ClientID:   v.ClientID,
		HTTPClient: v.HTTPClient,
	}).AccessToken(ctx)
}
