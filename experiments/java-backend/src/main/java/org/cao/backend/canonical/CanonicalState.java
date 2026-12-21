package org.cao.backend.canonical;

import java.time.Instant;

/** Active canonical dataset facts; {@code revision == 0} means nothing was ever published. */
public record CanonicalState(long revision, String dataRevision, Instant evaluatedAt) {
    public static CanonicalState empty() {
        return new CanonicalState(0, "", Instant.EPOCH);
    }

    public boolean ready() {
        return revision > 0;
    }
}
