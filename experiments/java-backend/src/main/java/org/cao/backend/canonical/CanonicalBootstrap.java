package org.cao.backend.canonical;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.util.regex.Pattern;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.PostgresOperationalStore;

/**
 * Explicit schema-owner operations: create canonical storage and register a namespace, then grant
 * the least-privilege runtime role. Runtime processes never run DDL and open pre-provisioned state.
 */
public final class CanonicalBootstrap {
    private static final int LOCK_A = 712083241;
    private static final int LOCK_B = 17486;
    private static final Pattern ROLE = Pattern.compile("[a-z_][a-z0-9_]{0,62}");

    private CanonicalBootstrap() { }

    /** Creates the schema once, pins its contract digest and registers an empty namespace. */
    public static void provision(PostgresEndpoint owner, String namespace) {
        PostgresOperationalStore.requireNamespace(namespace);
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties())) {
            c.setAutoCommit(false);
            try (PreparedStatement lock = c.prepareStatement("SELECT pg_advisory_xact_lock(?, ?)")) {
                lock.setInt(1, LOCK_A);
                lock.setInt(2, LOCK_B);
                lock.execute();
            }
            try (Statement s = c.createStatement()) {
                for (String ddl : CanonicalSchema.statements()) {
                    s.execute(ddl);
                }
            }
            pinContract(c);
            try (PreparedStatement insert = c.prepareStatement("INSERT INTO cao_state(namespace, revision, "
                + "data_revision, evaluated_at, schema_version) VALUES (?, 0, '', 'epoch', ?) "
                + "ON CONFLICT DO NOTHING")) {
                insert.setString(1, namespace);
                insert.setInt(2, CanonicalSchema.SCHEMA_VERSION);
                insert.executeUpdate();
            }
            c.commit();
        } catch (SQLException e) {
            throw new CanonicalStoreException("canonical bootstrap failed (SQLSTATE " + e.getSQLState() + ")");
        }
    }

    /** Grants only what runtime ingestion and reads need; never DDL, TRUNCATE or contract writes. */
    public static void grantRuntime(PostgresEndpoint owner, String role) {
        if (role == null || !ROLE.matcher(role).matches()) {
            throw new CanonicalStoreException("runtime role must be a simple lowercase identifier");
        }
        try (Connection c = DriverManager.getConnection(owner.jdbcUrl(), owner.connectionProperties());
             Statement s = c.createStatement()) {
            c.setAutoCommit(false);
            s.execute("REVOKE ALL ON cao_contract, cao_state, campaigns, repositories, workflows, runs "
                + "FROM PUBLIC, " + role);
            s.execute("GRANT SELECT ON cao_contract TO " + role);
            s.execute("GRANT SELECT, UPDATE ON cao_state TO " + role);
            s.execute("GRANT SELECT, INSERT, DELETE ON campaigns, repositories, workflows, runs TO " + role);
            c.commit();
        } catch (SQLException e) {
            throw new CanonicalStoreException("canonical grant failed (SQLSTATE " + e.getSQLState() + ")");
        }
    }

    private static void pinContract(Connection c) throws SQLException {
        String digest = ColumnRegistry.get().digest();
        try (Statement s = c.createStatement(); ResultSet r = s.executeQuery("SELECT digest FROM cao_contract")) {
            if (r.next()) {
                if (!digest.equals(r.getString(1))) {
                    throw new CanonicalStoreException(
                        "canonical storage was created for another contract; rebuild into a fresh database");
                }
                return;
            }
        }
        try (PreparedStatement insert = c.prepareStatement("INSERT INTO cao_contract(digest) VALUES (?)")) {
            insert.setString(1, digest);
            insert.executeUpdate();
        }
    }
}
