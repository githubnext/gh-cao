package org.cao.backend.operational;

import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Duration;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.List;

/**
 * Protected-record primitives inside one namespace-serialized transaction, mirroring
 * {@code transaction.get/put/remove} in server/internal/operational/postgres/store.go. Every write
 * is charged against the namespace's byte and entry budget; exhausted capacity throws and the
 * caller's transaction rolls back as a whole. Expired rows never count as present.
 */
final class ProtectedRecords {
    static final int MAX_NAME_BYTES = 1024;
    static final long MAX_RECORD_BYTES = 1L << 20;
    static final long MAX_PROTECTED_ENTRIES = 200_000L;
    static final long MAX_PROTECTED_BYTES = 128L << 20;
    /** Keeps {@code now + ttl} representable by PostgreSQL's timestamptz. */
    static final Duration MAX_TTL = Duration.ofDays(36_500);
    static final long BASE_CHARGE = 128;

    private final Connection connection;
    private final String namespace;
    private final Instant now;

    ProtectedRecords(Connection connection, String namespace, Instant now) {
        this.connection = connection;
        this.namespace = namespace;
        this.now = now;
    }

    /** Names are non-blank, at most 1024 UTF-8 bytes, NUL-free and well-formed. */
    static void requireName(String value) {
        if (value == null || value.isBlank() || value.indexOf('\0') >= 0 || !wellFormed(value)
            || value.getBytes(StandardCharsets.UTF_8).length > MAX_NAME_BYTES) {
            throw new OperationalInputException("empty, oversized, or NUL-containing name");
        }
    }

    static void requireTtl(Duration ttl) {
        if (ttl == null || ttl.compareTo(Duration.ofMillis(1)) < 0) {
            throw new OperationalInputException("TTL must be at least one millisecond");
        }
        if (ttl.compareTo(MAX_TTL) > 0) {
            throw new OperationalInputException("TTL exceeds the supported maximum");
        }
    }

    private static boolean wellFormed(String value) {
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            if (Character.isHighSurrogate(c) && i + 1 < value.length()
                && Character.isLowSurrogate(value.charAt(i + 1))) {
                i++;
            } else if (Character.isSurrogate(c)) {
                return false;
            }
        }
        return true;
    }

    static long charge(String kind, String name, String field, int valueBytes) {
        return BASE_CHARGE + utf8(kind) + utf8(name) + utf8(field) + valueBytes;
    }

    private static int utf8(String value) {
        return value.getBytes(StandardCharsets.UTF_8).length;
    }

    boolean present(String kind, String name, String field) throws SQLException {
        try (PreparedStatement s = connection.prepareStatement("SELECT 1 FROM "
            + "cao_operational_records WHERE namespace = ? AND kind = ? AND name = ? AND field = ? "
            + "AND (expires_at IS NULL OR expires_at > ?)")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setString(4, field);
            s.setObject(5, OffsetDateTime.ofInstant(now, ZoneOffset.UTC));
            try (ResultSet r = s.executeQuery()) {
                return r.next();
            }
        }
    }

    void put(String kind, String name, String field, byte[] value, Duration ttl)
        throws SQLException {
        if (value.length > MAX_RECORD_BYTES) {
            throw new OperationalInputException("record exceeds payload limit");
        }
        long oldBytes = 0;
        long added = 1;
        try (PreparedStatement s = connection.prepareStatement("SELECT octet_length(value) FROM "
            + "cao_operational_records WHERE namespace = ? AND kind = ? AND name = ? AND field = ?")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setString(4, field);
            try (ResultSet r = s.executeQuery()) {
                if (r.next()) {
                    oldBytes = r.getLong(1) + charge(kind, name, field, 0);
                    added = 0;
                }
            }
        }
        long delta = charge(kind, name, field, value.length) - oldBytes;
        try (PreparedStatement s = connection.prepareStatement("UPDATE cao_operational_namespaces "
            + "SET protected_bytes = protected_bytes + ?, protected_entries = protected_entries + ? "
            + "WHERE namespace = ? AND protected_bytes + ? <= ? AND protected_entries + ? <= ?")) {
            s.setLong(1, delta);
            s.setLong(2, added);
            s.setString(3, namespace);
            s.setLong(4, delta);
            s.setLong(5, MAX_PROTECTED_BYTES);
            s.setLong(6, added);
            s.setLong(7, MAX_PROTECTED_ENTRIES);
            if (s.executeUpdate() == 0) {
                throw new OperationalCapacityException("operational capacity exhausted");
            }
        }
        try (PreparedStatement s = connection.prepareStatement("INSERT INTO cao_operational_records"
            + "(namespace, kind, name, field, value, expires_at) VALUES (?, ?, ?, ?, ?, ?) "
            + "ON CONFLICT (namespace, kind, name, field) DO UPDATE SET value = EXCLUDED.value, "
            + "expires_at = EXCLUDED.expires_at")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setString(4, field);
            s.setBytes(5, value);
            s.setObject(6, ttl == null ? null : OffsetDateTime.ofInstant(now.plus(ttl),
                ZoneOffset.UTC));
            s.executeUpdate();
        }
    }

    /** Deletes a row, expired or not, and releases its accounting; a missing row is a no-op. */
    void remove(String kind, String name, String field) throws SQLException {
        long size;
        try (PreparedStatement s = connection.prepareStatement("DELETE FROM cao_operational_records "
            + "WHERE namespace = ? AND kind = ? AND name = ? AND field = ? "
            + "RETURNING octet_length(value)")) {
            s.setString(1, namespace);
            s.setString(2, kind);
            s.setString(3, name);
            s.setString(4, field);
            try (ResultSet r = s.executeQuery()) {
                if (!r.next()) {
                    return;
                }
                size = r.getLong(1);
            }
        }
        release(charge(kind, name, field, 0) + size, 1);
    }

    /**
     * Removes at most {@code limit} expired rows, oldest expiry first. Session records are never
     * touched: expired sessions are credential owners that must be revoked, not discarded.
     */
    int removeExpired(int limit) throws SQLException {
        int removed = 0;
        String[][] expired;
        try (PreparedStatement s = connection.prepareStatement("SELECT kind, name, field FROM "
            + "cao_operational_records WHERE namespace = ? AND expires_at <= ? "
            + "AND kind NOT IN ('session', 'session-reserve') ORDER BY expires_at LIMIT ?")) {
            s.setString(1, namespace);
            s.setObject(2, OffsetDateTime.ofInstant(now, ZoneOffset.UTC));
            s.setInt(3, limit);
            List<String[]> rows = new ArrayList<>();
            try (ResultSet r = s.executeQuery()) {
                while (r.next()) {
                    rows.add(new String[] {r.getString(1), r.getString(2), r.getString(3)});
                }
            }
            expired = rows.toArray(new String[0][]);
        }
        for (String[] key : expired) {
            remove(key[0], key[1], key[2]);
            removed++;
        }
        return removed;
    }

    private void release(long bytes, long entries) throws SQLException {
        try (PreparedStatement s = connection.prepareStatement("UPDATE cao_operational_namespaces "
            + "SET protected_bytes = protected_bytes - ?, protected_entries = protected_entries - ? "
            + "WHERE namespace = ?")) {
            s.setLong(1, bytes);
            s.setLong(2, entries);
            s.setString(3, namespace);
            s.executeUpdate();
        }
    }
}
