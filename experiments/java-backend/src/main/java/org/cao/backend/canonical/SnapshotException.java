package org.cao.backend.canonical;

/**
 * The offered snapshot is invalid, tampered with, conflicting or uses behavior this backend does not
 * implement. Nothing from the snapshot is committed when this is thrown.
 */
public final class SnapshotException extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public SnapshotException(String message) {
        super(message);
    }
}
