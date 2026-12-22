package org.cao.backend.ratelimit;

import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;

/**
 * Continuous-refill token bucket arithmetic from {@code specs/server-rate-limiting.md} §3
 * (comparison: {@code advanceTokenBucket} in {@code server/internal/operational/postgres/limiter.go}).
 * Pure: storage adapters own atomicity and the database clock.
 */
public final class TokenBucket {
    /** Name bound shared by every adapter (bytes). */
    public static final int MAX_NAME_BYTES = 1024;
    /** Largest accepted capacity, 2^40. */
    public static final long MAX_CAPACITY = 1L << 40;
    private static final long MAX_PERIOD_NANOS = Long.MAX_VALUE / 2;

    /** Persisted bucket state: fractional tokens and the last update time. */
    public record State(double tokens, Instant at) { }

    /** Result of one charge attempt and the state to persist. */
    public record Outcome(State state, LimitResult result) { }

    private TokenBucket() { }

    /** Rejects an invalid request before any bucket is read or changed. */
    public static void validate(String name, long capacity, long cost, Duration period) {
        if (name == null || name.isBlank() || name.indexOf('\0') >= 0
            || name.getBytes(StandardCharsets.UTF_8).length > MAX_NAME_BYTES) {
            throw new LimiterInputException("empty, oversized, or NUL-containing bucket name");
        }
        if (capacity <= 0 || capacity > MAX_CAPACITY || cost <= 0 || cost > capacity
            || period == null || period.compareTo(Duration.ofMillis(1)) < 0
            || period.compareTo(Duration.ofNanos(MAX_PERIOD_NANOS)) > 0) {
            throw new LimiterInputException("invalid capacity, cost, or refill period");
        }
    }

    /** A full bucket, used when no unexpired state exists. */
    public static State full(long capacity, Instant now) {
        return new State((double) capacity, now);
    }

    /**
     * Refills for the elapsed time, then spends {@code cost} tokens when available. A denied
     * multi-token charge drains the bucket; a denied single token preserves fractions. The stored
     * timestamp never moves backwards, so a regressed clock creates no tokens.
     */
    public static Outcome advance(State bucket, Instant now, long capacity, long cost,
        Duration period) {
        double millis = (double) period.toMillis();
        double elapsed = Math.max(0, (double) Duration.between(bucket.at(), now).toMillis());
        double tokens = Math.min((double) capacity, bucket.tokens() + elapsed * capacity / millis);
        boolean allowed = tokens >= (double) cost;
        if (allowed) {
            tokens -= cost;
        } else if (cost > 1) {
            tokens = 0;
        }
        long remaining = (long) Math.floor(tokens);
        Duration reset = Duration.ofMillis((long) Math.ceil((capacity - tokens) * millis / capacity));
        Duration retry = allowed ? Duration.ZERO
            : Duration.ofMillis((long) Math.ceil((cost - tokens) * millis / capacity));
        Instant at = now.isAfter(bucket.at()) ? now : bucket.at();
        return new Outcome(new State(tokens, at), new LimitResult(allowed, remaining, retry, reset));
    }
}
