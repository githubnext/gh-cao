package org.cao.backend.policy;

import java.util.List;
import java.util.Set;

/**
 * Repository inventory read by an adapter. {@code error} is non-empty when the required evidence could not
 * be read; such evidence is never usable (fail closed).
 */
public record InventoryEvidence(String source, List<RepositoryRecord> repositories, String error) {
    static final Set<String> SOURCES = Set.of("organization", "allowed_repos", "target_repo");

    public InventoryEvidence {
        if (source == null || !SOURCES.contains(source)) {
            throw new PolicyException("inventory source must be organization, allowed_repos or target_repo");
        }
        repositories = List.copyOf(repositories);
        error = error == null ? "" : error;
    }
}
