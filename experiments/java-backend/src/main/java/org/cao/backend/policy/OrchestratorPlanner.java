package org.cao.backend.policy;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Clock;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.function.Supplier;
import java.util.regex.Pattern;

/**
 * Orchestrator precompute (specs/control-architecture.md §4.4 CAO-EXE-001, §5.3 inventory, §6.2 steps 4-7,
 * §6.3 orchestrator record). Policy is resolved first; evidence adapters are consulted only for an authorized
 * resolution, so an expected denial discovers nothing. The planner selects and describes candidates and
 * workers; it never dispatches. Missing or invalid evidence fails closed with {@link PolicyException}.
 */
public final class OrchestratorPlanner {
    private static final Pattern REPOSITORY = Pattern.compile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$");
    private static final Pattern SHA = Pattern.compile("^[0-9a-f]{40}$");
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private OrchestratorPlanner() { }

    public static ObjectNode plan(ControlPolicy policy, ResolutionRequest request, OrchestratorInputs inputs,
            OrchestratorEvidence evidence, Clock clock) {
        if (policy == null || request == null || inputs == null || evidence == null) {
            throw new PolicyException("policy, request, inputs and evidence are required");
        }
        if (request.role() != Role.ORCHESTRATOR) {
            throw new PolicyException("only orchestrators are planned here");
        }
        if (inputs.workflowSha() == null || !SHA.matcher(inputs.workflowSha()).matches()) {
            throw new PolicyException("workflow SHA must be a 40-character lowercase hex commit");
        }
        Resolution resolution = PolicyResolver.resolve(policy, request);
        if (!resolution.authorized()) {
            return EffectiveRecord.build(policy, resolution, null, inputs.workflowSha(), clock);
        }
        ControlPolicy.Campaign campaign = policy.campaigns().get(request.campaign());
        ControlPolicy.Inventory limits = policy.inventory();
        List<String> owners = owners(policy, request.controlRepository());

        validateDestination(resolution, inputs.safeOutputRepository(), owners, evidence);
        if (policy.scope().repositories().size() > limits.maxScanRepositories()) {
            throw new PolicyException("allowed repositories exceed max-scan-repositories");
        }

        InventoryEvidence inventory = read(() -> evidence.repositories(
                policy.scope(), request.controlRepository(), limits));
        if (inventory == null || !inventory.error().isEmpty()) {
            throw new PolicyException("required repository inventory is unavailable");
        }
        if (!inventory.source().equals(policy.scope().repositories().isEmpty() ? "organization" : "allowed_repos")) {
            throw new PolicyException("inventory source does not match the policy scope");
        }
        List<RepositoryRecord> sorted = unique(inventory.repositories());
        if (sorted.size() > limits.maxScanRepositories()) {
            throw new PolicyException("inventory exceeds max-scan-repositories");
        }
        for (RepositoryRecord repository : sorted) {
            requireInScope(policy.scope(), owners, repository.fullName());
        }
        String version = digest(sorted);
        List<RepositoryRecord> cell = new ArrayList<>();
        for (RepositoryRecord repository : sorted) {
            if (repository.id() % limits.cellCount() == limits.cellIndex()) {
                cell.add(repository);
            }
        }
        int batchCount = (cell.size() + limits.batchSize() - 1) / limits.batchSize();
        if (batchCount > 0 && limits.batchIndex() >= batchCount) {
            throw new PolicyException("batch-index must be smaller than the selected cell batch count");
        }
        int from = (int) Math.min((long) limits.batchIndex() * limits.batchSize(), cell.size());
        int to = (int) Math.min((long) (limits.batchIndex() + 1) * limits.batchSize(), cell.size());
        List<RepositoryRecord> candidates = cell.subList(from, to);

        List<WorkflowRecord> workflows = read(() -> evidence.workflows(request.controlRepository()));
        if (workflows == null) {
            throw new PolicyException("workflow inventory is unavailable");
        }
        ArrayNode workerNodes = MAPPER.createArrayNode();
        int eligible = 0;
        for (String slug : inputs.workerWorkflows()) {
            ObjectNode worker = describeWorker(slug, campaign, workflows);
            eligible += worker.get("eligible").asBoolean() ? 1 : 0;
            workerNodes.add(worker);
        }

        int rollout = resolution.rolloutPercent();
        int percentCap = candidates.isEmpty() ? 0 : (int) Math.max(1, ((long) candidates.size() * rollout + 99) / 100);
        int workersPerTarget = Math.min(eligible, inputs.dispatchMax());
        int dispatchCap = workersPerTarget == 0 ? 0 : inputs.dispatchMax() / workersPerTarget;
        int effective = Math.min(resolution.maxRepositories(), Math.min(percentCap, dispatchCap));

        Mode campaignMode = campaign.mode() != null ? campaign.mode()
                : policy.defaults().mode() != null ? policy.defaults().mode() : Mode.REVIEW;
        Mode requested = request.safeOutputMode() == null || request.safeOutputMode().isEmpty()
                ? null : Mode.parse(request.safeOutputMode(), "safe_output_mode");
        ArrayNode candidateNodes = MAPPER.createArrayNode();
        for (RepositoryRecord repository : candidates) {
            Mode mode = campaign.targets().getOrDefault(repository.fullName().toLowerCase(Locale.ROOT), campaignMode);
            mode = requested == null ? mode : mode.lesser(requested);
            candidateNodes.add(describeCandidate(repository, mode));
        }

        ObjectNode node = EffectiveRecord.base(resolution, inputs.workflowSha(), clock);
        node.put("safe_output_repo", inputs.safeOutputRepository());
        node.put("max_repos", resolution.maxRepositories());
        node.put("max_scan_repos", limits.maxScanRepositories());
        node.put("dispatch_max", inputs.dispatchMax());
        node.put("rollout_percent", rollout);
        node.put("effective_max_repos", effective);
        node.put("repo_source", inventory.source());
        node.put("repo_error", "");
        node.put("inventory_version", version);
        node.put("inventory_repository_count", sorted.size());
        node.put("total_repositories_scanned", sorted.size());
        node.put("cell_count", limits.cellCount());
        node.put("cell_index", limits.cellIndex());
        node.put("cell_repository_count", cell.size());
        node.put("batch_size", limits.batchSize());
        node.put("batch_index", limits.batchIndex());
        node.put("batch_count", batchCount);
        node.put("batch_id", version + ":cell-" + limits.cellIndex() + "-of-" + limits.cellCount()
                + ":batch-" + limits.batchIndex() + "-of-" + batchCount);
        node.set("candidate_repositories", candidateNodes);
        node.set("worker_workflows", workerNodes);
        return node;
    }

    /** Lowercase SHA-256 over the id-ordered canonical repository lines, prefixed {@code sha256:}. */
    static String digest(List<RepositoryRecord> sorted) {
        StringBuilder input = new StringBuilder();
        for (RepositoryRecord repository : sorted) {
            input.append(repository.canonicalJson()).append('\n');
        }
        try {
            return "sha256:" + HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256")
                    .digest(input.toString().getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    private static List<RepositoryRecord> unique(List<RepositoryRecord> repositories) {
        Map<Long, RepositoryRecord> byId = new LinkedHashMap<>();
        for (RepositoryRecord repository : repositories) {
            byId.put(repository.id(), repository);
        }
        List<RepositoryRecord> sorted = new ArrayList<>(byId.values());
        sorted.sort(Comparator.comparingLong(RepositoryRecord::id));
        return sorted;
    }

    private static ObjectNode describeCandidate(RepositoryRecord repository, Mode mode) {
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

    private static ObjectNode describeWorker(String slug, ControlPolicy.Campaign campaign,
            List<WorkflowRecord> workflows) {
        Map.Entry<String, ControlPolicy.Worker> declared = campaign.workers().entrySet().stream()
                .filter(entry -> entry.getValue().workflow().equals(slug)).findFirst().orElse(null);
        WorkflowRecord match = workflows.stream()
                .filter(workflow -> (".github/workflows/" + slug + ".lock.yml").equals(workflow.path()))
                .findFirst().orElse(null);
        boolean enabled = declared != null && declared.getValue().enabled();
        boolean active = match != null && (match.state() == null || !match.state().startsWith("disabled"));
        String skip = declared == null ? "worker is not part of installed campaign"
                : !enabled ? "worker disabled by control-plane policy"
                : match == null ? "worker workflow unavailable"
                : !active ? "worker workflow disabled" : null;
        ObjectNode node = MAPPER.createObjectNode();
        node.put("configured", slug);
        node.put("matched", match != null);
        node.put("worker", declared == null ? null : declared.getKey());
        node.put("policy_enabled", enabled);
        node.put("max_mode", declared == null || declared.getValue().maxMode() == null
                ? null : declared.getValue().maxMode().wire());
        if (match == null) {
            node.putNull("id");
            node.putNull("name");
            node.putNull("path");
        } else {
            node.put("id", match.id());
            node.put("name", match.name());
            node.put("path", match.path());
        }
        node.put("state", match == null || match.state() == null ? "" : match.state());
        node.put("eligible", skip == null);
        node.put("skip_reason", skip);
        return node;
    }

    private static void validateDestination(Resolution resolution, String destination, List<String> owners,
            OrchestratorEvidence evidence) {
        if (destination == null || !REPOSITORY.matcher(destination).matches()) {
            throw new PolicyException("safe_output_repo must use owner/repository form");
        }
        String owner = destination.substring(0, destination.indexOf('/'));
        if (owners.stream().noneMatch(candidate -> candidate.equalsIgnoreCase(owner))) {
            throw new PolicyException("safe_output_repo owner is outside control-plane.scope.allowed-owners");
        }
        if (resolution.mode() == Mode.LIVE || destination.equalsIgnoreCase(resolution.controlRepository())) {
            return;
        }
        RepositoryRecord repository = read(() -> evidence.repository(destination));
        if (repository == null || !repository.fullName().equalsIgnoreCase(destination)) {
            throw new PolicyException("review safe_output_repo must be accessible");
        }
        if (!repository.isPrivate()) {
            throw new PolicyException("non-central review safe_output_repo must be private");
        }
    }

    private static void requireInScope(ControlPolicy.Scope scope, List<String> owners, String fullName) {
        String normalized = fullName.toLowerCase(Locale.ROOT);
        String owner = normalized.substring(0, normalized.indexOf('/'));
        if (owners.stream().noneMatch(candidate -> candidate.equalsIgnoreCase(owner))) {
            throw new PolicyException("inventory contains a repository outside the allowed owners");
        }
        if (!scope.repositories().isEmpty()
                && scope.repositories().stream().noneMatch(candidate -> candidate.equalsIgnoreCase(normalized))) {
            throw new PolicyException("inventory contains a repository outside the allowed repositories");
        }
    }

    private static List<String> owners(ControlPolicy policy, String controlRepository) {
        return policy.scope().owners().isEmpty()
                ? List.of(controlRepository.substring(0, controlRepository.indexOf('/')))
                : policy.scope().owners();
    }

    /** Adapter failures are reported without their message, which may carry untrusted or secret text. */
    private static <T> T read(Supplier<T> reader) {
        try {
            return reader.get();
        } catch (PolicyException e) {
            throw e;
        } catch (RuntimeException e) {
            throw new PolicyException("required evidence is unavailable");
        }
    }
}
