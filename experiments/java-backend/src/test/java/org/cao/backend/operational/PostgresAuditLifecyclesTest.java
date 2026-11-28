package org.cao.backend.operational;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.io.ByteArrayOutputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.Map;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class PostgresAuditLifecyclesTest {
    private static final ObjectMapper JSON = new ObjectMapper();
    private static final String ID = "a".repeat(64);
    private static final String READER = "cao_evidence";
    private TestPostgres postgres;

    @BeforeAll
    void startDatabase() throws Exception {
        postgres = TestPostgres.start();
        OperationalBootstrap.provision(postgres.endpoint(), "lifecycle-main");
        OperationalBootstrap.provision(postgres.endpoint(), "lifecycle-other");
        try (Connection c = connect(postgres.endpoint()); Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_evidence LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("CREATE ROLE cao_no_evidence LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("GRANT SELECT ON cao_operational_namespaces TO cao_evidence, cao_no_evidence");
            s.execute("GRANT SELECT ON cao_operational_audit_events TO cao_evidence");
        }
    }

    @AfterAll
    void stopDatabase() throws Exception {
        if (postgres != null) {
            postgres.close();
        }
    }

    @Test
    void cliReadsCommittedHistoryInOneNamespaceWithSelectOnlyGrantsAndEmitsNoPrivateFields()
        throws Exception {
        try (PostgresOperationalStore store = PostgresOperationalStore.open(postgres.endpoint(), "lifecycle-main");
             PostgresOperationalStore other = PostgresOperationalStore.open(postgres.endpoint(), "lifecycle-other")) {
            Instant first = store.append(AuditEvent.of("admin.rebuild.admitted", "success", "synthetic-actor",
                Map.of("rebuild_id", ID, "arbitrary", "synthetic-payload"))).occurredAt();
            store.append(AuditEvent.of("admin.denied", "denied", "synthetic-actor", Map.of()));
            other.append(AuditEvent.of("admin.rebuild.completed", "success", "other-actor",
                Map.of("rebuild_id", ID, "state", "succeeded", "revision", "other-revision")));
            Clock clock = Clock.fixed(first.plus(Duration.ofHours(2)), ZoneOffset.UTC);

            Cli capped = cli(READER, "lifecycle-main", clock, "--max-events", "1");
            assertEquals(1, capped.exit());
            assertEquals("incomplete", capped.json().path("status").asText());
            assertFalse(capped.json().path("tail_reached").asBoolean());
            assertEquals("unknown", capped.json().at("/findings/0/classification").asText());

            Cli missing = cli(READER, "lifecycle-main", clock);
            assertEquals(1, missing.exit());
            assertEquals("attention", missing.json().path("status").asText());
            assertEquals(1, missing.json().path("missing_terminal").asInt());
            assertEquals(2, missing.json().path("scanned").asInt());
            assertEquals(first.toString(), missing.json().at("/findings/0/first_seen_at").asText());
            assertFalse(missing.stdout().contains("synthetic-actor"));
            assertFalse(missing.stdout().contains("synthetic-payload"));
            assertFalse(missing.stdout().contains("other-revision"));

            store.append(AuditEvent.of("admin.rebuild.completed", "failure", "synthetic-actor",
                Map.of("rebuild_id", ID, "state", "canceled")));
            Cli resolved = cli(READER, "lifecycle-main", clock);
            assertEquals(0, resolved.exit());
            assertEquals("ok", resolved.json().path("status").asText());
            assertEquals(1, resolved.json().path("completed").asInt());
            assertEquals(3, store.list(AuditFilter.all()).size());
        }
        try (Connection c = connect(endpoint(READER)); Statement s = c.createStatement()) {
            assertThrows(SQLException.class, () -> s.execute("DELETE FROM cao_operational_audit_events"));
        }
    }

    @Test
    void cliRejectsBadBoundsAndAbsentOrUnreadableNamespaceWithoutAnOkResult() throws Exception {
        Clock clock = Clock.systemUTC();
        for (String[] invalid : new String[][]{
            {"--after", "-1"}, {"--max-events", "100001"}, {"--grace", "34m59s"},
            {"--grace", "168h1s"}, {"--timeout", "0s"}, {"--timeout", "30m1s"},
            {"--timeout", "2m", "--timeout", "1s"}, {"--timeout", "1second"}, {"--max-events"}
        }) {
            Cli bad = cli(READER, "lifecycle-main", clock, invalid);
            assertEquals(2, bad.exit());
            assertTrue(bad.stdout().isEmpty());
        }
        for (Cli denied : new Cli[]{cli(READER, "not-provisioned", clock),
            cli("cao_no_evidence", "lifecycle-main", clock), cli(null, "lifecycle-main", clock)}) {
            assertEquals(1, denied.exit());
            assertTrue(denied.stdout().isEmpty());
            assertEquals("Could not open the configured read-only audit evidence store.", denied.stderr().strip());
        }
    }

    @Test
    void stalledPostgresReadHonorsDeadlineAndReportsIncomplete() throws Exception {
        // Hold a conflicting lock only after open so the scan, not preflight, times out.
        try (PostgresAuditReader reader = PostgresAuditReader.open(endpoint(READER),
                "lifecycle-other", Duration.ofSeconds(2));
             Connection blocker = connect(postgres.endpoint()); Statement s = blocker.createStatement()) {
            blocker.setAutoCommit(false);
            s.execute("LOCK TABLE cao_operational_audit_events IN ACCESS EXCLUSIVE MODE");
            long start = System.nanoTime();
            var result = RebuildLifecycleScan.scan(reader,
                new RebuildLifecycleScan.Options(0, 10, Duration.ofHours(1)), Instant.now());
            assertTrue(Duration.ofNanos(System.nanoTime() - start).compareTo(Duration.ofSeconds(4)) < 0);
            assertEquals("incomplete", result.status());
            assertEquals(java.util.List.of("read_failed"), result.issues());
            assertFalse(result.tailReached());
            blocker.rollback();
        }
    }

    @Test
    void disappearingNamespaceCannotBeMistakenForEmptyHistory() throws Exception {
        String namespace = "lifecycle-disappearing";
        OperationalBootstrap.provision(postgres.endpoint(), namespace);
        try (PostgresAuditReader reader = PostgresAuditReader.open(endpoint(READER), namespace, Duration.ofSeconds(5));
             Connection owner = connect(postgres.endpoint()); Statement s = owner.createStatement()) {
            s.execute("DELETE FROM cao_operational_namespaces WHERE namespace = 'lifecycle-disappearing'");
            var result = RebuildLifecycleScan.scan(reader,
                new RebuildLifecycleScan.Options(0, 10, Duration.ofHours(1)), Instant.now());
            assertEquals("incomplete", result.status());
            assertEquals(java.util.List.of("read_failed"), result.issues());
            assertFalse(result.historyComplete());
        }
    }

    private record Cli(int exit, String stdout, String stderr) {
        JsonNode json() throws Exception {
            return JSON.readTree(stdout);
        }
    }

    private Cli cli(String role, String namespace, Clock clock, String... args) {
        ByteArrayOutputStream stdout = new ByteArrayOutputStream();
        ByteArrayOutputStream stderr = new ByteArrayOutputStream();
        try (PrintStream out = new PrintStream(stdout, true, StandardCharsets.UTF_8);
             PrintStream err = new PrintStream(stderr, true, StandardCharsets.UTF_8)) {
            int exit = AuditLifecyclesMain.run(args, key -> switch (key) {
                case "CAO_AUDIT_READER_POSTGRES_URL" -> role == null ? null : postgres.url(role, "postgres");
                case "CAO_OPERATIONAL_NAMESPACE" -> namespace;
                default -> throw new AssertionError("unexpected environment lookup");
            }, clock, out, err);
            return new Cli(exit, stdout.toString(StandardCharsets.UTF_8), stderr.toString(StandardCharsets.UTF_8));
        }
    }

    private PostgresEndpoint endpoint(String role) {
        return PostgresEndpoint.parse(postgres.url(role, "postgres"));
    }

    private static Connection connect(PostgresEndpoint endpoint) throws SQLException {
        return DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties());
    }
}
