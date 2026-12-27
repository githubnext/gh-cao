package org.cao.backend.canonical;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.SQLException;
import java.sql.Statement;
import org.cao.backend.operational.PostgresEndpoint;

/**
 * Explicit schema-owner operation that creates the canonical tables for {@link CanonicalContract} and
 * registers one canonical namespace. The tables are generated from the pinned field contract and are
 * separate from the operational {@code cao_operational_*} tables. Runtime processes never call it.
 * An existing namespace provisioned for a different contract digest is refused: there is no migration.
 */
public final class CanonicalBootstrap {
    private static final int LOCK_A = 712083241;
    private static final int LOCK_B = 17486;

    private CanonicalBootstrap() { }

    public static void provision(PostgresEndpoint endpoint, String namespace) {
        CanonicalStore.requireNamespace(namespace);
        CanonicalContract contract = CanonicalContract.get();
        try (Connection c = DriverManager.getConnection(endpoint.jdbcUrl(),
            endpoint.connectionProperties())) {
            c.setAutoCommit(false);
            try (PreparedStatement lock = c.prepareStatement("SELECT pg_advisory_xact_lock(?, ?)")) {
                lock.setInt(1, LOCK_A);
                lock.setInt(2, LOCK_B);
                lock.execute();
            }
            try (Statement s = c.createStatement()) {
                for (String statement : ddl(contract)) {
                    s.execute(statement);
                }
            }
            try (PreparedStatement insert = c.prepareStatement("INSERT INTO cao_canonical_state"
                + "(namespace, schema_digest) VALUES (?, ?) ON CONFLICT DO NOTHING")) {
                insert.setString(1, namespace);
                insert.setString(2, contract.digest());
                insert.executeUpdate();
            }
            try (PreparedStatement check = c.prepareStatement(
                "SELECT schema_digest FROM cao_canonical_state WHERE namespace = ?")) {
                check.setString(1, namespace);
                try (var r = check.executeQuery()) {
                    if (!r.next() || !contract.digest().equals(r.getString(1))) {
                        throw new CanonicalStoreException(
                            "canonical namespace exists for a different schema; migration is not implemented");
                    }
                }
            }
            c.commit();
        } catch (SQLException e) {
            throw new CanonicalStoreException("canonical bootstrap failed (SQLSTATE " + e.getSQLState() + ")");
        }
    }

    /** DDL derived only from the pinned contract; no external text reaches an identifier. */
    static java.util.List<String> ddl(CanonicalContract contract) {
        java.util.List<String> out = new java.util.ArrayList<>();
        out.add("CREATE TABLE IF NOT EXISTS cao_canonical_state ("
            + "namespace TEXT PRIMARY KEY CHECK (namespace <> ''), "
            + "schema_digest TEXT NOT NULL CHECK (schema_digest ~ '^[a-f0-9]{64}$'), "
            + "revision BIGINT NOT NULL DEFAULT 0 CHECK (revision >= 0), "
            + "data_revision TEXT NOT NULL DEFAULT '', "
            + "evaluated_at TIMESTAMPTZ, "
            + "CHECK ((revision = 0) = (data_revision = '')))");
        for (CanonicalContract.Collection collection : contract.collections()) {
            StringBuilder sql = new StringBuilder("CREATE TABLE IF NOT EXISTS ")
                .append(collection.table()).append(" (namespace TEXT NOT NULL "
                    + "REFERENCES cao_canonical_state(namespace) ON DELETE CASCADE, "
                    + "ordinal BIGINT NOT NULL CHECK (ordinal >= 0), present_fields TEXT[] NOT NULL");
            for (CanonicalContract.Column column : collection.columns()) {
                sql.append(", ").append(column.name()).append(' ').append(type(column.kind()));
                if (column.required()) {
                    sql.append(" NOT NULL CHECK (").append(column.name()).append(" <> '')");
                }
            }
            sql.append(", PRIMARY KEY (namespace, id)");
            for (CanonicalContract.Field field : collection.fields()) {
                if (field.parent() != null) {
                    CanonicalContract.Collection parent = contract.collection(field.parent()).orElseThrow();
                    sql.append(", FOREIGN KEY (namespace, ").append(field.column()).append(") REFERENCES ")
                        .append(parent.table()).append("(namespace, id) DEFERRABLE INITIALLY DEFERRED");
                }
            }
            sql.append(')');
            out.add(sql.toString());
            for (CanonicalContract.Field field : collection.fields()) {
                if (field.parent() != null) {
                    out.add("CREATE INDEX IF NOT EXISTS " + collection.table() + "_" + field.column()
                        + " ON " + collection.table() + "(namespace, " + field.column() + ")");
                }
            }
        }
        return out;
    }

    private static String type(CanonicalContract.Kind kind) {
        return switch (kind) {
            case STRING, LINK -> "TEXT";
            case TIMESTAMP -> "TIMESTAMPTZ";
            case BOOLEAN -> "BOOLEAN";
            case BIGINT -> "BIGINT";
            case NUMERIC -> "NUMERIC";
        };
    }
}
