package org.cao.backend.policy;

import java.util.List;
import java.util.Set;

/**
 * Caller-supplied evidence for an authorized orchestrator record (specs/control-architecture.md §6.3).
 * Nothing here is fetched by the policy kernel; absent or inconsistent evidence fails closed.
 *
 * @param safeOutputRepository review destination (or live routing repository) named by the static workflow
 * @param dispatchMaximum upper bound on dispatched workers per run, 1..1000
 * @param inventory discovered repository metadata with its discovery status
 * @param configuredWorkflows worker workflow slugs declared by the compiled orchestrator workflow
 * @param installedWorkflows workflows currently installed in the control repository
 * @param verifiedPrivateReviewRepositories non-central review destinations proven private by the caller
 */
public record OrchestratorEvidence(
        String safeOutputRepository,
        int dispatchMaximum,
        InventoryEvidence inventory,
        List<String> configuredWorkflows,
        List<InstalledWorkflow> installedWorkflows,
        Set<String> verifiedPrivateReviewRepositories) {

    /** Repository discovery outcome; a non-empty error means discovery was unavailable and no repositories exist. */
    public record InventoryEvidence(List<RepositoryMetadata> repositories, String error) {
        public InventoryEvidence {
            repositories = List.copyOf(repositories);
            error = error == null ? "" : error;
            if (!error.isEmpty() && !repositories.isEmpty()) {
                throw new PolicyException("unavailable inventory must not carry repositories");
            }
        }
    }

    /** A workflow reported by the control repository's workflow inventory. */
    public record InstalledWorkflow(long id, String name, String path, String state) { }
}
