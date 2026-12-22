package org.cao.backend.ratelimit;

import java.time.Duration;

/** One named token bucket policy from specs/server-rate-limiting.md §2. */
public record RateLimitPolicy(String name, long capacity, Duration window) {
    public static final RateLimitPolicy EDGE = new RateLimitPolicy("edge", 1200, Duration.ofMinutes(1));
    public static final RateLimitPolicy PUBLIC = new RateLimitPolicy("public", 600, Duration.ofMinutes(1));

    /** {@code RateLimit-Policy}: {@code <capacity>;w=<refill-period-seconds>}. */
    public String policyHeader() {
        return capacity + ";w=" + window.toSeconds();
    }
}
