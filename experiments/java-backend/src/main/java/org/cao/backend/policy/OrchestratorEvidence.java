package org.cao.backend.policy;

import java.util.List;

/**
 * Read-only evidence an orchestrator needs after policy authorization. Implementations belong to adapters;
 * the planner calls them only for an authorized resolution, so an expected denial performs no discovery.
 */
public interface OrchestratorEvidence {
    /**
     * Bounded repository inventory. With a non-empty {@code allowed-repositories} scope an adapter reads exactly
     * those repositories; otherwise it lists the control repository owner, never more than
     * {@code limits.maxScanRepositories()}.
     */
    InventoryEvidence repositories(ControlPolicy.Scope scope, String controlRepository, ControlPolicy.Inventory limits);

    /** Actions workflows of the control repository. */
    List<WorkflowRecord> workflows(String controlRepository);

    /** Metadata of one repository, used to verify a non-central review destination. */
    RepositoryRecord repository(String fullName);
}
