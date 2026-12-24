package org.cao.backend.policy;

import java.util.List;

/**
 * Domain-owned read contract for the evidence an orchestrator record needs: metadata of the exactly enrolled
 * repositories and the control repository's installed workflows. Implementations own transport, credentials
 * and pagination; they must report missing or partial evidence by throwing
 * {@link InventoryUnavailableException}, never by returning a shorter list.
 */
public interface InventoryReader {
    /** Metadata for every named repository, in any order; each name must be answered exactly once. */
    List<RepositoryMetadata> readEnrolled(List<String> repositories);

    /** Installed workflows of the control repository. */
    List<WorkflowInfo> readWorkflows(String controlRepository);
}
