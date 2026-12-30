package org.cao.backend.operational;

/** The namespace's protected-record byte or entry budget would be exceeded; nothing was written. */
public final class OperationalCapacityException extends OperationalStoreException {
    private static final long serialVersionUID = 1L;

    public OperationalCapacityException(String message) {
        super(message);
    }
}
