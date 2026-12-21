package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Instant;
import java.util.Map;
import org.cao.backend.operational.OperationalBootstrap;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.TestPostgres;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;
import org.junit.jupiter.api.io.TempDir;

/** Real PostgreSQL ingestion of a snapshot built from the shared Go fixture, read-only. */
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class CanonicalIngestionTest {
    private static final Path GO_FIXTURE = Path.of("../../server/testdata/deployed-subset");
    private TestPostgres pg;
    private PostgresEndpoint owner;
    private PostgresEndpoint runtime;

    @BeforeAll
    void start() throws Exception {
        pg = TestPostgres.start();
        owner = pg.endpoint();
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("REVOKE CREATE ON SCHEMA public FROM PUBLIC, cao_runtime");
        }
        runtime = PostgresEndpoint.parse(pg.url(TestPostgres.RUNTIME, "postgres"));
        CanonicalBootstrap.provision(owner, "ns");
        CanonicalBootstrap.provision(owner, "other");
        CanonicalBootstrap.grantRuntime(owner, "cao_runtime");
    }

    @AfterAll
    void stop() throws Exception {
        pg.close();
    }

    private static Path snapshot(Path dir, String runsShard) throws Exception {
        Files.createDirectories(dir.resolve("gh-aw-logs-runs"));
        Files.writeString(dir.resolve("gh-aw-logs-runs/subset.jsonl"), runsShard);
        Files.copy(GO_FIXTURE.resolve("inventory-sources.json"), dir.resolve("inventory-sources.json"));
        String hash = DataRevision.sha256Hex(runsShard.getBytes(StandardCharsets.UTF_8));
        Files.writeString(dir.resolve("payload-hashes.json"),
            "{\"gh-aw-logs-runs/subset.jsonl\":\"" + hash + "\"}");
        return dir;
    }

    private static String goRuns() throws Exception {
        return Files.readString(GO_FIXTURE.resolve("gh-aw-logs-runs/subset.jsonl"));
    }

    private long count(String sql) throws SQLException {
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement(); ResultSet r = s.executeQuery(sql)) {
            r.next();
            return r.getLong(1);
        }
    }

    @Test
    void dataRevisionMatchesGoDirectoryRevisionOracle() throws Exception {
        Map<String, String> manifest = Map.of(
            "gh-aw-logs-records/subset.jsonl", "4748fc72abc802532bdffce5ecaee3ae4e29e16f7d9d4ecaacbe8470332958e3",
            "gh-aw-logs-runs/subset.jsonl", "084edcb27f4a14f62b3bb515c91561f90671b5f33f90ba0cbf4246bf80bbbcc1");
        // Produced by running the verbatim Go directoryRevision over the same inputs.
        assertEquals("sha256:cb73f1755ab27dd5818bae3868e9ad185433a5daf99005d9e10bec028fcac297",
            DataRevision.compute(manifest, Files.readAllBytes(GO_FIXTURE.resolve("inventory-sources.json")),
                DataRevision.EMPTY_MEMORY));
    }

    @Test
    void ingestsRunsAtomicallyIdempotentlyAndDrivesState(@TempDir Path dir) throws Exception {
        PostgresCanonicalStore store = PostgresCanonicalStore.open(runtime, "ns");
        assertFalse(store.state().ready());
        Path src = snapshot(dir, goRuns());
        IngestResult first = store.ingest(src, false);
        assertFalse(first.unchanged());
        assertEquals(1, first.state().revision());
        assertEquals(Map.of("campaigns", 1, "repositories", 1, "workflows", 1, "runs", 1), first.counts());
        assertEquals(Instant.parse("2026-09-23T18:01:00Z"), first.state().evaluatedAt());
        IngestResult again = store.ingest(src, false);
        assertTrue(again.unchanged());
        assertEquals(1, again.state().revision());
        assertEquals(2, store.ingest(src, true).state().revision());
        assertEquals(0, count("SELECT count(*) FROM runs WHERE namespace = 'other'"));
        assertEquals(1, count("SELECT count(*) FROM runs WHERE namespace = 'ns' AND aic_total = 7 "
            + "AND run_link_href = 'https://github.com/githubnext/gh-cao/actions/runs/424242' "
            + "AND run_link_label IS NULL AND github_run_id = '424242' AND attempt = 1 "
            + "AND substr(present_fields::text, 1, 1) IN ('0','1')"));
        assertEquals(1, count("SELECT count(*) FROM workflows WHERE namespace = 'ns' AND campaign_id IS NOT NULL"));
    }

    @Test
    void failedIngestionKeepsPriorPublication(@TempDir Path dir, @TempDir Path bad) throws Exception {
        PostgresCanonicalStore store = PostgresCanonicalStore.open(runtime, "other");
        long before = store.ingest(snapshot(dir, goRuns()), false).state().revision();
        String orphan = goRuns().replace("\"repositoryId\":\"repository:githubnext/gh-cao\",\"workflowId\"",
            "\"repositoryId\":\"repository:missing/none\",\"workflowId\"")
            .replace("\"id\":\"run:424242\"", "\"id\":\"run:999\"");
        assertThrows(SnapshotException.class, () -> store.ingest(snapshot(bad, orphan), true));
        assertEquals(before, store.state().revision());
        assertEquals(1, count("SELECT count(*) FROM runs WHERE namespace = 'other' AND id = 'run:424242'"));
    }

    @Test
    void rejectsTamperedUnsafeAndUnimplementedSnapshots(@TempDir Path dir) throws Exception {
        Path src = snapshot(dir, goRuns());
        Files.writeString(src.resolve("gh-aw-logs-runs/subset.jsonl"), goRuns() + " ");
        assertThrows(SnapshotException.class, () -> Snapshot.open(src));
        Path unsafe = dir.resolve("u");
        Files.createDirectories(unsafe);
        Files.copy(GO_FIXTURE.resolve("inventory-sources.json"), unsafe.resolve("inventory-sources.json"));
        Files.writeString(unsafe.resolve("payload-hashes.json"), "{\"../x.jsonl\":\"" + "0".repeat(64) + "\"}");
        assertThrows(SnapshotException.class, () -> Snapshot.open(unsafe));
        // The real Go fixture has record shards for collections not implemented here: refused, not dropped.
        PostgresCanonicalStore store = PostgresCanonicalStore.open(runtime, "ns");
        assertThrows(SnapshotException.class, () -> store.ingest(GO_FIXTURE, true));
    }

    @Test
    void runtimeFailsClosedWhenUnprovisionedOrDdlAttempted() throws Exception {
        assertThrows(CanonicalStoreException.class, () -> PostgresCanonicalStore.open(runtime, "missing"));
        try (Connection c = DriverManager.getConnection(runtime.jdbcUrl(), runtime.connectionProperties());
             Statement s = c.createStatement()) {
            assertThrows(SQLException.class, () -> s.execute("CREATE TABLE rogue(x int)"));
            assertThrows(SQLException.class, () -> s.execute("UPDATE cao_contract SET digest = 'x'"));
        }
        OperationalBootstrap.class.getName();
    }
}
