package org.cao.backend.operational;

/** An operational name, TTL or value that the contract rejects before any state is read or changed. */
public final class OperationalInputException extends IllegalArgumentException {
    private static final long serialVersionUID = 1L;

    public OperationalInputException(String message) {
        super(message);
    }
}
