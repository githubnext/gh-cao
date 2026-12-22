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
import org.cao.backend.ratelimit.LimitResult;
import org.cao.backend.ratelimit.LimiterCancelledException;
import org.cao.backend.ratelimit.LimiterInputException;
import org.cao.backend.ratelimit.LimiterUnavailableException;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

/**
 * Real PostgreSQL token buckets (specs/server-rate-limiting.md §3, §6.1): atomic concurrent charges,
 * database-clock refill, invalid input leaving buckets unchanged, runtime-role privileges and
 * fail-closed outage behavior.
 */
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class PostgresRequestLimiterTest {
    private static final Duration DEADLINE = Duration.ofSeconds(2);
    private static final Duration MINUTE = Duration.ofMinutes(1);

    private TestPostgres pg;
    private PostgresEndpoint owner;
    private PostgresEndpoint runtime;

    @BeforeAll
    void startDatabase() throws Exception {
        pg = TestPostgres.start();
        owner = pg.endpoint();
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE");
            s.execute("REVOKE CREATE ON SCHEMA public FROM PUBLIC, cao_runtime");
        }
        runtime = PostgresEndpoint.parse(pg.url(TestPostgres.RUNTIME, "postgres"));
        OperationalBootstrap.provision(owner, "ns-a");
        OperationalBootstrap.provision(owner, "ns-b");
        // Mirrors the records and namespace grants in server/postgres/operational-grants.sql.
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement()) {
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

    private PostgresRequestLimiter limiter(String namespace) {
        return PostgresRequestLimiter.open(PostgresOperationalStore.open(runtime, namespace));
    }

    private long count(String sql) throws SQLException {
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement(); ResultSet r = s.executeQuery(sql)) {
            r.next();
            return r.getLong(1);
        }
    }

    @Test
    void capacityIsExhaustedThenDeniedWithRetryAndResetAndHeadersFieldsConsistent() {
        PostgresRequestLimiter l = limiter("ns-a");
        for (int i = 0; i < 3; i++) {
            LimitResult r = l.take("exhaust", 3, MINUTE, 1, DEADLINE);
            assertTrue(r.allowed(), "request " + i);
            assertEquals(2 - i, r.remaining());
        }
        LimitResult denied = l.take("exhaust", 3, MINUTE, 1, DEADLINE);
        assertFalse(denied.allowed());
        assertEquals(0, denied.remaining());
        assertTrue(denied.retryAfter().compareTo(Duration.ZERO) > 0);
        assertTrue(denied.retryAfter().compareTo(Duration.ofSeconds(20)) <= 0);
        assertTrue(denied.resetAfter().compareTo(Duration.ofSeconds(50)) > 0);
    }

    @Test
    void concurrentChargesNeverExceedCapacity() throws Exception {
        PostgresRequestLimiter l = limiter("ns-a");
        int capacity = 10;
        int attempts = 24;
        // A long window keeps refill below one token during the test.
        Duration window = Duration.ofDays(1);
        List<Callable<Boolean>> work = new ArrayList<>();
        for (int i = 0; i < attempts; i++) {
            work.add(() -> l.take("race", capacity, window, 1, Duration.ofSeconds(5)).allowed());
        }
        int allowed = 0;
        try (ExecutorService pool = Executors.newFixedThreadPool(8)) {
            for (Future<Boolean> f : pool.invokeAll(work)) {
                if (f.get()) {
                    allowed++;
                }
            }
        }
        assertEquals(capacity, allowed);
    }

    @Test
    void refillUsesTheDatabaseClockAndKeepsFractionsAcrossDenials() throws Exception {
        PostgresRequestLimiter l = limiter("ns-a");
        Duration window = Duration.ofMillis(400);
        assertTrue(l.take("refill", 2, window, 2, DEADLINE).allowed());
        assertFalse(l.take("refill", 2, window, 1, DEADLINE).allowed());
        Thread.sleep(450);
        LimitResult after = l.take("refill", 2, window, 1, DEADLINE);
        assertTrue(after.allowed());
        assertEquals(1, after.remaining());
    }

    @Test
    void deniedMultiTokenChargeDrainsTheBucket() {
        PostgresRequestLimiter l = limiter("ns-a");
        Duration window = Duration.ofDays(1);
        assertTrue(l.take("drain", 10, window, 3, DEADLINE).allowed());
        LimitResult denied = l.take("drain", 10, window, 9, DEADLINE);
        assertFalse(denied.allowed());
        assertEquals(0, denied.remaining());
        assertFalse(l.take("drain", 10, window, 1, DEADLINE).allowed());
    }

    @Test
    void invalidArgumentsAreRejectedAndLeaveExistingBucketsUnchanged() throws Exception {
        PostgresRequestLimiter l = limiter("ns-a");
        assertTrue(l.take("stable", 5, MINUTE, 1, DEADLINE).allowed());
        long before = count("SELECT count(*) FROM cao_operational_records WHERE name = 'stable'");
        assertThrows(LimiterInputException.class, () -> l.take("stable", 0, MINUTE, 1, DEADLINE));
        assertThrows(LimiterInputException.class, () -> l.take("stable", 5, MINUTE, 6, DEADLINE));
        assertThrows(LimiterInputException.class,
            () -> l.take("stable", 5, Duration.ofNanos(1), 1, DEADLINE));
        assertThrows(LimiterInputException.class, () -> l.take(" ", 5, MINUTE, 1, DEADLINE));
        assertThrows(LimiterInputException.class, () -> l.take("a\0", 5, MINUTE, 1, DEADLINE));
        assertThrows(LimiterInputException.class,
            () -> l.take("stable", 5, MINUTE, 1, Duration.ZERO));
        assertEquals(before,
            count("SELECT count(*) FROM cao_operational_records WHERE name = 'stable'"));
        assertEquals(3, l.take("stable", 5, MINUTE, 1, DEADLINE).remaining());
        assertEquals(0, count("SELECT count(*) FROM cao_operational_records WHERE name = ' '"));
    }

    @Test
    void namespacesAreIsolatedAndStateUsesTheGoRecordLayoutWithAccounting() throws Exception {
        PostgresRequestLimiter a = limiter("ns-a");
        PostgresRequestLimiter b = limiter("ns-b");
        assertTrue(a.take("iso", 1, Duration.ofDays(1), 1, DEADLINE).allowed());
        assertFalse(a.take("iso", 1, Duration.ofDays(1), 1, DEADLINE).allowed());
        assertTrue(b.take("iso", 1, Duration.ofDays(1), 1, DEADLINE).allowed());
        assertEquals(1, count("SELECT count(*) FROM cao_operational_records WHERE namespace = 'ns-b' "
            + "AND kind = 'limiter' AND name = 'iso' AND field = '' AND expires_at IS NOT NULL "
            + "AND convert_from(value, 'UTF8')::jsonb ? 'Tokens'"));
        assertEquals(count("SELECT count(*) FROM cao_operational_records WHERE namespace = 'ns-b'"),
            count("SELECT protected_entries FROM cao_operational_namespaces WHERE namespace = 'ns-b'"));
        assertEquals(count("SELECT sum(128 + 7 + octet_length(name) + octet_length(value)) "
            + "FROM cao_operational_records WHERE namespace = 'ns-b'"),
            count("SELECT protected_bytes FROM cao_operational_namespaces WHERE namespace = 'ns-b'"));
    }

    @Test
    void expiredBucketsStartFullAndActiveBucketsPersistTwoPeriods() throws Exception {
        PostgresRequestLimiter l = limiter("ns-a");
        Duration window = Duration.ofMillis(100);
        assertTrue(l.take("expiry", 1, window, 1, DEADLINE).allowed());
        long remainingMillis = count("SELECT (extract(epoch FROM (expires_at - clock_timestamp())) "
            + "* 1000)::bigint FROM cao_operational_records WHERE name = 'expiry'");
        assertTrue(remainingMillis > 0 && remainingMillis <= 200, "expiry " + remainingMillis);
        Thread.sleep(250);
        assertTrue(l.take("expiry", 1, window, 1, DEADLINE).allowed());
    }

    @Test
    void runtimeWithoutRecordGrantsFailsClosedAtOpen() throws Exception {
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement()) {
            s.execute("CREATE ROLE cao_limited LOGIN NOSUPERUSER");
            s.execute("GRANT SELECT ON cao_operational_namespaces TO cao_limited");
            s.execute("GRANT UPDATE (protected_bytes) ON cao_operational_namespaces TO cao_limited");
        }
        PostgresEndpoint limited = PostgresEndpoint.parse(pg.url("cao_limited", "postgres"));
        assertThrows(OperationalStoreException.class,
            () -> PostgresRequestLimiter.open(PostgresOperationalStore.open(limited, "ns-a")));
    }

    @Test
    void interruptedCallerIsCancelledNotAnOutage() {
        PostgresRequestLimiter l = limiter("ns-a");
        Thread.currentThread().interrupt();
        try {
            assertThrows(LimiterCancelledException.class,
                () -> l.take("cancel", 5, MINUTE, 1, DEADLINE));
        } finally {
            Thread.interrupted();
        }
        assertEquals(0, countQuietly("cancel"));
    }

    private long countQuietly(String name) {
        try {
            return count("SELECT count(*) FROM cao_operational_records WHERE name = '" + name + "'");
        } catch (SQLException e) {
            throw new IllegalStateException(e);
        }
    }

    @Test
    void storageOutageFailsClosedWithoutBackendDetails() throws Exception {
        try (TestPostgres other = TestPostgres.start()) {
            OperationalBootstrap.provision(other.endpoint(), "ns-out");
            PostgresRequestLimiter l = PostgresRequestLimiter.open(
                PostgresOperationalStore.open(other.endpoint(), "ns-out"));
            assertTrue(l.take("out", 5, MINUTE, 1, DEADLINE).allowed());
            other.stop();
            LimiterUnavailableException e = assertThrows(LimiterUnavailableException.class,
                () -> l.take("out", 5, MINUTE, 1, DEADLINE));
            assertFalse(e.getMessage().contains("127.0.0.1"));
        }
    }
}
