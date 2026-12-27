package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Instant;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.atomic.AtomicBoolean;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.TestPostgres;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;
import org.junit.jupiter.api.io.TempDir;

/**
 * Real PostgreSQL (disposable loopback instance): owner provisioning versus runtime privileges,
 * atomic publication, rollback on bad evidence, idempotence, replacement and namespace isolation.
 */
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class CanonicalStoreTest {
    private TestPostgres pg;
    private PostgresEndpoint owner;
    private PostgresEndpoint runtime;
    private int namespaces;
    private String namespace;

    @TempDir
    Path dir;

    @BeforeAll
    void startDatabase() throws Exception {
        pg = TestPostgres.start();
        owner = PostgresEndpoint.parse(pg.url(TestPostgres.OWNER, "postgres"));
        try (Connection c = connection(owner); Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("REVOKE CREATE ON SCHEMA public FROM PUBLIC, cao_runtime");
        }
        runtime = PostgresEndpoint.parse(pg.url(TestPostgres.RUNTIME, "postgres"));
    }

    @AfterAll
    void stopDatabase() throws Exception {
        pg.close();
    }

    @BeforeEach
    void freshNamespace() throws Exception {
        namespace = "ns-" + (++namespaces);
        CanonicalBootstrap.provision(owner, namespace);
        try (Connection c = connection(owner); Statement s = c.createStatement()) {
            s.execute("GRANT SELECT, INSERT, UPDATE, DELETE ON cao_canonical_state, canonical_campaigns, "
                + "canonical_repositories, canonical_workflows, canonical_runs TO cao_runtime");
        }
    }

    private static Connection connection(PostgresEndpoint endpoint) throws SQLException {
        return DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties());
    }

    private CanonicalStore store() {
        return CanonicalStore.open(runtime, namespace);
    }

    private Path snapshot(String name, String suffix, String newest) throws IOException {
        return SnapshotFixtures.coherentSnapshot(Files.createDirectory(dir.resolve(name)), suffix, newest);
    }

    private long count(String table, String where) throws SQLException {
        try (Connection c = connection(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT count(*) FROM " + table + " WHERE " + where)) {
            r.next();
            return r.getLong(1);
        }
    }

    @Test
    void ingestPublishesTypedRowsAndRevisionAtomically() throws Exception {
        try (CanonicalStore store = store()) {
            assertEquals(new CanonicalState(false, 0, "", Optional.empty()), store.state());
            IngestResult result = store.ingest(SnapshotManifest.read(snapshot("a", "a",
                "2026-09-23T18:01:00.5Z")), () -> false);
            assertTrue(result.changed());
            assertEquals(1, result.state().revision());
            assertEquals(Optional.of(Instant.parse("2026-09-23T18:01:00.5Z")), result.state().evaluatedAt());
            assertEquals(result.state(), store.state());
            assertEquals(Map.of("campaigns", 1L, "repositories", 1L, "workflows", 1L, "runs", 1L),
                store.counts());
        }
        try (Connection c = connection(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT aic_total, input_tokens, completed_at, run_link_object, "
                 + "present_fields FROM canonical_runs WHERE namespace = '" + namespace + "'")) {
            assertTrue(r.next());
            assertEquals(new java.math.BigDecimal("7.25"), r.getBigDecimal(1));
            assertEquals(100L, r.getLong(2));
            assertEquals(Instant.parse("2026-09-23T18:01:00.5Z"),
                r.getObject(3, java.time.OffsetDateTime.class).toInstant());
            assertEquals(null, r.getObject(4));
        }
        try (Connection c = connection(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT repository_link_object, repository_link_href "
                 + "FROM canonical_repositories WHERE namespace = '" + namespace + "'")) {
            assertTrue(r.next());
            assertTrue(r.getBoolean(1));
            assertEquals("https://github.com/contoso/app", r.getString(2));
        }
    }

    @Test
    void reingestingTheSameBytesIsANoOp() throws Exception {
        try (CanonicalStore store = store()) {
            SnapshotManifest manifest = SnapshotManifest.read(snapshot("a", "a", "2026-09-23T18:01:00Z"));
            IngestResult first = store.ingest(manifest, () -> false);
            IngestResult second = store.ingest(manifest, () -> false);
            assertTrue(first.changed());
            assertFalse(second.changed());
            assertEquals(first.state(), second.state());
            assertEquals(1, store.state().revision());
            assertEquals(1, count("canonical_runs", "namespace = '" + namespace + "'"));
        }
    }

    @Test
    void newSnapshotReplacesThePreviousDatasetCompletely() throws Exception {
        try (CanonicalStore store = store()) {
            store.ingest(SnapshotManifest.read(snapshot("a", "a", "2026-09-23T18:01:00Z")), () -> false);
            IngestResult second = store.ingest(SnapshotManifest.read(snapshot("b", "b",
                "2026-09-24T09:00:00Z")), () -> false);
            assertEquals(2, second.state().revision());
            assertEquals(Optional.of(Instant.parse("2026-09-24T09:00:00Z")), second.state().evaluatedAt());
            assertEquals(0, count("canonical_runs", "namespace = '" + namespace + "' AND id = 'run:a'"));
            assertEquals(1, count("canonical_runs", "namespace = '" + namespace + "' AND id = 'run:b'"));
            assertEquals(1, store.counts().get("campaigns"));
        }
    }

    private void assertRolledBackKeepingFirst(CanonicalStore store, Path bad,
        Class<? extends RuntimeException> expected) {
        CanonicalState before = store.state();
        assertThrows(expected, () -> store.ingest(SnapshotManifest.read(bad), () -> false));
        assertEquals(before, store.state());
        assertEquals(Map.of("campaigns", 1L, "repositories", 1L, "workflows", 1L, "runs", 1L),
            store.counts());
    }

    @Test
    void invalidEvidenceRollsBackAndKeepsTheLastCompleteDataset() throws Exception {
        try (CanonicalStore store = store()) {
            store.ingest(SnapshotManifest.read(snapshot("good", "g", "2026-09-23T18:01:00Z")), () -> false);

            String[] orphan = SnapshotFixtures.coherent("o", "2026-09-25T00:00:00Z");
            orphan[3] = SnapshotFixtures.run("run:o", "repository:contoso/o", "workflow:missing",
                "2026-09-25T00:00:00Z");
            assertRolledBackKeepingFirst(store, SnapshotFixtures.snapshot(
                Files.createDirectory(dir.resolve("orphan")), orphan), SnapshotException.class);

            String[] duplicate = SnapshotFixtures.coherent("d", "2026-09-25T00:00:00Z");
            String[] twice = {duplicate[0], duplicate[1], duplicate[2], duplicate[3], duplicate[3]};
            assertRolledBackKeepingFirst(store, SnapshotFixtures.snapshot(
                Files.createDirectory(dir.resolve("dup")), twice), SnapshotException.class);

            String[] mismatch = SnapshotFixtures.coherent("m", "2026-09-25T00:00:00Z");
            mismatch[3] = SnapshotFixtures.run("run:m", "repository:contoso/other", "workflow:m",
                "2026-09-25T00:00:00Z");
            String[] other = {mismatch[0], mismatch[1], SnapshotFixtures.repository("repository:contoso/other",
                "2026-09-23T18:00:00Z"), mismatch[2], mismatch[3]};
            assertRolledBackKeepingFirst(store, SnapshotFixtures.snapshot(
                Files.createDirectory(dir.resolve("mismatch")), other), SnapshotException.class);

            String[] unknownCampaign = SnapshotFixtures.coherent("u", "2026-09-25T00:00:00Z");
            unknownCampaign[2] = SnapshotFixtures.workflow("workflow:u", "repository:contoso/u", "campaign:none");
            assertRolledBackKeepingFirst(store, SnapshotFixtures.snapshot(
                Files.createDirectory(dir.resolve("campaign")), unknownCampaign), SnapshotException.class);

            Path tampered = snapshot("tamper", "t", "2026-09-25T00:00:00Z");
            Path shard = tampered.resolve("gh-aw-logs-runs/one.jsonl");
            Files.writeString(shard, Files.readString(shard).replace("review", "reviex"));
            assertRolledBackKeepingFirst(store, tampered, SnapshotException.class);

            Path badType = SnapshotFixtures.snapshot(Files.createDirectory(dir.resolve("type")),
                SnapshotFixtures.line("campaigns", "{\"id\":\"c\",\"enabled\":1}"));
            assertRolledBackKeepingFirst(store, badType, SnapshotException.class);

            assertEquals(1, count("canonical_runs", "namespace = '" + namespace + "' AND id = 'run:g'"));
        }
    }

    @Test
    void cancellationRollsBackWithoutPublishing() throws Exception {
        try (CanonicalStore store = store()) {
            SnapshotManifest manifest = SnapshotManifest.read(snapshot("a", "a", "2026-09-23T18:01:00Z"));
            AtomicBoolean cancel = new AtomicBoolean();
            cancel.set(true);
            assertThrows(SnapshotException.class, () -> store.ingest(manifest, cancel::get));
            assertEquals(0, store.state().revision());
            assertEquals(0L, store.counts().get("runs"));
        }
    }

    @Test
    void concurrentIngestionsSerializeAndLeaveOneCompleteDataset() throws Exception {
        Path first = snapshot("c1", "p", "2026-09-23T18:01:00Z");
        Path second = snapshot("c2", "q", "2026-09-24T18:01:00Z");
        try (CanonicalStore store = store(); ExecutorService pool = Executors.newFixedThreadPool(2)) {
            CountDownLatch go = new CountDownLatch(1);
            Future<IngestResult> a = pool.submit(() -> {
                go.await();
                return store.ingest(SnapshotManifest.read(first), () -> false);
            });
            Future<IngestResult> b = pool.submit(() -> {
                go.await();
                return store.ingest(SnapshotManifest.read(second), () -> false);
            });
            go.countDown();
            a.get();
            b.get();
            assertEquals(2, store.state().revision());
            assertEquals(Map.of("campaigns", 1L, "repositories", 1L, "workflows", 1L, "runs", 1L),
                store.counts());
            long runs = count("canonical_runs", "namespace = '" + namespace + "' AND id IN ('run:p','run:q')");
            assertEquals(1, runs);
            assertEquals(store.state().dataRevision().equals(SnapshotManifest.read(first).dataRevision()),
                count("canonical_runs", "namespace = '" + namespace + "' AND id = 'run:p'") == 1);
        }
    }

    @Test
    void namespacesAreIsolated() throws Exception {
        String other = namespace + "-other";
        CanonicalBootstrap.provision(owner, other);
        try (CanonicalStore mine = store(); CanonicalStore theirs = CanonicalStore.open(runtime, other)) {
            mine.ingest(SnapshotManifest.read(snapshot("a", "a", "2026-09-23T18:01:00Z")), () -> false);
            assertEquals(0, theirs.state().revision());
            assertEquals(0L, theirs.counts().get("runs"));
            theirs.ingest(SnapshotManifest.read(snapshot("b", "a", "2026-09-23T18:01:00Z")), () -> false);
            mine.ingest(SnapshotManifest.read(snapshot("c", "z", "2026-09-30T18:01:00Z")), () -> false);
            assertEquals(1L, theirs.counts().get("runs"));
            assertEquals(1, count("canonical_runs", "namespace = '" + other + "' AND id = 'run:a'"));
        }
    }

    @Test
    void openFailsClosedForUnprovisionedNamespacesAndSchemaMismatch() throws Exception {
        assertThrows(CanonicalStoreException.class, () -> CanonicalStore.open(runtime, "never-provisioned"));
        try (Connection c = connection(owner); Statement s = c.createStatement()) {
            s.execute("UPDATE cao_canonical_state SET schema_digest = '" + "0".repeat(64)
                + "' WHERE namespace = '" + namespace + "'");
        }
        assertTrue(assertThrows(CanonicalStoreException.class, this::store).getMessage()
            .contains("different schema"));
        assertTrue(assertThrows(CanonicalStoreException.class,
            () -> CanonicalBootstrap.provision(owner, namespace)).getMessage()
            .contains("migration is not implemented"));
        assertThrows(CanonicalStoreException.class, () -> CanonicalStore.open(runtime, ""));
    }

    @Test
    void runtimeRoleCannotRunDdlOrBypassTheStore() throws Exception {
        try (Connection c = connection(runtime); Statement s = c.createStatement()) {
            assertThrows(SQLException.class, () -> s.execute("CREATE TABLE canonical_evil(x int)"));
            assertThrows(SQLException.class, () -> s.execute("DROP TABLE canonical_runs"));
            assertThrows(SQLException.class, () -> s.execute("TRUNCATE canonical_runs"));
        }
    }

    @Test
    void closedStoreRefusesEveryOperation() throws Exception {
        CanonicalStore store = store();
        store.close();
        assertThrows(CanonicalStoreException.class, store::state);
        assertThrows(CanonicalStoreException.class, store::counts);
        SnapshotManifest manifest = SnapshotManifest.read(snapshot("a", "a", "2026-09-23T18:01:00Z"));
        assertThrows(CanonicalStoreException.class, () -> store.ingest(manifest, () -> false));
    }
}
