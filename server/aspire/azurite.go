package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"apphost/modules/aspire"
)

const (
	// Official Azurite image, pulled directly from MCR rather than through an
	// Aspire Azure hosting package.
	azuriteImage    = "mcr.microsoft.com/azure-storage/azurite"
	azuriteImageTag = "3.38.0"
	azuriteBlobPort = 10000
	// Synthetic account name; the session archive tests require an explicit
	// lowercase account that never matches a real deployment.
	azuriteAccount = "caoaspire"
)

// azuriteEmulator describes the opt-in local Blob emulator. The key is a new
// random synthetic value on every run and never leaves the AppHost session.
type azuriteEmulator struct {
	account string
	key     string
}

// resolveAzurite reads CAO_ASPIRE_AZURITE. Only "true" enables the emulator;
// anything other than empty or "false" fails instead of being guessed.
func resolveAzurite(getenv func(string) string) (*azuriteEmulator, error) {
	switch value := getenv("CAO_ASPIRE_AZURITE"); value {
	case "", "false":
		return nil, nil //nolint:nilnil // A nil emulator means the opt-in Azurite resources are disabled.
	case "true":
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("generate Azurite account key: %w", err)
		}
		return &azuriteEmulator{account: azuriteAccount, key: base64.StdEncoding.EncodeToString(key)}, nil
	default:
		return nil, fmt.Errorf("CAO_ASPIRE_AZURITE must be true or false, got %q", value)
	}
}

// configureAzurite runs Blob-only Azurite with a single synthetic account and
// a one-shot `go test` that exercises the session archive Blob adapter against
// it. The dashboard server is not pointed at Azurite: its archive
// configuration accepts only public-cloud Blob, ADX and Entra credentials.
func configureAzurite(builder aspire.DistributedApplicationBuilder, emulator *azuriteEmulator, layout repositoryLayout) {
	key := builder.AddParameter("azurite-account-key",
		&aspire.AddParameterOptions{Value: &emulator.key, Secret: ptr(true)})
	azurite := builder.AddContainer("azurite", azuriteImage).
		WithImageTag(azuriteImageTag).
		WithArgs([]string{"azurite-blob",
			"--blobHost", "0.0.0.0",
			"--blobPort", fmt.Sprint(azuriteBlobPort),
			"--location", "/data"}).
		WithEnvironment("AZURITE_ACCOUNTS", aspire.RefExpr("%s:%s", emulator.account, key)).
		WithHttpEndpoint(&aspire.WithHttpEndpointOptions{Name: ptr("blob"), TargetPort: ptr(azuriteBlobPort)})
	blobPort := azurite.GetEndpoint("blob").Property(aspire.EndpointPropertyPort)

	builder.AddExecutable("azurite-blob-test", "go", layout.server,
		[]string{"test", "./internal/sessionarchiveblob",
			"-run", "^TestAzuriteBlobStoreIntegration$", "-count=1", "-v"}).
		WithEnvironment("CAO_AZURITE_BLOB_URL", aspire.RefExpr("http://127.0.0.1:%s/%s", blobPort, emulator.account)).
		WithEnvironment("CAO_AZURITE_ACCOUNT", emulator.account).
		WithEnvironment("CAO_AZURITE_KEY", key).
		WithParentRelationship(azurite).
		WaitFor(azurite)
}
