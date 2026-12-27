package org.cao.backend.canonical;

import java.math.BigDecimal;
import java.sql.Array;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.function.BooleanSupplier;
import org.cao.backend.operational.PostgresEndpoint;

/**
 * PostgreSQL canonical store for the {@code campaigns}, {@code repositories}, {@code workflows} and
 * {@code runs} collections. It owns only {@code cao_canonical_state} and the {@code canonical_*} tables,
 * separate from operational state, and opens pre-provisioned storage: {@link #open} never runs DDL.
 *
 * <p>{@link #ingest} replaces the namespace atomically under a row lock on its state row (INV-007,
 * INV-009, section 36): rows, relationships and the revision commit together or not at all, so a failed,
 * cancelled or invalid ingestion leaves the previous complete dataset current. Re-ingesting the same
 * data revision is a no-op.
 */
public final class CanonicalStore implements AutoCloseable {
    static final int TIMEOUT_SECONDS = 30;
    private static final int BATCH_ROWS = 500;

    private final PostgresEndpoint endpoint;
    private final String namespace;
    private volatile boolean closed;

    private CanonicalStore(PostgresEndpoint endpoint, String namespace) {
        this.endpoint = endpoint;
        this.namespace = namespace;
    }

    static String requireNamespace(String namespace) {
        if (namespace == null || namespace.isBlank() || namespace.length() > 1024
            || namespace.indexOf('\0') >= 0) {
            throw new CanonicalStoreException("empty, oversized, or NUL-containing namespace");
        }
        return namespace;
    }

    /** Opens an existing namespace; an unprovisioned namespace or a different schema digest fails. */
    public static CanonicalStore open(PostgresEndpoint endpoint, String namespace) {
        CanonicalStore store = new CanonicalStore(endpoint, requireNamespace(namespace));
        store.state();
        return store;
    }

    public String namespace() {
        return namespace;
    }

    /** Reads the published state in one statement; also the liveness and provisioning probe. */
    public CanonicalState state() {
        return connect(c -> {
            try (PreparedStatement s = c.prepareStatement("SELECT schema_digest, revision, data_revision, "
                + "evaluated_at FROM cao_canonical_state WHERE namespace = ?")) {
                s.setString(1, namespace);
                s.setQueryTimeout(TIMEOUT_SECONDS);
                try (ResultSet r = s.executeQuery()) {
                    if (!r.next()) {
                        throw new CanonicalStoreException("canonical namespace is not provisioned");
                    }
                    if (!CanonicalContract.get().digest().equals(r.getString(1))) {
                        throw new CanonicalStoreException(
                            "canonical namespace was provisioned for a different schema");
                    }
                    long revision = r.getLong(2);
                    OffsetDateTime at = r.getObject(4, OffsetDateTime.class);
                    return new CanonicalState(revision > 0, revision, r.getString(3),
                        Optional.ofNullable(at).map(OffsetDateTime::toInstant));
                }
            }
        });
    }

    /** Row counts for the published dataset, read in one repeatable-read snapshot. */
    public Map<String, Long> counts() {
        return connect(c -> {
            c.setAutoCommit(false);
            c.setReadOnly(true);
            c.setTransactionIsolation(Connection.TRANSACTION_REPEATABLE_READ);
            Map<String, Long> counts = new HashMap<>();
            for (CanonicalContract.Collection collection : CanonicalContract.get().collections()) {
                try (PreparedStatement s = c.prepareStatement("SELECT count(*) FROM "
                    + collection.table() + " WHERE namespace = ?")) {
                    s.setString(1, namespace);
                    s.setQueryTimeout(TIMEOUT_SECONDS);
                    try (ResultSet r = s.executeQuery()) {
                        r.next();
                        counts.put(collection.name(), r.getLong(1));
                    }
                }
            }
            c.rollback();
            return counts;
        });
    }

    /**
     * Verifies every shard hash, then replaces the namespace in one transaction. Any failure rolls back
     * and rethrows; {@link SnapshotException} marks bad evidence, {@link CanonicalStoreException} marks
     * an unavailable or misconfigured store. {@code cancelled} is polled between records.
     */
    public IngestResult ingest(SnapshotManifest manifest, BooleanSupplier cancelled) {
        manifest.verifyShards();
        String dataRevision = manifest.dataRevision();
        return connect(c -> {
            c.setAutoCommit(false);
            try {
                IngestResult result = replace(c, manifest, dataRevision, cancelled);
                c.commit();
                return result;
            } catch (SQLException | RuntimeException e) {
                c.rollback();
                throw e;
            }
        });
    }

    private IngestResult replace(Connection c, SnapshotManifest manifest, String dataRevision,
        BooleanSupplier cancelled) throws SQLException {
        bound(c);
        long revision;
        try (PreparedStatement lock = c.prepareStatement("SELECT schema_digest, revision, data_revision, "
            + "evaluated_at FROM cao_canonical_state WHERE namespace = ? FOR UPDATE")) {
            lock.setString(1, namespace);
            lock.setQueryTimeout(TIMEOUT_SECONDS);
            try (ResultSet r = lock.executeQuery()) {
                if (!r.next()) {
                    throw new CanonicalStoreException("canonical namespace is not provisioned");
                }
                if (!CanonicalContract.get().digest().equals(r.getString(1))) {
                    throw new CanonicalStoreException(
                        "canonical namespace was provisioned for a different schema");
                }
                revision = r.getLong(2);
                if (revision > 0 && dataRevision.equals(r.getString(3))) {
                    OffsetDateTime at = r.getObject(4, OffsetDateTime.class);
                    return new IngestResult(false, new CanonicalState(true, revision, dataRevision,
                        Optional.ofNullable(at).map(OffsetDateTime::toInstant)), counts(c));
                }
            }
        }
        List<CanonicalContract.Collection> collections = CanonicalContract.get().collections();
        for (int i = collections.size() - 1; i >= 0; i--) {
            try (PreparedStatement delete = c.prepareStatement("DELETE FROM "
                + collections.get(i).table() + " WHERE namespace = ?")) {
                delete.setString(1, namespace);
                delete.setQueryTimeout(TIMEOUT_SECONDS);
                delete.executeUpdate();
            }
        }
        Map<String, PreparedStatement> inserts = new HashMap<>();
        Map<String, Integer> pending = new HashMap<>();
        SnapshotReader.Summary summary;
        try {
            for (CanonicalContract.Collection collection : collections) {
                inserts.put(collection.name(), c.prepareStatement(insertSql(collection)));
                pending.put(collection.name(), 0);
            }
            summary = SnapshotReader.read(manifest, row -> {
                try {
                    PreparedStatement insert = inserts.get(row.collection());
                    bind(c, insert, CanonicalContract.get().collection(row.collection()).orElseThrow(), row);
                    insert.addBatch();
                    int count = pending.merge(row.collection(), 1, Integer::sum);
                    if (count >= BATCH_ROWS) {
                        insert.executeBatch();
                        pending.put(row.collection(), 0);
                    }
                } catch (SQLException e) {
                    throw new SqlFailure(e);
                }
            }, cancelled);
            for (CanonicalContract.Collection collection : collections) {
                inserts.get(collection.name()).executeBatch();
            }
        } catch (SqlFailure f) {
            throw translate(f.getCause() instanceof SQLException e ? e : new SQLException(f));
        } catch (SQLException e) {
            throw translate(e);
        } finally {
            for (PreparedStatement insert : inserts.values()) {
                insert.close();
            }
        }
        try (Statement s = c.createStatement()) {
            s.execute("SET CONSTRAINTS ALL IMMEDIATE");
        } catch (SQLException e) {
            throw translate(e);
        }
        requireConsistentRepositories(c);
        try (PreparedStatement update = c.prepareStatement("UPDATE cao_canonical_state SET revision = "
            + "revision + 1, data_revision = ?, evaluated_at = ? WHERE namespace = ? RETURNING revision")) {
            update.setString(1, dataRevision);
            update.setObject(2, summary.evidenceClock() == null ? null
                : OffsetDateTime.ofInstant(summary.evidenceClock(), ZoneOffset.UTC));
            update.setString(3, namespace);
            update.setQueryTimeout(TIMEOUT_SECONDS);
            try (ResultSet r = update.executeQuery()) {
                r.next();
                long published = r.getLong(1);
                return new IngestResult(true, new CanonicalState(true, published, dataRevision,
                    Optional.ofNullable(summary.evidenceClock())), summary.counts());
            }
        }
    }

    /** A run must belong to the repository of its workflow (section 36.4; Go parent consistency check). */
    private void requireConsistentRepositories(Connection c) throws SQLException {
        try (PreparedStatement s = c.prepareStatement("SELECT 1 FROM canonical_runs r JOIN "
            + "canonical_workflows w ON w.namespace = r.namespace AND w.id = r.workflow_id "
            + "WHERE r.namespace = ? AND r.repository_id <> w.repository_id LIMIT 1")) {
            s.setString(1, namespace);
            s.setQueryTimeout(TIMEOUT_SECONDS);
            try (ResultSet r = s.executeQuery()) {
                if (r.next()) {
                    throw new SnapshotException(
                        "a run references a workflow that belongs to a different repository");
                }
            }
        }
    }

    private Map<String, Long> counts(Connection c) throws SQLException {
        Map<String, Long> counts = new HashMap<>();
        for (CanonicalContract.Collection collection : CanonicalContract.get().collections()) {
            try (PreparedStatement s = c.prepareStatement("SELECT count(*) FROM " + collection.table()
                + " WHERE namespace = ?")) {
                s.setString(1, namespace);
                try (ResultSet r = s.executeQuery()) {
                    r.next();
                    counts.put(collection.name(), r.getLong(1));
                }
            }
        }
        return counts;
    }

    private static String insertSql(CanonicalContract.Collection collection) {
        StringBuilder names = new StringBuilder("namespace, ordinal, present_fields");
        StringBuilder marks = new StringBuilder("?, ?, ?");
        for (CanonicalContract.Column column : collection.columns()) {
            names.append(", ").append(column.name());
            marks.append(", ?");
        }
        return "INSERT INTO " + collection.table() + " (" + names + ") VALUES (" + marks + ")";
    }

    private void bind(Connection c, PreparedStatement insert, CanonicalContract.Collection collection,
        CanonicalRow row) throws SQLException {
        insert.setString(1, namespace);
        insert.setLong(2, row.ordinal());
        Array present = c.createArrayOf("text", row.present().stream().sorted().toArray());
        insert.setArray(3, present);
        int index = 4;
        for (CanonicalContract.Column column : collection.columns()) {
            Object value = value(row, column);
            switch (column.kind()) {
                case STRING -> insert.setString(index, (String) value);
                case TIMESTAMP -> insert.setObject(index, value == null ? null
                    : OffsetDateTime.ofInstant((Instant) value, ZoneOffset.UTC));
                case BOOLEAN -> insert.setObject(index, value);
                case BIGINT -> insert.setObject(index, value);
                case NUMERIC -> insert.setBigDecimal(index, (BigDecimal) value);
                default -> throw new IllegalStateException("unhandled column kind " + column.kind());
            }
            index++;
        }
    }

    /** Flattened link columns: the object marker is true only for a link object, members come from it. */
    private static Object value(CanonicalRow row, CanonicalContract.Column column) {
        int dot = column.path().indexOf('.');
        if (dot < 0 && !column.name().endsWith("_object")) {
            return row.values().get(column.path());
        }
        String field = dot < 0 ? column.path() : column.path().substring(0, dot);
        if (!(row.values().get(field) instanceof CanonicalRow.Link link)) {
            return null;
        }
        if (dot < 0) {
            return Boolean.TRUE;
        }
        return switch (column.path().substring(dot + 1)) {
            case "relation" -> link.relation();
            case "href" -> link.href();
            default -> link.label();
        };
    }

    private static void bound(Connection c) throws SQLException {
        try (PreparedStatement s = c.prepareStatement(
            "SELECT set_config('lock_timeout', ?, true), set_config('statement_timeout', ?, true)")) {
            String millis = Integer.toString(TIMEOUT_SECONDS * 1000);
            s.setString(1, millis);
            s.setString(2, millis);
            s.execute();
        }
    }

    /** Bad evidence (duplicate identity, missing parent) is not a store outage; never leaks driver text. */
    private static RuntimeException translate(SQLException e) {
        String state = e.getSQLState() == null ? "unknown" : e.getSQLState();
        return switch (state) {
            case "23505" -> new SnapshotException("duplicate canonical identity in the snapshot");
            case "23503" -> new SnapshotException(
                "a canonical record references a parent that does not exist");
            case "23514", "23502", "22021", "22P05" -> new SnapshotException(
                "a canonical record violates its storage constraints");
            default -> new CanonicalStoreException("canonical store unavailable (SQLSTATE " + state + ")");
        };
    }

    @FunctionalInterface
    private interface Work<T> {
        T run(Connection connection) throws SQLException;
    }

    /** Carries a statement failure out of the streaming callback without a checked exception. */
    private static final class SqlFailure extends RuntimeException {
        private static final long serialVersionUID = 1L;

        SqlFailure(SQLException cause) {
            super(cause);
        }
    }

    private <T> T connect(Work<T> work) {
        if (closed) {
            throw new CanonicalStoreException("canonical store is closed");
        }
        try (Connection c = DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties())) {
            return work.run(c);
        } catch (SQLException e) {
            throw translate(e);
        }
    }

    @Override
    public void close() {
        closed = true;
    }
}
