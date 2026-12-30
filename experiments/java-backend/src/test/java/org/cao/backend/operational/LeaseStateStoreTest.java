package org.cao.backend.operational;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

/**
 * Real-PostgreSQL tests for the lease and state services of
 * {@code specs/server-operational-storage.md}: owner-checked leases on database time, atomic
 * capacity-charged state, namespace isolation and bounded maintenance. The runtime login has the
 * same record privileges as {@code server/postgres/operational-grants.sql}.
 */
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class LeaseStateStoreTest {
    private TestPostgres pg;
    private PostgresEndpoint owner;
    private PostgresEndpoint runtime;

    @BeforeAll
    void startDatabase() throws Exception {
        pg = TestPostgres.start();
        owner = PostgresEndpoint.parse(pg.url(TestPostgres.OWNER, "postgres"));
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("REVOKE CREATE ON SCHEMA public FROM PUBLIC, cao_runtime");
        }
        runtime = PostgresEndpoint.parse(pg.url(TestPostgres.RUNTIME, "postgres"));
        provision("ns-main");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("GRANT SELECT ON cao_operational_namespaces TO cao_runtime");
            s.execute("GRANT UPDATE (protected_bytes, protected_entries) "
                + "ON cao_operational_namespaces TO cao_runtime");
            s.execute("GRANT SELECT, INSERT, UPDATE, DELETE ON cao_operational_records "
                + "TO cao_runtime");
        }
    }

    @AfterAll
    void stopDatabase() throws Exception {
        pg.close();
    }

    private static Connection connect(PostgresEndpoint endpoint) throws SQLException {
        return DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties());
    }

    private void provision(String namespace) {
        OperationalBootstrap.provision(owner, namespace);
    }

    private PostgresOperationalStore store(String namespace) {
        return PostgresOperationalStore.open(runtime, namespace);
    }

    private long[] counters(String namespace) throws SQLException {
        try (Connection c = connect(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT protected_bytes, protected_entries FROM "
                 + "cao_operational_namespaces WHERE namespace = '" + namespace + "'")) {
            r.next();
            return new long[] {r.getLong(1), r.getLong(2)};
        }
    }

    private static byte[] bytes(String value) {
        return value.getBytes(StandardCharsets.UTF_8);
    }

    @Test
    void leaseIsExclusiveAndOwnerChecked() {
        provision("ns-lease");
        PostgresOperationalStore store = store("ns-lease");
        assertTrue(store.tryLock("owned", "one", Duration.ofHours(1)));
        assertFalse(store.tryLock("owned", "two", Duration.ofHours(1)));
        assertFalse(store.renewLock("owned", "wrong", Duration.ofHours(1)));
        store.unlock("owned", "wrong");
        assertTrue(store.lockHeld("owned"));
        assertTrue(store.renewLock("owned", "one", Duration.ofHours(2)));
        store.unlock("owned", "one");
        assertFalse(store.lockHeld("owned"));
        assertTrue(store.tryLock("owned", "two", Duration.ofHours(1)));
    }

    @Test
    void expiredLeaseGrantsNoAuthorityEvenBeforeCleanup() throws Exception {
        provision("ns-expiry");
        PostgresOperationalStore store = store("ns-expiry");
        assertTrue(store.tryLock("job", "old-owner", Duration.ofMillis(200)));
        Thread.sleep(400);
        assertFalse(store.lockHeld("job"));
        assertFalse(store.renewLock("job", "old-owner", Duration.ofHours(1)));
        assertTrue(store.tryLock("job", "new-owner", Duration.ofHours(1)));
        store.unlock("job", "old-owner");
        assertTrue(store.lockHeld("job"));
        assertFalse(store.renewLock("job", "old-owner", Duration.ofHours(1)));
        assertEquals(1, counters("ns-expiry")[1]);
    }

    @Test
    void concurrentAcquisitionHasExactlyOneWinner() throws Exception {
        provision("ns-race");
        PostgresOperationalStore store = store("ns-race");
        ExecutorService pool = Executors.newFixedThreadPool(8);
        try {
            List<Callable<Boolean>> work = new ArrayList<>();
            for (int i = 0; i < 16; i++) {
                String who = "owner-" + i;
                work.add(() -> store.tryLock("contended", who, Duration.ofHours(1)));
            }
            int winners = 0;
            for (Future<Boolean> f : pool.invokeAll(work)) {
                winners += f.get() ? 1 : 0;
            }
            assertEquals(1, winners);
        } finally {
            pool.shutdownNow();
        }
    }

    @Test
    void invalidNamesTtlsAndValuesAreRejectedBeforeAnyChange() throws Exception {
        provision("ns-invalid-ls");
        PostgresOperationalStore store = store("ns-invalid-ls");
        assertThrows(OperationalInputException.class,
            () -> store.tryLock(" ", "o", Duration.ofSeconds(1)));
        assertThrows(OperationalInputException.class,
            () -> store.tryLock("n", "o\0x", Duration.ofSeconds(1)));
        assertThrows(OperationalInputException.class,
            () -> store.tryLock("n", "o", Duration.ofNanos(1)));
        assertThrows(OperationalInputException.class, () -> store.tryLock("n", "o", Duration.ZERO));
        assertThrows(OperationalInputException.class,
            () -> store.renewLock("n", "o", Duration.ofNanos(500)));
        assertThrows(OperationalInputException.class,
            () -> store.setOperationalState("x".repeat(1025), bytes("v")));
        assertThrows(OperationalInputException.class,
            () -> store.setOperationalState("s", new byte[(1 << 20) + 1]));
        assertThrows(NullPointerException.class, () -> store.setOperationalState("s", null));
        assertFalse(store.lockHeld("n"));
        assertEquals(0, counters("ns-invalid-ls")[1]);
    }

    @Test
    void stateRoundTripsSurvivesReopenAndDistinguishesEmptyFromAbsent() throws Exception {
        provision("ns-state");
        PostgresOperationalStore first = store("ns-state");
        assertEquals(Optional.empty(), first.operationalState("checkpoint"));
        first.setOperationalState("checkpoint", bytes("saved"));
        first.setOperationalState("empty", new byte[0]);
        long[] afterFirst = counters("ns-state");
        first.setOperationalState("checkpoint", bytes("replaced-with-a-longer-value"));
        assertEquals(afterFirst[1], counters("ns-state")[1], "replacement must not add an entry");
        assertTrue(counters("ns-state")[0] > afterFirst[0]);
        first.close();

        PostgresOperationalStore reopened = store("ns-state");
        assertArrayEquals(bytes("replaced-with-a-longer-value"),
            reopened.operationalState("checkpoint").orElseThrow());
        assertEquals(0, reopened.operationalState("empty").orElseThrow().length);
        assertThrows(OperationalStoreException.class, () -> first.operationalState("checkpoint"));
    }

    @Test
    void namespacesAndKindsAreIsolated() {
        provision("ns-iso-a");
        provision("ns-iso-b");
        PostgresOperationalStore a = store("ns-iso-a");
        PostgresOperationalStore b = store("ns-iso-b");
        a.setOperationalState("shared", bytes("a"));
        assertTrue(a.tryLock("shared", "one", Duration.ofHours(1)));
        assertEquals(Optional.empty(), b.operationalState("shared"));
        assertFalse(b.lockHeld("shared"));
        assertTrue(b.tryLock("shared", "one", Duration.ofHours(1)));
        assertArrayEquals(bytes("a"), a.operationalState("shared").orElseThrow());
    }

    @Test
    void capacityFailureRollsBackAndKeepsThePreviousValue() throws Exception {
        provision("ns-capacity");
        PostgresOperationalStore store = store("ns-capacity");
        store.setOperationalState("kept", bytes("original"));
        long[] before = counters("ns-capacity");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("UPDATE cao_operational_namespaces SET protected_bytes = "
                + ProtectedRecords.MAX_PROTECTED_BYTES + " - 10 WHERE namespace = 'ns-capacity'");
        }
        assertThrows(OperationalCapacityException.class,
            () -> store.setOperationalState("kept", bytes("a-much-longer-replacement-value")));
        assertThrows(OperationalCapacityException.class,
            () -> store.tryLock("new-lock", "o", Duration.ofHours(1)));
        assertArrayEquals(bytes("original"), store.operationalState("kept").orElseThrow());
        assertFalse(store.lockHeld("new-lock"));
        assertEquals(before[1], counters("ns-capacity")[1]);
        assertEquals(ProtectedRecords.MAX_PROTECTED_BYTES - 10, counters("ns-capacity")[0]);
    }

    @Test
    void maintenanceRemovesOnlyExpiredLeasesAndReleasesTheirCharge() throws Exception {
        provision("ns-maintain");
        PostgresOperationalStore store = store("ns-maintain");
        store.setOperationalState("durable", bytes("keep"));
        assertTrue(store.tryLock("short", "o", Duration.ofMillis(100)));
        assertTrue(store.tryLock("long", "o", Duration.ofHours(1)));
        assertEquals(3, counters("ns-maintain")[1]);
        Thread.sleep(300);
        assertEquals(1, store.maintain());
        assertEquals(0, store.maintain());
        assertEquals(2, counters("ns-maintain")[1]);
        assertTrue(store.lockHeld("long"));
        assertArrayEquals(bytes("keep"), store.operationalState("durable").orElseThrow());
        store.unlock("long", "o");
        store.setOperationalState("durable", new byte[0]);
        assertEquals(1, counters("ns-maintain")[1]);
    }

    @Test
    void javaHonorsRecordsWrittenInTheGoLayout() throws Exception {
        provision("ns-go-layout");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("INSERT INTO cao_operational_records(namespace, kind, name, value, expires_at) "
                + "VALUES ('ns-go-layout', 'lock', 'go-lock', 'go-owner'::bytea, now() + interval '1 hour'), "
                + "('ns-go-layout', 'lock', 'go-expired', 'go-owner'::bytea, now() - interval '1 hour')");
            s.execute("INSERT INTO cao_operational_records(namespace, kind, name, value) "
                + "VALUES ('ns-go-layout', 'state', 'go-state', 'from-go'::bytea)");
            // Go charges 128 + kind + name + value bytes per record to the namespace.
            s.execute("UPDATE cao_operational_namespaces SET protected_entries = 3, protected_bytes = "
                + "(SELECT sum(128 + length(kind) + length(name) + octet_length(value)) "
                + "FROM cao_operational_records WHERE namespace = 'ns-go-layout') "
                + "WHERE namespace = 'ns-go-layout'");
        }
        PostgresOperationalStore store = store("ns-go-layout");
        assertTrue(store.lockHeld("go-lock"));
        assertFalse(store.tryLock("go-lock", "java", Duration.ofHours(1)));
        assertTrue(store.renewLock("go-lock", "go-owner", Duration.ofHours(1)));
        assertFalse(store.lockHeld("go-expired"));
        assertTrue(store.tryLock("go-expired", "java", Duration.ofHours(1)));
        assertArrayEquals(bytes("from-go"), store.operationalState("go-state").orElseThrow());
    }
}
