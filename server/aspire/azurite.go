package main

import "apphost/modules/aspire"

// azuriteConnectionName is the connection name the Blob adapter test reads
// from ConnectionStrings__azurite.
const azuriteConnectionName = "azurite"

// configureAzurite emulates Azure Blob Storage with Aspire's Azurite
// integration. Start `storage` from the dashboard; the one-shot
// `azurite-blob-test` then exercises the session archive Blob adapter against
// it. The dashboard server is not pointed at Azurite: its archive
// configuration accepts only public-cloud Blob, ADX and Entra credentials.
func configureAzurite(builder aspire.DistributedApplicationBuilder, layout repositoryLayout) {
	storage := builder.AddAzureStorage("storage").RunAsEmulator().WithExplicitStart()
	blobs := storage.AddBlobs("blobs")

	builder.AddExecutable("azurite-blob-test", "go", layout.server,
		[]string{"test", "./internal/sessionarchiveblob",
			"-run", "^TestAzuriteBlobStoreIntegration$", "-count=1", "-v"}).
		WithReference(blobs, &aspire.WithReferenceOptions{ConnectionName: ptr(azuriteConnectionName)}).
		WithParentRelationship(storage).
		WaitFor(blobs)
}
