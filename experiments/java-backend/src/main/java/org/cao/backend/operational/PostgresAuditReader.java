package org.cao.backend.operational;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Duration;
import java.time.Instant;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.List;
import java.util.Properties;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

/** Evidence-only adapter. No runtime store, namespace bootstrap, locks, or writes. */
final class PostgresAuditReader implements RebuildLifecycleScan.Reader, AutoCloseable {
    private static final ObjectMapper JSON = new ObjectMapper()
        .enable(DeserializationFeature.FAIL_ON_READING_DUP_TREE_KEY)
        .enable(DeserializationFeature.FAIL_ON_TRAILING_TOKENS);

    private final PostgresEndpoint endpoint;
    private final String namespace;
    private final long deadline;
    private final ExecutorService reads = Executors.newSingleThreadExecutor(job ->
        Thread.ofPlatform().daemon().name("audit-evidence-read").unstarted(job));

    private PostgresAuditReader(PostgresEndpoint endpoint, String namespace, Duration timeout) {
        this.endpoint = endpoint;
        this.namespace = PostgresOperationalStore.requireNamespace(namespace);
        deadline = System.nanoTime() + timeout.toNanos();
    }

    static PostgresAuditReader open(PostgresEndpoint endpoint, String namespace, Duration timeout) {
        PostgresAuditReader reader = new PostgresAuditReader(endpoint, namespace, timeout);
        boolean opened = false;
        try {
            // Validate provisioning and read grants without consuming any audit rows.
            reader.read(c -> reader.list(c, 0, 0));
            opened = true;
            return reader;
        } finally {
            if (!opened) {
                reader.close();
            }
        }
    }

    @Override
    public List<RebuildLifecycleScan.Observation> list(long after, int limit) {
        if (after < 0 || limit < 1 || limit > AuditFilter.MAX_LIMIT) {
            throw new IllegalArgumentException("invalid audit page bounds");
        }
        return read(c -> list(c, after, limit));
    }

    private List<RebuildLifecycleScan.Observation> list(Connection c, long after, int limit)
        throws SQLException {
        // A null page row means an observed tail; no rows means the namespace was not found.
        try (PreparedStatement s = prepare(c, "SELECT page.sequence, page.record "
            + "FROM cao_operational_namespaces AS ns LEFT JOIN LATERAL ("
            + "SELECT sequence, CASE WHEN octet_length(record) <= ? THEN record END AS record "
            + "FROM cao_operational_audit_events WHERE namespace = ns.namespace AND sequence > ? "
            + "ORDER BY sequence LIMIT ?) AS page ON TRUE WHERE ns.namespace = ? AND ns.version = 2 "
            + "ORDER BY page.sequence")) {
            s.setInt(1, AuditRules.MAX_RECORD_BYTES);
            s.setLong(2, after);
            s.setInt(3, limit);
            s.setString(4, namespace);
            List<RebuildLifecycleScan.Observation> page = new ArrayList<>();
            try (ResultSet r = s.executeQuery()) {
                if (!r.next()) {
                    throw new OperationalStoreException("audit namespace not provisioned at version 2");
                }
                do {
                    remainingNanos();
                    long sequence = r.getLong(1);
                    if (!r.wasNull()) {
                        page.add(project(sequence, r.getString(2)));
                    }
                } while (r.next());
            }
            return page;
        }
    }

    private static RebuildLifecycleScan.Observation project(long sequence, String record) {
        try {
            JsonNode row = record == null ? null : JSON.readTree(record);
            if (row == null || !row.path("sequence").isIntegralNumber()
                || !row.path("sequence").canConvertToLong() || row.path("sequence").longValue() != sequence
                || row.path("event").textValue() == null || row.path("event").textValue().isBlank()) {
                throw new OperationalStoreException("invalid stored audit record");
            }
            JsonNode attributes = row.path("attributes");
            return new RebuildLifecycleScan.Observation(sequence, timestamp(row.path("occurred_at")),
                row.path("event").textValue(), row.path("outcome").textValue(),
                attributes.path("rebuild_id").textValue(), attributes.path("state").textValue(),
                attributes.path("revision").textValue(), attributes.path("data_revision").textValue());
        } catch (JsonProcessingException e) {
            throw new OperationalStoreException("invalid stored audit record");
        }
    }

    private static Instant timestamp(JsonNode field) {
        String text = field.textValue();
        try {
            return text == null ? null : Instant.parse(text);
        } catch (DateTimeParseException e) {
            return null;
        }
    }

    @FunctionalInterface
    private interface Query<T> {
        T run(Connection connection) throws SQLException;
    }

    private <T> T read(Query<T> query) {
        long remaining = remainingNanos();
        // A shared monotonic deadline bounds the caller even if connection setup or JDBC I/O stalls.
        Future<T> work = reads.submit(() -> {
            Properties props = endpoint.connectionProperties();
            int seconds = timeoutSeconds();
            props.setProperty("connectTimeout", Integer.toString(Math.min(seconds, 5)));
            props.setProperty("socketTimeout", Integer.toString(Math.min(seconds, 30)));
            props.setProperty("cancelSignalTimeout", "1");
            props.setProperty("readOnly", "true");
            props.setProperty("readOnlyMode", "always");
            try (Connection c = DriverManager.getConnection(endpoint.jdbcUrl(), props)) {
                return query.run(c);
            }
        });
        try {
            return work.get(remaining, TimeUnit.NANOSECONDS);
        } catch (InterruptedException e) {
            work.cancel(true);
            Thread.currentThread().interrupt();
            throw new OperationalStoreException("audit read canceled");
        } catch (TimeoutException e) {
            work.cancel(true);
            throw new OperationalStoreException("audit read deadline elapsed");
        } catch (ExecutionException e) {
            throw new OperationalStoreException("audit evidence unavailable");
        }
    }

    private PreparedStatement prepare(Connection c, String sql) throws SQLException {
        int seconds = timeoutSeconds();
        PreparedStatement statement = c.prepareStatement(sql);
        statement.setQueryTimeout(seconds);
        return statement;
    }

    private int timeoutSeconds() {
        return Math.toIntExact(Duration.ofNanos(remainingNanos()).plusNanos(999_999_999).toSeconds());
    }

    private long remainingNanos() {
        long remaining = deadline - System.nanoTime();
        if (remaining <= 0 || Thread.currentThread().isInterrupted()) {
            throw new OperationalStoreException("audit read deadline elapsed or canceled");
        }
        return remaining;
    }

    @Override
    public void close() {
        reads.shutdownNow();
    }
}
