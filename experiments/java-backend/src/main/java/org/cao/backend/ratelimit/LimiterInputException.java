package org.cao.backend.ratelimit;

/** An invalid bucket name, capacity, cost or refill period; no bucket state changed. */
public final class LimiterInputException extends IllegalArgumentException {
    private static final long serialVersionUID = 1L;

    public LimiterInputException(String message) {
        super(message);
    }
}
