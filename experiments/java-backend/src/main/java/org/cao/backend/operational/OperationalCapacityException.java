package org.cao.backend.operational;

/** Protected-record capacity is exhausted; the whole transition was rolled back. */
public final class OperationalCapacityException extends OperationalStoreException {
    private static final long serialVersionUID = 1L;

    public OperationalCapacityException(String message) {
        super(message);
    }
}
