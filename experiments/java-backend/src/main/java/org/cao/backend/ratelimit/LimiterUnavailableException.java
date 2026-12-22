package org.cao.backend.ratelimit;

/** The limit could not be enforced; callers fail closed. Never carries backend error details. */
public final class LimiterUnavailableException extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public LimiterUnavailableException(String message) {
        super(message);
    }
}
