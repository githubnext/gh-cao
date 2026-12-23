package org.cao.backend.policy;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.time.Clock;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.regex.Pattern;

/**
 * Builds the derived effective record of specs/control-architecture.md §6.3 for workers and for denied
 * orchestrators. Authorized orchestrator records need inventory and come from {@link OrchestratorPlanner};
 * standalone records are not implemented.
 */
public final class EffectiveRecord {
    public static final int SCHEMA_VERSION = 1;
    private static final Pattern SHA = Pattern.compile("^[0-9a-f]{40}$");
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private EffectiveRecord() { }

    public static ObjectNode build(ControlPolicy policy, Resolution resolution, DispatchEnvelope parent,
            String workflowSha, Clock clock) {
        if (resolution.role() == Role.ORCHESTRATOR) {
            if (resolution.authorized()) {
                throw new PolicyException("an authorized orchestrator record requires OrchestratorPlanner");
            }
            return base(resolution, workflowSha, clock);
        }
        if (resolution.authorized() && parent == null) {
            throw new PolicyException("an authorized worker record requires the dispatch envelope");
        }
        ObjectNode node = base(resolution, workflowSha, clock);
        ControlPolicy.Worker worker = policy.campaigns().get(resolution.campaign()) == null ? null
                : policy.campaigns().get(resolution.campaign()).workers().get(resolution.worker());
        node.put("worker_enabled", worker != null && worker.enabled());
        node.put("worker_max_mode", worker == null || worker.maxMode() == null ? "" : worker.maxMode().wire());
        if (resolution.authorized()) {
            ObjectNode envelope = node.putObject("dispatch_envelope");
            envelope.put("mode", parent.mode().wire());
            envelope.put("max_repositories", parent.maxRepositories());
            envelope.put("rollout_percent", parent.rolloutPercent());
            envelope.put("policy_sha256", parent.policyDigest());
        }
        node.putArray("candidate_repositories");
        node.putArray("worker_workflows");
        return node;
    }

    /** Fields every role shares; an orchestrator has neither a worker nor a single target. */
    static ObjectNode base(Resolution resolution, String workflowSha, Clock clock) {
        if (workflowSha == null || !SHA.matcher(workflowSha).matches()) {
            throw new PolicyException("workflow SHA must be a 40-character lowercase hex commit");
        }
        boolean orchestrator = resolution.role() == Role.ORCHESTRATOR;
        ObjectNode node = MAPPER.createObjectNode();
        node.put("schema_version", SCHEMA_VERSION);
        node.put("authorized", resolution.authorized());
        node.put("reason", resolution.reason());
        node.put("control_role", orchestrator ? "orchestrator" : "worker");
        node.put("campaign", resolution.campaign());
        node.put("worker", orchestrator ? "" : resolution.worker());
        node.put("target_repo", orchestrator ? "" : resolution.targetRepository());
        node.put("safe_output_mode", resolution.mode().wire());
        node.put("safe_output_repo", resolution.authorized() && !orchestrator ? resolution.targetRepository() : "");
        node.put("control_repository", resolution.controlRepository());
        node.put("workflow_sha", workflowSha);
        node.put("policy_sha256", resolution.policyDigest());
        node.put("effective_max_repos", resolution.maxRepositories());
        node.put("effective_rollout_percent", resolution.rolloutPercent());
        node.put("resolved_at", Instant.now(clock).truncatedTo(ChronoUnit.SECONDS).toString());
        if (orchestrator && !resolution.authorized()) {
            node.putArray("candidate_repositories");
            node.putArray("worker_workflows");
        }
        return node;
    }
}
