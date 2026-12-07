package main

import (
	"fmt"

	"apphost/modules/aspire"
)

// azuriteConnectionName is the connection name the Blob adapter test reads
// from ConnectionStrings__azurite.
const azuriteConnectionName = "azurite"

// azuriteEnabled reads CAO_ASPIRE_AZURITE. Only "true" enables the emulator;
// anything other than empty or "false" fails instead of being guessed.
func azuriteEnabled(getenv func(string) string) (bool, error) {
	switch value := getenv("CAO_ASPIRE_AZURITE"); value {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("CAO_ASPIRE_AZURITE must be true or false, got %q", value)
	}
}

// configureAzurite emulates Azure Blob Storage with Aspire's Azurite
// integration and runs a one-shot `go test` that exercises the session archive
// Blob adapter against it. The dashboard server is not pointed at Azurite: its
// archive configuration accepts only public-cloud Blob, ADX and Entra
// credentials.
func configureAzurite(builder aspire.DistributedApplicationBuilder, layout repositoryLayout) {
	blobs := builder.AddAzureStorage("storage").RunAsEmulator().AddBlobs("blobs")

	builder.AddExecutable("azurite-blob-test", "go", layout.server,
		[]string{"test", "./internal/sessionarchiveblob",
			"-run", "^TestAzuriteBlobStoreIntegration$", "-count=1", "-v"}).
		WithReference(blobs, &aspire.WithReferenceOptions{ConnectionName: ptr(azuriteConnectionName)}).
		WithParentRelationship(blobs).
		WaitFor(blobs)
}
