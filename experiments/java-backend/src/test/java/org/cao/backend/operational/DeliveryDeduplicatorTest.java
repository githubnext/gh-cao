package org.cao.backend.operational;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import org.cao.backend.operational.DeliveryDeduplicator.DeliveryReservation;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

/**
 * Delivery deduplication against a real loopback PostgreSQL with a least-privilege runtime role
 * (grants mirror server/postgres/operational-grants.sql). Semantics follow the Go conformance
 * cases {@code focused-delivery-reservations} and {@code delivery-reservation-outlives-commit}.
 */
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class DeliveryDeduplicatorTest {
    private static final Duration HOUR = Duration.ofHours(1);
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
        OperationalBootstrap.provision(owner, "dedupe");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("GRANT SELECT ON cao_operational_namespaces TO cao_runtime");
            s.execute("GRANT UPDATE (protected_bytes, protected_entries) "
                + "ON cao_operational_namespaces TO cao_runtime");
            s.execute("GRANT SELECT, INSERT, UPDATE, DELETE ON cao_operational_records TO cao_runtime");
            s.execute("GRANT USAGE ON SEQUENCE cao_operational_records_position_seq TO cao_runtime");
        }
    }

    @AfterAll
    void stopDatabase() throws Exception {
        pg.close();
    }

    private static Connection connect(PostgresEndpoint endpoint) throws SQLException {
        return DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties());
    }

    private PostgresOperationalStore store(String namespace) throws SQLException {
        OperationalBootstrap.provision(owner, namespace);
        return PostgresOperationalStore.open(runtime, namespace);
    }

    private long[] accounting(String namespace) throws SQLException {
        try (Connection c = connect(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT protected_bytes, protected_entries FROM "
                 + "cao_operational_namespaces WHERE namespace = '" + namespace + "'")) {
            r.next();
            return new long[] {r.getLong(1), r.getLong(2)};
        }
    }

    @Test
    void reservationLifecycleMatchesGoConformance() throws Exception {
        PostgresOperationalStore store = store("ns-lifecycle");
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d1", HOUR));
        assertEquals(DeliveryReservation.IN_PROGRESS, store.reserveDelivery("d1", HOUR));
        store.releaseDeliveryReservation("d1");
        assertTrue(store.rememberDelivery("d1", HOUR));
        assertFalse(store.rememberDelivery("d1", HOUR));
        assertEquals(DeliveryReservation.ALREADY_COMMITTED, store.reserveDelivery("d1", HOUR));
        store.forgetDelivery("d1");
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d1", HOUR));
    }

    @Test
    void reservationOutlivesCommitAndForget() throws Exception {
        PostgresOperationalStore store = store("ns-outlives");
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d", HOUR));
        assertTrue(store.rememberDelivery("d", HOUR));
        store.forgetDelivery("d");
        assertEquals(DeliveryReservation.IN_PROGRESS, store.reserveDelivery("d", HOUR));
        store.releaseDeliveryReservation("d");
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d", HOUR));
    }

    @Test
    void exactlyOneConcurrentCallerHoldsTheReservation() throws Exception {
        PostgresOperationalStore store = store("ns-race");
        int callers = 16;
        ExecutorService pool = Executors.newFixedThreadPool(8);
        try {
            List<Callable<DeliveryReservation>> work = new ArrayList<>();
            for (int i = 0; i < callers; i++) {
                work.add(() -> store.reserveDelivery("same", HOUR));
            }
            int reserved = 0;
            int inProgress = 0;
            for (Future<DeliveryReservation> f : pool.invokeAll(work)) {
                switch (f.get()) {
                    case RESERVED -> reserved++;
                    case IN_PROGRESS -> inProgress++;
                    default -> throw new AssertionError("unexpected committed result");
                }
            }
            assertEquals(1, reserved);
            assertEquals(callers - 1, inProgress);
        } finally {
            pool.shutdownNow();
        }
        assertEquals(1, accounting("ns-race")[1]);
    }

    @Test
    void expiredMarkersAndReservationsNeverBlockAndMaintenanceReleasesAccounting() throws Exception {
        PostgresOperationalStore store = store("ns-expiry");
        assertTrue(store.rememberDelivery("m", Duration.ofMillis(150)));
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("r", Duration.ofMillis(150)));
        assertEquals(DeliveryReservation.ALREADY_COMMITTED,
            store.reserveDelivery("m", Duration.ofMillis(150)));
        long[] held = accounting("ns-expiry");
        assertEquals(2, held[1]);
        assertTrue(held[0] > 0);
        Thread.sleep(400);
        // Expired state is invisible before maintenance runs.
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("r", HOUR));
        assertTrue(store.rememberDelivery("m", HOUR));
        store.forgetDelivery("m");
        store.releaseDeliveryReservation("r");
        assertEquals(0, accounting("ns-expiry")[1]);

        assertTrue(store.rememberDelivery("gone", Duration.ofMillis(100)));
        Thread.sleep(300);
        assertEquals(1, store.maintainProtectedRecords());
        assertEquals(0, store.maintainProtectedRecords());
        long[] after = accounting("ns-expiry");
        assertEquals(0, after[0]);
        assertEquals(0, after[1]);
    }

    @Test
    void maintenanceNeverRemovesExpiredSessionCredentialOwners() throws Exception {
        PostgresOperationalStore store = store("ns-session");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("INSERT INTO cao_operational_records(namespace, kind, name, value, expires_at) "
                + "VALUES ('ns-session', 'session', 's1', 'x', now() - interval '1 hour'), "
                + "('ns-session', 'session-reserve', 's1', 'x', now() - interval '1 hour')");
        }
        assertEquals(0, store.maintainProtectedRecords());
        try (Connection c = connect(owner); Statement s = c.createStatement();
             ResultSet r = s.executeQuery("SELECT count(*) FROM cao_operational_records "
                 + "WHERE namespace = 'ns-session'")) {
            r.next();
            assertEquals(2, r.getInt(1));
        }
    }

    @Test
    void capacityFailureRollsBackAndDoesNotConsumeTheDelivery() throws Exception {
        PostgresOperationalStore store = store("ns-capacity");
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("UPDATE cao_operational_namespaces SET protected_entries = "
                + ProtectedRecords.MAX_PROTECTED_ENTRIES + " WHERE namespace = 'ns-capacity'");
        }
        assertThrows(OperationalCapacityException.class, () -> store.reserveDelivery("d", HOUR));
        assertThrows(OperationalCapacityException.class, () -> store.rememberDelivery("d", HOUR));
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("UPDATE cao_operational_namespaces SET protected_entries = 0, protected_bytes = "
                + (ProtectedRecords.MAX_PROTECTED_BYTES - 1) + " WHERE namespace = 'ns-capacity'");
        }
        assertThrows(OperationalCapacityException.class, () -> store.reserveDelivery("d", HOUR));
        try (Connection c = connect(owner); Statement s = c.createStatement()) {
            s.execute("UPDATE cao_operational_namespaces SET protected_bytes = 0 "
                + "WHERE namespace = 'ns-capacity'");
        }
        // The rejected attempts left no record behind, so the delivery is still fresh.
        assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d", HOUR));
        assertTrue(store.rememberDelivery("d", HOUR));
    }

    @Test
    void invalidNamesAndTtlsAreRejectedBeforeStorage() throws Exception {
        PostgresOperationalStore store = store("ns-invalid-dedupe");
        for (String bad : new String[] {"", "  ", "a\0b", "x".repeat(1025), "\ud800"}) {
            assertThrows(OperationalInputException.class, () -> store.reserveDelivery(bad, HOUR));
            assertThrows(OperationalInputException.class, () -> store.rememberDelivery(bad, HOUR));
            assertThrows(OperationalInputException.class, () -> store.forgetDelivery(bad));
            assertThrows(OperationalInputException.class,
                () -> store.releaseDeliveryReservation(bad));
        }
        assertThrows(OperationalInputException.class,
            () -> store.reserveDelivery("d", Duration.ofNanos(999_999)));
        assertThrows(OperationalInputException.class, () -> store.rememberDelivery("d", null));
        assertThrows(OperationalInputException.class,
            () -> store.rememberDelivery("d", Duration.ofDays(40_000)));
        assertEquals(0, accounting("ns-invalid-dedupe")[1]);
    }

    @Test
    void namespacesAreIsolated() throws Exception {
        PostgresOperationalStore a = store("ns-iso-a");
        PostgresOperationalStore b = store("ns-iso-b");
        assertTrue(a.rememberDelivery("shared", HOUR));
        assertEquals(DeliveryReservation.RESERVED, b.reserveDelivery("shared", HOUR));
        assertEquals(DeliveryReservation.ALREADY_COMMITTED, a.reserveDelivery("shared", HOUR));
    }

    @Test
    void runtimeRoleCannotRewriteAccountingIdentityOrDropRecordsTable() throws Exception {
        PostgresOperationalStore store = store("ns-privilege");
        assertTrue(store.rememberDelivery("d", HOUR));
        try (Connection c = connect(runtime); Statement s = c.createStatement()) {
            assertThrows(SQLException.class, () -> s.execute("DROP TABLE cao_operational_records"));
            assertThrows(SQLException.class, () -> s.execute("TRUNCATE cao_operational_records"));
            assertThrows(SQLException.class,
                () -> s.execute("UPDATE cao_operational_namespaces SET config = ''::bytea"));
        }
    }

    @Test
    void unavailableDatabaseFailsExplicitly() throws Exception {
        TestPostgres own = TestPostgres.start();
        try {
            PostgresEndpoint admin = PostgresEndpoint.parse(own.url(TestPostgres.OWNER, "postgres"));
            OperationalBootstrap.provision(admin, "ns-down");
            PostgresOperationalStore store = PostgresOperationalStore.open(admin, "ns-down");
            assertEquals(DeliveryReservation.RESERVED, store.reserveDelivery("d", HOUR));
            own.stopServer();
            OperationalStoreException e = assertThrows(OperationalStoreException.class,
                () -> store.reserveDelivery("d2", HOUR));
            assertFalse(e.getMessage().contains("127.0.0.1"));
            assertThrows(OperationalStoreException.class, () -> store.rememberDelivery("d2", HOUR));
        } finally {
            own.close();
        }
    }
}
