package org.cao.backend.policy;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.time.Clock;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.regex.Pattern;

/**
 * Orchestrator effective record (specs/control-architecture.md §6.2 steps 3-7 and §6.3). Only the campaign
 * orchestrator role with exact allowed-repositories enrollment is supported; org-wide discovery, a single
 * {@code target_repo} orchestrator, review destinations other than the control repository, standalone
 * workflows and direct operations are rejected explicitly.
 *
 * <p>The wire names of the reference record ({@code candidate_repositories}, {@code worker_workflows},
 * {@code effective_max_repos}, {@code safe_output_mode}, {@code safe_output_repo}, ...) are kept because
 * consumers must treat them as authoritative; §6.3 additionally requires the policy digest, schema version
 * and resolution time, which the reference record omits, so they are added as extra fields.
 */
public final class OrchestratorRecord {
    public static final String POLICY_PATH = ".github/workflows/cao.json";
    private static final Pattern SHA = Pattern.compile("^[0-9a-f]{40}$");
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private OrchestratorRecord() { }

    /**
     * Static, workflow-source-derived inputs of one orchestrator run.
     *
     * @param configuredWorkers worker workflow slugs named by the compiled orchestrator's dispatch declaration
     * @param dispatchMaximum total dispatches the compiled workflow may emit, 1..1000
     * @param safeOutputRepository requested review destination
     */
    public record Inputs(List<String> configuredWorkers, int dispatchMaximum, String safeOutputRepository) { }

    public static ObjectNode build(ControlPolicy policy, ResolutionRequest request, Inputs inputs,
            InventoryReader reader, String workflowSha, Clock clock) {
        if (policy == null || request == null || inputs == null || reader == null || clock == null) {
            throw new PolicyException("policy, request, inputs, inventory reader and clock are required");
        }
        if (request.role() != Role.ORCHESTRATOR) {
            throw new PolicyException("only the orchestrator role is supported");
        }
        if (workflowSha == null || !SHA.matcher(workflowSha).matches()) {
            throw new PolicyException("workflow SHA must be a 40-character lowercase hex commit");
        }
        Resolution resolution = PolicyResolver.resolve(policy, request);
        if (!resolution.authorized()) {
            return denial(resolution, workflowSha, clock);
        }
        ControlPolicy.Campaign campaign = policy.campaigns().get(request.campaign());
        requireInputs(inputs);
        String control = request.controlRepository();
        validateDestination(policy, resolution, inputs.safeOutputRepository());

        List<String> enrolled = enrolledRepositories(policy);
        if (enrolled.size() > policy.inventory().maxScanRepositories()) {
            throw new PolicyException("allowed repositories exceed max-scan-repositories");
        }
        List<RepositoryMetadata> metadata = verifiedMetadata(reader.readEnrolled(enrolled), enrolled);
        InventoryPartition.Selection selection = InventoryPartition.select(metadata, policy.inventory());

        List<ObjectNode> candidates = new ArrayList<>();
        for (RepositoryMetadata repository : selection.candidates()) {
            candidates.add(candidate(repository, candidateMode(campaign, resolution, request, repository)));
        }
        List<WorkflowInfo> installed = reader.readWorkflows(control);
        if (installed == null) {
            throw new InventoryUnavailableException("workflow inventory is unavailable");
        }
        if (inputs.configuredWorkers().isEmpty()) {
            throw new PolicyException("an orchestrator requires at least one configured worker workflow");
        }
        ArrayNode workers = MAPPER.createArrayNode();
        int eligible = 0;
        for (String configured : new LinkedHashSet<>(inputs.configuredWorkers())) {
            ObjectNode worker = worker(campaign, configured, installed);
            eligible += worker.get("eligible").asBoolean() ? 1 : 0;
            workers.add(worker);
        }
        int percentCap = candidates.isEmpty() ? 0
                : (int) Math.max(1, ((long) candidates.size() * resolution.rolloutPercent() + 99) / 100);
        int workersPerTarget = Math.min(eligible, inputs.dispatchMaximum());
        int dispatchCap = workersPerTarget == 0 ? 0 : inputs.dispatchMaximum() / workersPerTarget;
        int effective = Math.min(resolution.maxRepositories(), Math.min(percentCap, dispatchCap));

        ObjectNode node = MAPPER.createObjectNode();
        node.put("authorized", true);
        node.put("reason", "authorized");
        node.put("control_role", "orchestrator");
        node.put("campaign", request.campaign());
        node.put("bundle", request.campaign());
        node.put("worker", "");
        node.put("enabled", true);
        node.put("target_repo", "");
        node.put("organization", control.substring(0, control.indexOf('/')));
        node.put("max_repos", resolution.maxRepositories());
        node.put("max_scan_repos", policy.inventory().maxScanRepositories());
        node.put("dispatch_max", inputs.dispatchMaximum());
        node.put("rollout_percent", resolution.rolloutPercent());
        node.put("effective_max_repos", effective);
        node.put("orchestrator_credits", 0);
        node.put("worker_credits_per_target", 0);
        node.put("monthly_credit_budget", 0);
        node.put("monthly_ai_credits_spent", 0);
        node.put("monthly_ai_credits_remaining", 0);
        node.put("monthly_budget_error", "");
        node.put("monthly_budget_target_cap", effective);
        node.put("safe_output_mode", resolution.mode().wire());
        node.put("safe_output_repo", inputs.safeOutputRepository());
        node.put("repo_source", "allowed_repos");
        node.put("repo_error", "");
        policySource(node, control, workflowSha);
        node.put("inventory_version", selection.version());
        node.put("inventory_repository_count", selection.inventoryCount());
        node.put("cell_count", selection.cellCount());
        node.put("cell_index", selection.cellIndex());
        node.put("cell_repository_count", selection.cellRepositoryCount());
        node.put("batch_size", selection.batchSize());
        node.put("batch_index", selection.batchIndex());
        node.put("batch_count", selection.batchCount());
        node.put("batch_id", selection.batchId());
        node.put("total_repositories_scanned", selection.inventoryCount());
        node.set("candidate_repositories", MAPPER.createArrayNode().addAll(candidates));
        node.set("worker_workflows", workers);
        node.put("activation_ready", true);
        node.put("inventory_status", "complete");
        provenance(node, resolution, workflowSha, clock);
        return node;
    }

    private static ObjectNode denial(Resolution resolution, String workflowSha, Clock clock) {
        ObjectNode node = MAPPER.createObjectNode();
        node.put("authorized", false);
        node.put("reason", resolution.reason());
        node.put("control_role", "orchestrator");
        node.put("campaign", resolution.campaign());
        node.put("worker", "");
        node.put("enabled", false);
        node.put("effective_max_repos", 0);
        node.put("repo_error", "");
        node.putArray("candidate_repositories");
        node.putArray("worker_workflows");
        policySource(node, resolution.controlRepository(), workflowSha);
        provenance(node, resolution, workflowSha, clock);
        return node;
    }

    private static void policySource(ObjectNode node, String control, String workflowSha) {
        ObjectNode source = node.putObject("policy_source");
        source.put("repository", control);
        source.put("path", POLICY_PATH);
        source.put("sha", workflowSha);
    }

    private static void provenance(ObjectNode node, Resolution resolution, String workflowSha, Clock clock) {
        node.put("schema_version", EffectiveRecord.SCHEMA_VERSION);
        node.put("control_repository", resolution.controlRepository());
        node.put("workflow_sha", workflowSha);
        node.put("policy_sha256", resolution.policyDigest());
        node.put("resolved_at", Instant.now(clock).truncatedTo(ChronoUnit.SECONDS).toString());
    }

    private static void requireInputs(Inputs inputs) {
        if (inputs.dispatchMaximum() < 1 || inputs.dispatchMaximum() > 1000) {
            throw new PolicyException("dispatch_max must be an integer from 1 through 1000");
        }
        if (inputs.configuredWorkers() == null || inputs.safeOutputRepository() == null) {
            throw new PolicyException("configured workers and safe_output_repo are required");
        }
    }

    // A review run may only use the control repository as destination: the private-repository check for any
    // other destination needs a remote read this slice does not have, so it is refused rather than assumed.
    private static void validateDestination(ControlPolicy policy, Resolution resolution, String destination) {
        if (!Pattern.matches("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$", destination)) {
            throw new PolicyException("safe_output_repo must use owner/repository form");
        }
        if (!PolicyResolver.ownerAllowed(policy.scope(), resolution.controlRepository(),
                destination.toLowerCase(Locale.ROOT))) {
            throw new PolicyException("safe_output_repo owner is outside control-plane.scope.allowed-owners");
        }
        if (resolution.mode() == Mode.REVIEW && !destination.equalsIgnoreCase(resolution.controlRepository())) {
            throw new PolicyException("review destinations other than the control repository are not supported");
        }
    }

    private static List<String> enrolledRepositories(ControlPolicy policy) {
        List<String> repositories = policy.scope().repositories();
        if (repositories.isEmpty()) {
            throw new PolicyException("inventory requires exact allowed-repositories enrollment");
        }
        return repositories;
    }

    private static List<RepositoryMetadata> verifiedMetadata(List<RepositoryMetadata> metadata, List<String> enrolled) {
        if (metadata == null) {
            throw new InventoryUnavailableException("repository inventory is unavailable");
        }
        Set<String> expected = new HashSet<>();
        enrolled.forEach(name -> expected.add(name.toLowerCase(Locale.ROOT)));
        Set<String> seen = new HashSet<>();
        for (RepositoryMetadata repository : metadata) {
            String name = repository.fullName().toLowerCase(Locale.ROOT);
            if (!expected.contains(name)) {
                throw new PolicyException("inventory returned a repository outside the exact enrollment");
            }
            if (!seen.add(name)) {
                throw new PolicyException("inventory returned an enrolled repository more than once");
            }
        }
        if (seen.size() != expected.size()) {
            throw new InventoryUnavailableException("repository inventory is incomplete");
        }
        return metadata;
    }

    private static Mode candidateMode(ControlPolicy.Campaign campaign, Resolution resolution,
            ResolutionRequest request, RepositoryMetadata repository) {
        Mode target = campaign.targets().get(repository.fullName().toLowerCase(Locale.ROOT));
        if (target == null) {
            return resolution.mode();
        }
        String requested = request.safeOutputMode();
        return requested == null || requested.isEmpty() ? target : target.lesser(Mode.parse(requested, "safe_output_mode"));
    }

    private static ObjectNode candidate(RepositoryMetadata repository, Mode mode) {
        ObjectNode node = MAPPER.createObjectNode();
        node.put("id", repository.id());
        node.put("full_name", repository.fullName());
        node.put("archived", repository.archived());
        node.put("disabled", repository.disabled());
        node.put("private", repository.isPrivate());
        node.put("pushed_at", repository.pushedAt());
        node.put("default_branch", repository.defaultBranch());
        node.put("safe_output_mode", mode.wire());
        return node;
    }

    private static ObjectNode worker(ControlPolicy.Campaign campaign, String configured, List<WorkflowInfo> installed) {
        String path = ".github/workflows/" + configured + ".lock.yml";
        WorkflowInfo match = installed.stream().filter(workflow -> workflow.path().equals(path)).findFirst().orElse(null);
        String workerName = null;
        ControlPolicy.Worker policy = null;
        for (var entry : campaign.workers().entrySet()) {
            if (entry.getValue().workflow().equals(configured)) {
                workerName = entry.getKey();
                policy = entry.getValue();
            }
        }
        boolean enabled = policy != null && policy.enabled();
        boolean active = match != null && match.active();
        String skip = policy == null ? "worker is not part of installed campaign"
                : !enabled ? "worker disabled by control-plane policy"
                : match == null ? "worker workflow unavailable"
                : !active ? "worker workflow disabled" : null;
        ObjectNode node = MAPPER.createObjectNode();
        node.put("configured", configured);
        node.put("matched", match != null);
        node.put("worker", workerName);
        node.put("policy_enabled", enabled);
        node.put("max_mode", policy == null || policy.maxMode() == null ? null : policy.maxMode().wire());
        if (match == null) {
            node.putNull("id");
            node.putNull("name");
            node.putNull("path");
        } else {
            node.put("id", match.id());
            node.put("name", match.name());
            node.put("path", match.path());
        }
        node.put("state", match == null ? "" : match.state());
        node.put("eligible", enabled && match != null && active);
        node.put("skip_reason", skip);
        return node;
    }
}
