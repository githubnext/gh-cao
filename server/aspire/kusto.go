package main

import "apphost/modules/aspire"

// configureKusto emulates Azure Data Explorer with Aspire's Kusto emulator
// integration. Starting `kusto` from the dashboard accepts the emulator
// license (https://aka.ms/adx.emulator.license); the one-shot
// `kusto-emulator-test` then runs the ADX ingestion and session archive
// acceptance tests against the real Kusto engine. As with Azurite, the
// dashboard server is not pointed at the emulator: its ADX configuration
// accepts only *.kusto.windows.net endpoints with Entra credentials.
func configureKusto(builder aspire.DistributedApplicationBuilder, layout repositoryLayout) {
	kusto := builder.AddAzureKustoCluster("kusto").RunAsEmulator().WithExplicitStart()
	port := kusto.GetEndpoint("http").Property(aspire.EndpointPropertyPort)

	builder.AddExecutable("kusto-emulator-test", "go", layout.server,
		[]string{"test", "./internal/adxingest", "./internal/sessionarchiveblob",
			"-run", "^TestKusto(Emulator|ArchiveMembership|AnalyticalCorpus|KeywordLowering)", "-count=1", "-timeout=15m", "-v"}).
		WithEnvironment("CAO_KUSTO_EMULATOR_URL", aspire.RefExpr("http://127.0.0.1:%s", port)).
		WithEnvironment("CAO_SESSION_ARCHIVE_REQUIRE_KUSTO", "1").
		WithParentRelationship(kusto).
		WaitFor(kusto)
}
