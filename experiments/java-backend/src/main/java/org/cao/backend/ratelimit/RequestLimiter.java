package org.cao.backend.ratelimit;

import java.time.Duration;

/**
 * Domain contract for distributed inbound request limiting (specs/server-rate-limiting.md §3).
 * Implementations validate arguments before touching state, use their store's clock, apply one
 * atomic transition per call and distinguish a client cancellation from an outage.
 */
public interface RequestLimiter {

    /**
     * Charges {@code cost} tokens from bucket {@code name}.
     *
     * @throws LimiterInputException the arguments are invalid; no bucket changed
     * @throws LimiterUnavailableException storage could not enforce the limit within {@code deadline}
     * @throws LimiterCancelledException the calling thread was interrupted (client cancellation)
     */
    LimitResult take(String name, long capacity, Duration period, long cost, Duration deadline);
}
