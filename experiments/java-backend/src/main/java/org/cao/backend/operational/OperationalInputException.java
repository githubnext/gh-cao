package org.cao.backend.operational;

/** An operational request whose name, TTL or payload is invalid; nothing was stored. */
public final class OperationalInputException extends IllegalArgumentException {
    private static final long serialVersionUID = 1L;

    public OperationalInputException(String message) {
        super(message);
    }
}
