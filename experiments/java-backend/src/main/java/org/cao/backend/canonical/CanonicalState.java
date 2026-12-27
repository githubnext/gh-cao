package org.cao.backend.canonical;

import java.time.Instant;
import java.util.Optional;

/**
 * Published canonical dataset state. {@code ready} means a verified snapshot was committed
 * (revision &gt; 0); {@code evaluatedAt} is the latest source timestamp in the retained evidence and is
 * absent when the dataset carries no timestamped evidence.
 */
public record CanonicalState(boolean ready, long revision, String dataRevision,
    Optional<Instant> evaluatedAt) { }
