package org.cao.backend.ratelimit;

/** The caller was cancelled while the limiter was consulted; this is not a limiter outage. */
public final class LimiterCancelledException extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public LimiterCancelledException(String message) {
        super(message);
    }
}
