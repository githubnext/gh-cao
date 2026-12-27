package org.cao.backend.canonical;

/** The snapshot is invalid, unverifiable or uses a feature this backend does not implement; never ingested. */
public final class SnapshotException extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public SnapshotException(String message) {
        super(message);
    }
}
