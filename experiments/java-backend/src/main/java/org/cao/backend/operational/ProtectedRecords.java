package org.cao.backend.operational;

import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/**
 * Protected-record access inside an already namespace-locked transaction (comparison:
 * {@code postgres.transaction.get/put/remove}). Every write charges the namespace's protected
 * byte and entry budgets in the same transaction, so capacity failures roll back completely.
 */
final class ProtectedRecords {
    static final long MAX_RECORD_BYTES = 1L << 20;
    static final long MAX_PROTECTED_BYTES = 128L << 20;
    static final long MAX_PROTECTED_ENTRIES = 200_000;
    static final int MAINTENANCE_BATCH = 512;
    private static final long ENTRY_OVERHEAD = 128;

    /** Mirrors the Go adapter's {@code name} rule: non-blank, at most 1024 bytes, no NUL. */
    static String name(String value) {
        if (value == null || value.isBlank() || value.indexOf('\0') >= 0
            || !AuditRules.text(value, AuditRules.MAX_NAME_BYTES)) {
            throw new OperationalInputException("empty, oversized, or NUL-containing name");
        }
        return value;
    }

    private final Connection connection;
    private final String namespace;
    private final Instant now;

    ProtectedRecords(Connection connection, String namespace, Instant now) {
        this.connection = connection;
        this.namespace = namespace;
        this.now = now;
    }

    private static long charge(String kind, String name, long valueBytes) {
        return ENTRY_OVERHEAD + length(kind) + length(name) + valueBytes;
    }

    private static long length(String value) {
        return value.getBytes(StandardCharsets.UTF_8).length;
    }

    /** Live (unexpired) value, or empty. Expired rows are invisible even before maintenance. */
    Optional<byte[]> get(String kind, String name) throws SQLException {
        try (PreparedStatement s = connection.prepareStatement("SELECT value FROM "
            + "cao_operational_records WHERE namespace = ? AND kind = ? AND name = ? AND field = '' "
            + "AND (expires_at IS NULL OR expires_at > ?)")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setObject(4, utc(now));
            s.setQueryTimeout(PostgresOperationalStore.WRITE_TIMEOUT_SECONDS);
            try (ResultSet r = s.executeQuery()) {
                return r.next() ? Optional.of(r.getBytes(1)) : Optional.empty();
            }
        }
    }

    /** Inserts or replaces the record; {@code expires} is null for non-expiring state. */
    void put(String kind, String name, byte[] value, Instant expires) throws SQLException {
        if (value.length > MAX_RECORD_BYTES) {
            throw new OperationalInputException("record exceeds payload limit");
        }
        long previous = -1;
        try (PreparedStatement s = connection.prepareStatement("SELECT octet_length(value) FROM "
            + "cao_operational_records WHERE namespace = ? AND kind = ? AND name = ? AND field = ''")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            try (ResultSet r = s.executeQuery()) {
                if (r.next()) {
                    previous = r.getLong(1) + charge(kind, name, 0);
                }
            }
        }
        long entries = previous < 0 ? 1 : 0;
        long delta = charge(kind, name, value.length) - Math.max(previous, 0);
        try (PreparedStatement s = connection.prepareStatement("UPDATE cao_operational_namespaces "
            + "SET protected_bytes = protected_bytes + ?, protected_entries = protected_entries + ? "
            + "WHERE namespace = ? AND protected_bytes + ? <= ? AND protected_entries + ? <= ?")) {
            s.setLong(1, delta);
            s.setLong(2, entries);
            s.setString(3, namespace);
            s.setLong(4, delta);
            s.setLong(5, MAX_PROTECTED_BYTES);
            s.setLong(6, entries);
            s.setLong(7, MAX_PROTECTED_ENTRIES);
            if (s.executeUpdate() == 0) {
                throw new OperationalCapacityException("operational capacity exceeded");
            }
        }
        try (PreparedStatement s = connection.prepareStatement("INSERT INTO cao_operational_records"
            + "(namespace, kind, name, field, value, expires_at) VALUES (?, ?, ?, '', ?, ?) "
            + "ON CONFLICT (namespace, kind, name, field) DO UPDATE SET value = EXCLUDED.value, "
            + "expires_at = EXCLUDED.expires_at")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setBytes(4, value);
            s.setObject(5, expires == null ? null : utc(expires));
            s.executeUpdate();
        }
    }

    /** Removes the record, live or expired, and releases its charge. Absent records are a no-op. */
    void remove(String kind, String name) throws SQLException {
        long size;
        try (PreparedStatement s = connection.prepareStatement("DELETE FROM cao_operational_records "
            + "WHERE namespace = ? AND kind = ? AND name = ? AND field = '' "
            + "RETURNING octet_length(value)")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            try (ResultSet r = s.executeQuery()) {
                if (!r.next()) {
                    return;
                }
                size = r.getLong(1);
            }
        }
        release(1, size + charge(kind, name, 0));
    }

    /**
     * Removes up to one bounded batch of expired records, oldest expiry first. Session records are
     * excluded: their expiry never deletes the final credential owner (cleanup uses revocations).
     */
    int removeExpired() throws SQLException {
        List<String[]> expired = new ArrayList<>();
        try (PreparedStatement s = connection.prepareStatement("SELECT kind, name, field FROM "
            + "cao_operational_records WHERE namespace = ? AND expires_at <= ? "
            + "AND kind NOT IN ('session', 'session-reserve') ORDER BY expires_at LIMIT ?")) {
            s.setString(1, namespace);
            s.setObject(2, utc(now));
            s.setInt(3, MAINTENANCE_BATCH);
            try (ResultSet r = s.executeQuery()) {
                while (r.next()) {
                    expired.add(new String[] {r.getString(1), r.getString(2), r.getString(3)});
                }
            }
        }
        for (String[] key : expired) {
            remove(key[0], key[1]);
        }
        return expired.size();
    }

    private void release(long entries, long bytes) throws SQLException {
        try (PreparedStatement s = connection.prepareStatement("UPDATE cao_operational_namespaces "
            + "SET protected_bytes = protected_bytes - ?, protected_entries = protected_entries - ? "
            + "WHERE namespace = ?")) {
            s.setLong(1, bytes);
            s.setLong(2, entries);
            s.setString(3, namespace);
            s.executeUpdate();
        }
    }

    private static OffsetDateTime utc(Instant instant) {
        return OffsetDateTime.ofInstant(instant, ZoneOffset.UTC);
    }
}
