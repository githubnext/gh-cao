package org.cao.backend.canonical;

import java.nio.file.Path;

/**
 * Domain-owned canonical dataset contract: report the active publication and atomically replace it
 * from a verified snapshot directory. Adapters own storage details and never succeed partially.
 */
public interface CanonicalStore {

    /** The active dataset; {@link CanonicalState#empty()} when nothing was published. */
    CanonicalState state();

    /**
     * Verifies {@code directory} and atomically replaces the namespace's canonical evidence. A failure
     * of any kind leaves the previous publication active.
     *
     * @param force republish even when the verified content is already active
     */
    IngestResult ingest(Path directory, boolean force);
}
