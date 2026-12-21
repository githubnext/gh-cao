package org.cao.backend.canonical;

import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.sql.Types;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.atomic.AtomicReference;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.PostgresOperationalStore;

/**
 * PostgreSQL adapter for the canonical dataset. Ingestion verifies the snapshot first, then replaces
 * the namespace inside one transaction that holds the namespace row lock: any parse, type,
 * relationship or database failure rolls everything back and the prior publication stays active.
 * It opens pre-provisioned storage only and never runs DDL.
 */
public final class PostgresCanonicalStore implements CanonicalStore {
    static final int TIMEOUT_SECONDS = 60;
    private static final int BATCH_ROWS = 512;
    private static final List<String> EVIDENCE_CLOCK = List.of("observedAt", "timestamp", "createdAt",
        "startedAt", "completedAt", "updatedAt");

    private final PostgresEndpoint endpoint;
    private final String namespace;

    private PostgresCanonicalStore(PostgresEndpoint endpoint, String namespace) {
        this.endpoint = endpoint;
        this.namespace = namespace;
    }

    /** Opens a provisioned namespace whose pinned contract digest matches this build. */
    public static PostgresCanonicalStore open(PostgresEndpoint endpoint, String namespace) {
        PostgresCanonicalStore store = new PostgresCanonicalStore(endpoint,
            PostgresOperationalStore.requireNamespace(namespace));
        store.verifyContract();
        store.state();
        return store;
    }

    public String namespace() {
        return namespace;
    }

    private void verifyContract() {
        connect(c -> {
            try (Statement s = c.createStatement(); ResultSet r = s.executeQuery("SELECT digest FROM cao_contract")) {
                if (!r.next() || !ColumnRegistry.get().digest().equals(r.getString(1)) || r.next()) {
                    throw new CanonicalStoreException(
                        "canonical storage contract does not match this build; a fresh database is required");
                }
            }
            return null;
        });
    }

    @Override
    public CanonicalState state() {
        return connect(c -> readState(c, false));
    }

    private CanonicalState readState(Connection c, boolean lock) throws SQLException {
        try (PreparedStatement s = c.prepareStatement("SELECT revision, data_revision, evaluated_at, "
            + "schema_version FROM cao_state WHERE namespace = ?" + (lock ? " FOR UPDATE" : ""))) {
            s.setString(1, namespace);
            s.setQueryTimeout(TIMEOUT_SECONDS);
            try (ResultSet r = s.executeQuery()) {
                if (!r.next()) {
                    throw new CanonicalStoreException("canonical namespace is not provisioned");
                }
                if (r.getLong(4) != CanonicalSchema.SCHEMA_VERSION) {
                    throw new CanonicalStoreException("canonical schema version is incompatible");
                }
                return new CanonicalState(r.getLong(1), r.getString(2),
                    r.getObject(3, OffsetDateTime.class).toInstant());
            }
        }
    }

    @Override
    public IngestResult ingest(Path directory, boolean force) {
        Snapshot snapshot = Snapshot.open(directory);
        OffsetDateTime ingestedAt = OffsetDateTime.now(ZoneOffset.UTC).truncatedTo(ChronoUnit.MICROS);
        return connect(c -> {
            c.setAutoCommit(false);
            try {
                IngestResult result = publish(c, snapshot, force, ingestedAt);
                c.commit();
                return result;
            } catch (SQLException | RuntimeException e) {
                rollbackQuietly(c);
                if (e instanceof SQLException sql) {
                    throw translate(sql);
                }
                throw (RuntimeException) e;
            }
        });
    }

    private IngestResult publish(Connection c, Snapshot snapshot, boolean force, OffsetDateTime ingestedAt)
        throws SQLException {
        try (PreparedStatement bound = c.prepareStatement(
            "SELECT set_config('lock_timeout', ?, true), set_config('statement_timeout', ?, true)")) {
            String millis = Integer.toString(TIMEOUT_SECONDS * 1000);
            bound.setString(1, millis);
            bound.setString(2, millis);
            bound.execute();
        }
        CanonicalState previous = readState(c, true);
        if (!force && previous.ready() && previous.dataRevision().equals(snapshot.dataRevision())) {
            return new IngestResult(previous, counts(c), true);
        }
        try (PreparedStatement delete = c.prepareStatement("DELETE FROM runs WHERE namespace = ?")) {
            delete.setString(1, namespace);
            delete.executeUpdate();
        }
        for (String collection : List.of("workflows", "repositories", "campaigns")) {
            try (PreparedStatement delete = c.prepareStatement("DELETE FROM " + collection
                + " WHERE namespace = ?")) {
                delete.setString(1, namespace);
                delete.executeUpdate();
            }
        }
        Map<String, Inserter> inserters = new LinkedHashMap<>();
        AtomicReference<Instant> clock = new AtomicReference<>(Instant.EPOCH);
        try {
            for (String collection : ColumnRegistry.COLLECTIONS) {
                inserters.put(collection, new Inserter(c, collection));
            }
            snapshot.forEachRow((collection, record) -> {
                BoundRow row = RowBinder.bind(collection, record, ingestedAt);
                try {
                    inserters.get(collection).add(row);
                } catch (SQLException e) {
                    throw new SnapshotWriteException(e);
                }
                advance(clock, collection, record);
            });
            for (Inserter inserter : inserters.values()) {
                inserter.flush();
            }
        } catch (SnapshotWriteException e) {
            throw e.sql;
        } finally {
            for (Inserter inserter : inserters.values()) {
                inserter.close();
            }
        }
        long revision;
        try (PreparedStatement update = c.prepareStatement("UPDATE cao_state SET revision = revision + 1, "
            + "data_revision = ?, evaluated_at = ?, schema_version = ? WHERE namespace = ? RETURNING revision")) {
            update.setString(1, snapshot.dataRevision());
            update.setObject(2, OffsetDateTime.ofInstant(clock.get(), ZoneOffset.UTC));
            update.setInt(3, CanonicalSchema.SCHEMA_VERSION);
            update.setString(4, namespace);
            try (ResultSet r = update.executeQuery()) {
                r.next();
                revision = r.getLong(1);
            }
        }
        // Deferred relationship constraints are checked at commit; force them now so a violation
        // is reported before anything becomes visible.
        try (Statement s = c.createStatement()) {
            s.execute("SET CONSTRAINTS ALL IMMEDIATE");
        }
        return new IngestResult(new CanonicalState(revision, snapshot.dataRevision(), clock.get()),
            counts(c), false);
    }

    /** Latest recorded evidence instant, matching the Go evidence clock over timestamp columns. */
    private static void advance(AtomicReference<Instant> clock, String collection,
        com.fasterxml.jackson.databind.node.ObjectNode record) {
        for (String field : EVIDENCE_CLOCK) {
            com.fasterxml.jackson.databind.JsonNode value = record.get(field);
            if (value != null && value.isTextual()) {
                Instant instant = OffsetDateTime.parse(value.textValue()).toInstant();
                if (instant.isAfter(clock.get())) {
                    clock.set(instant);
                }
            }
        }
    }

    private Map<String, Integer> counts(Connection c) throws SQLException {
        Map<String, Integer> counts = new LinkedHashMap<>();
        for (String collection : ColumnRegistry.COLLECTIONS) {
            try (PreparedStatement s = c.prepareStatement("SELECT count(*) FROM " + collection
                + " WHERE namespace = ?")) {
                s.setString(1, namespace);
                try (ResultSet r = s.executeQuery()) {
                    r.next();
                    counts.put(collection, r.getInt(1));
                }
            }
        }
        return counts;
    }

    private static void rollbackQuietly(Connection c) {
        try {
            c.rollback();
        } catch (SQLException ignored) {
            // the connection is discarded; the server rolls the transaction back on close
        }
    }

    private static RuntimeException translate(SQLException e) {
        String state = e.getSQLState() == null ? "unknown" : e.getSQLState();
        return switch (state) {
            case "23503" -> new SnapshotException("snapshot violates a required canonical relationship");
            case "23505" -> new SnapshotException("snapshot contains a duplicate canonical identity");
            case "23514", "23502" -> new SnapshotException("snapshot record violates a canonical constraint");
            default -> new CanonicalStoreException("canonical store unavailable (SQLSTATE " + state + ")");
        };
    }

    private <T> T connect(Work<T> work) {
        try (Connection c = DriverManager.getConnection(endpoint.jdbcUrl(), endpoint.connectionProperties())) {
            return work.run(c);
        } catch (SQLException e) {
            throw translate(e);
        }
    }

    @FunctionalInterface
    private interface Work<T> {
        T run(Connection connection) throws SQLException;
    }

    /** Carries a driver failure out of the row callback without losing its SQLSTATE. */
    private static final class SnapshotWriteException extends RuntimeException {
        private static final long serialVersionUID = 1L;
        private final transient SQLException sql;

        SnapshotWriteException(SQLException sql) {
            super(null, null, false, false);
            this.sql = sql;
        }
    }

    /** Batched typed insert for one collection with a per-snapshot ordinal sequence. */
    private final class Inserter implements AutoCloseable {
        private final PreparedStatement statement;
        private final List<ColumnSpec> columns;
        private final boolean runs;
        private long ordinal;
        private int pending;

        Inserter(Connection c, String collection) throws SQLException {
            this.columns = ColumnRegistry.get().columns(collection);
            this.runs = "runs".equals(collection);
            List<String> names = new ArrayList<>(List.of("namespace", "ordinal", "present_fields"));
            columns.forEach(column -> names.add(column.column()));
            if (runs) {
                names.add("run_at");
            }
            String marks = String.join(", ", java.util.Collections.nCopies(names.size(), "?"))
                .replaceFirst("\\?, \\?, \\?", "?, ?, ?::bit varying");
            this.statement = c.prepareStatement("INSERT INTO " + collection + " (" + String.join(", ", names)
                + ") VALUES (" + marks + ")");
        }

        void add(BoundRow row) throws SQLException {
            statement.setString(1, namespace);
            statement.setLong(2, ordinal++);
            statement.setString(3, row.present());
            for (int i = 0; i < columns.size(); i++) {
                bind(4 + i, columns.get(i), row.values().get(i));
            }
            if (runs) {
                statement.setObject(4 + columns.size(), row.runAt());
            }
            statement.addBatch();
            if (++pending >= BATCH_ROWS) {
                flush();
            }
        }

        private void bind(int index, ColumnSpec column, Object value) throws SQLException {
            if (value == null) {
                statement.setNull(index, switch (column.sql()) {
                    case "BIGINT" -> Types.BIGINT;
                    case "NUMERIC" -> Types.NUMERIC;
                    case "BOOLEAN" -> Types.BOOLEAN;
                    case "TIMESTAMPTZ" -> Types.TIMESTAMP_WITH_TIMEZONE;
                    default -> Types.VARCHAR;
                });
            } else {
                statement.setObject(index, value);
            }
        }

        void flush() throws SQLException {
            if (pending > 0) {
                statement.setQueryTimeout(TIMEOUT_SECONDS);
                statement.executeBatch();
                pending = 0;
            }
        }

        @Override
        public void close() {
            try {
                statement.close();
            } catch (SQLException ignored) {
                // closing a statement on a connection being discarded cannot change the outcome
            }
        }
    }
}
