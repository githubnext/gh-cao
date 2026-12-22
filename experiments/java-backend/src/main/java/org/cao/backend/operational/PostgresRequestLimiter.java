package org.cao.backend.operational;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Duration;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.time.format.DateTimeParseException;
import org.cao.backend.ratelimit.LimitResult;
import org.cao.backend.ratelimit.LimiterCancelledException;
import org.cao.backend.ratelimit.LimiterInputException;
import org.cao.backend.ratelimit.LimiterUnavailableException;
import org.cao.backend.ratelimit.RequestLimiter;
import org.cao.backend.ratelimit.TokenBucket;

/**
 * Distributed token buckets in the operational {@code cao_operational_records} table, one atomic
 * transaction per charge under the PostgreSQL clock (specs/server-rate-limiting.md §3). Records use
 * the Go adapter's layout ({@code kind=limiter}, JSON {@code {"Tokens","At"}}, expiry of two refill
 * periods) and its protected-capacity accounting, so an active bucket is never evicted to reset a
 * quota and capacity exhaustion fails closed.
 */
public final class PostgresRequestLimiter implements RequestLimiter {
    private static final String KIND = "limiter";
    private static final ObjectMapper JSON = new ObjectMapper();
    private static final long MAX_PROTECTED_ENTRIES = 200_000;
    private static final long MAX_PROTECTED_BYTES = 134_217_728;
    private static final long MIN_DEADLINE_MILLIS = 1;
    private static final long MAX_DEADLINE_MILLIS = 60_000;

    private final PostgresOperationalStore store;

    private PostgresRequestLimiter(PostgresOperationalStore store) {
        this.store = store;
    }

    /** Verifies the runtime login can read the provisioned records table before serving traffic. */
    public static PostgresRequestLimiter open(PostgresOperationalStore store) {
        store.transact(PostgresOperationalStore.WRITE_TIMEOUT_SECONDS * 1000, c -> {
            try (PreparedStatement s = c.prepareStatement(
                "SELECT 1 FROM cao_operational_records WHERE namespace = ? LIMIT 1")) {
                s.setString(1, store.namespace());
                try (ResultSet r = s.executeQuery()) {
                    return r.next();
                }
            }
        });
        return new PostgresRequestLimiter(store);
    }

    @Override
    public LimitResult take(String name, long capacity, Duration period, long cost,
        Duration deadline) {
        TokenBucket.validate(name, capacity, cost, period);
        if (deadline == null || deadline.isNegative() || deadline.isZero()) {
            throw new LimiterInputException("invalid limiter deadline");
        }
        if (Thread.currentThread().isInterrupted()) {
            throw new LimiterCancelledException("request cancelled");
        }
        int millis = (int) Math.max(MIN_DEADLINE_MILLIS,
            Math.min(MAX_DEADLINE_MILLIS, deadline.toMillis()));
        try {
            return store.transact(millis, c -> charge(c, name, capacity, period, cost));
        } catch (OperationalStoreException e) {
            if (Thread.interrupted()) {
                throw new LimiterCancelledException("request cancelled");
            }
            throw new LimiterUnavailableException("request rate limiter is unavailable");
        }
    }

    private LimitResult charge(Connection c, String name, long capacity, Duration period, long cost)
        throws SQLException {
        Instant now = PostgresOperationalStore.databaseTime(c);
        TokenBucket.State state = load(c, name, now);
        if (state == null) {
            state = TokenBucket.full(capacity, now);
        }
        TokenBucket.Outcome outcome = TokenBucket.advance(state, now, capacity, cost, period);
        store(c, name, outcome.state(), now.plus(period.multipliedBy(2)));
        return outcome.result();
    }

    private TokenBucket.State load(Connection c, String name, Instant now) throws SQLException {
        try (PreparedStatement s = c.prepareStatement("SELECT value FROM cao_operational_records "
            + "WHERE namespace = ? AND kind = ? AND name = ? AND field = '' "
            + "AND (expires_at IS NULL OR expires_at > ?)")) {
            s.setString(1, store.namespace());
            s.setString(2, KIND);
            s.setString(3, name);
            s.setObject(4, OffsetDateTime.ofInstant(now, ZoneOffset.UTC));
            try (ResultSet r = s.executeQuery()) {
                if (!r.next()) {
                    return null;
                }
                JsonNode node = JSON.readTree(r.getBytes(1));
                if (!node.path("Tokens").isNumber() || !node.path("At").isTextual()) {
                    throw new LimiterUnavailableException("corrupt limiter record");
                }
                return new TokenBucket.State(node.get("Tokens").asDouble(),
                    Instant.parse(node.get("At").asText()));
            } catch (IOException | DateTimeParseException e) {
                throw new LimiterUnavailableException("corrupt limiter record");
            }
        }
    }

    private void store(Connection c, String name, TokenBucket.State state, Instant expires)
        throws SQLException {
        byte[] value = serialize(state);
        long charged = 128 + KIND.length() + name.getBytes(StandardCharsets.UTF_8).length;
        long previous = -1;
        try (PreparedStatement s = c.prepareStatement("SELECT octet_length(value) FROM "
            + "cao_operational_records WHERE namespace = ? AND kind = ? AND name = ? AND field = ''")) {
            s.setString(1, store.namespace());
            s.setString(2, KIND);
            s.setString(3, name);
            try (ResultSet r = s.executeQuery()) {
                if (r.next()) {
                    previous = r.getLong(1);
                }
            }
        }
        long delta = charged + value.length - (previous < 0 ? 0 : previous + charged);
        try (PreparedStatement s = c.prepareStatement("UPDATE cao_operational_namespaces SET "
            + "protected_bytes = protected_bytes + ?, protected_entries = protected_entries + ? "
            + "WHERE namespace = ? AND protected_bytes + ? <= ? AND protected_entries + ? <= ?")) {
            long added = previous < 0 ? 1 : 0;
            s.setLong(1, delta);
            s.setLong(2, added);
            s.setString(3, store.namespace());
            s.setLong(4, delta);
            s.setLong(5, MAX_PROTECTED_BYTES);
            s.setLong(6, added);
            s.setLong(7, MAX_PROTECTED_ENTRIES);
            if (s.executeUpdate() == 0) {
                throw new LimiterUnavailableException("operational capacity exhausted");
            }
        }
        try (PreparedStatement s = c.prepareStatement("INSERT INTO cao_operational_records("
            + "namespace, kind, name, field, value, expires_at) VALUES (?, ?, ?, '', ?, ?) "
            + "ON CONFLICT (namespace, kind, name, field) DO UPDATE SET value = EXCLUDED.value, "
            + "expires_at = EXCLUDED.expires_at")) {
            s.setString(1, store.namespace());
            s.setString(2, KIND);
            s.setString(3, name);
            s.setBytes(4, value);
            s.setObject(5, OffsetDateTime.ofInstant(expires, ZoneOffset.UTC));
            s.executeUpdate();
        }
    }

    private static byte[] serialize(TokenBucket.State state) {
        ObjectNode node = JSON.createObjectNode();
        node.put("Tokens", state.tokens());
        node.put("At", CanonicalAudit.time(state.at()));
        try {
            return JSON.writeValueAsBytes(node);
        } catch (JsonProcessingException e) {
            throw new LimiterUnavailableException("limiter record could not be encoded");
        }
    }
}
