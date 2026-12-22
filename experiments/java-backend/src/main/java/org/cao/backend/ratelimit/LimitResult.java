package org.cao.backend.ratelimit;

import java.time.Duration;

/** Outcome of one token charge: remaining whole tokens and the durations clients are told. */
public record LimitResult(boolean allowed, long remaining, Duration retryAfter,
    Duration resetAfter) { }
