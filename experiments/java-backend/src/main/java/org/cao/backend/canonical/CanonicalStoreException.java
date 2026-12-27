package org.cao.backend.canonical;

/** Canonical storage is unavailable, unprovisioned, at another schema, or rejected the operation. */
public final class CanonicalStoreException extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public CanonicalStoreException(String message) {
        super(message);
    }

    public CanonicalStoreException(String message, Throwable cause) {
        super(message, cause);
    }
}
