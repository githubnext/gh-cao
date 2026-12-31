package org.cao.backend.policy;

import java.util.List;

/**
 * Bounded repository inventory read by an adapter. {@code error} non-empty means the required evidence was
 * unavailable, which fails closed (§4.5, §7).
 */
public record InventoryEvidence(Source source, List<RepositoryRecord> repositories, String error) {

    /** Where the inventory came from; the wire value is the effective record's {@code repo_source}. */
    public enum Source {
        TARGET_REPO("target_repo"),
        ALLOWED_REPOS("allowed_repos"),
        ORGANIZATION("organization");

        private final String wire;

        Source(String wire) {
            this.wire = wire;
        }

        public String wire() {
            return wire;
        }
    }

    public InventoryEvidence {
        repositories = repositories == null ? List.of() : List.copyOf(repositories);
        error = error == null ? "" : error;
    }

    public static InventoryEvidence of(Source source, List<RepositoryRecord> repositories) {
        return new InventoryEvidence(source, repositories, "");
    }

    public static InventoryEvidence unavailable(Source source, String error) {
        return new InventoryEvidence(source, List.of(), error == null || error.isEmpty() ? "unavailable" : error);
    }
}
