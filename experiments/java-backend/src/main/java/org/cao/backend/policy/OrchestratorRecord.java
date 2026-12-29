package org.cao.backend.policy;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.time.Clock;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.regex.Pattern;

/**
 * Authorized orchestrator effective record (specs/control-architecture.md §6.3, T-RES-007, CAO-EXE-001):
 * inventory version and batch identity, configured and effective caps, discovery status, bounded candidate
 * repositories and eligible worker workflows with skip reasons. The orchestrator is the rollout decision point;
 * this builder admits no repository outside the exact owner/repository scope.
 */
public final class OrchestratorRecord {
    private static final Pattern SHA = Pattern.compile("^[0-9a-f]{40}$");
    private static final Pattern REPOSITORY = Pattern.compile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$");
    private static final Pattern SLUG = Pattern.compile("^[a-z0-9]+(?:-[a-z0-9]+)*$");
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private OrchestratorRecord() { }

    public static ObjectNode build(ControlPolicy policy, ResolutionRequest request, Resolution resolution,
            OrchestratorEvidence evidence, String workflowSha, Clock clock) {
        if (resolution.role() != Role.ORCHESTRATOR || !resolution.authorized()) {
            throw new PolicyException("an orchestrator record requires an authorized orchestrator resolution");
        }
        if (request.role() != Role.ORCHESTRATOR || !request.campaign().equals(resolution.campaign())) {
            throw new PolicyException("request and resolution identities differ");
        }
        if (workflowSha == null || !SHA.matcher(workflowSha).matches()) {
            throw new PolicyException("workflow SHA must be a 40-character lowercase hex commit");
        }
        if (evidence.dispatchMaximum() < 1 || evidence.dispatchMaximum() > 1000) {
            throw new PolicyException("dispatch_max must be an integer from 1 through 1000");
        }
        ControlPolicy.Campaign campaign = policy.campaigns().get(resolution.campaign());
        if (campaign == null || !policy.digest().equals(resolution.policyDigest())) {
            throw new PolicyException("resolution does not belong to this policy");
        }
        String output = evidence.safeOutputRepository();
        if (output == null || !REPOSITORY.matcher(output).matches()) {
            throw new PolicyException("safe_output_repo must use owner/repository form");
        }
        PolicyResolver.validateScope(new ControlPolicy.Scope(policy.scope().owners(), List.of()),
                resolution.controlRepository(), output);

        boolean exactEnrollment = !policy.scope().repositories().isEmpty();
        List<RepositoryMetadata> discovered = evidence.inventory().repositories();
        if (discovered.size() > policy.inventory().maxScanRepositories()) {
            throw new PolicyException("inventory exceeds max-scan-repositories; it cannot execute partially");
        }
        validateInventoryScope(policy, resolution.controlRepository(), discovered, exactEnrollment,
                evidence.inventory().error().isEmpty());

        InventoryPartition partition = InventoryPartition.of(policy.inventory(), discovered);
        ArrayNode candidates = MAPPER.createArrayNode();
        for (RepositoryMetadata repository : partition.candidates()) {
            candidates.add(candidate(repository, campaign, request, resolution));
        }
        validateReviewDestination(resolution, evidence, candidates);

        ArrayNode workers = MAPPER.createArrayNode();
        int eligible = workerWorkflows(campaign, evidence, workers);
        int candidateCount = partition.candidates().size();
        int percentCap = candidateCount == 0 ? 0
                : Math.max(1, (int) (((long) candidateCount * resolution.rolloutPercent() + 99) / 100));
        int workersPerTarget = Math.min(eligible, evidence.dispatchMaximum());
        int dispatchCap = workersPerTarget == 0 ? 0 : evidence.dispatchMaximum() / workersPerTarget;
        int effective = Math.min(resolution.maxRepositories(), Math.min(percentCap, dispatchCap));

        ObjectNode node = MAPPER.createObjectNode();
        node.put("schema_version", EffectiveRecord.SCHEMA_VERSION);
        node.put("authorized", true);
        node.put("reason", resolution.reason());
        node.put("control_role", "orchestrator");
        node.put("campaign", resolution.campaign());
        node.put("worker", "");
        node.put("target_repo", "");
        node.put("enabled", true);
        node.put("safe_output_mode", resolution.mode().wire());
        node.put("safe_output_repo", output);
        node.put("control_repository", resolution.controlRepository());
        node.put("organization", resolution.controlRepository().substring(0, resolution.controlRepository().indexOf('/')));
        node.put("workflow_sha", workflowSha);
        node.put("policy_sha256", resolution.policyDigest());
        node.put("resolved_at", Instant.now(clock).truncatedTo(ChronoUnit.SECONDS).toString());
        node.put("max_repos", resolution.maxRepositories());
        node.put("max_scan_repos", policy.inventory().maxScanRepositories());
        node.put("dispatch_max", evidence.dispatchMaximum());
        node.put("rollout_percent", resolution.rolloutPercent());
        node.put("effective_max_repos", effective);
        node.put("effective_rollout_percent", resolution.rolloutPercent());
        node.put("repo_source", exactEnrollment ? "allowed_repos" : "organization");
        node.put("repo_error", evidence.inventory().error());
        node.put("repository_discovery", evidence.inventory().error().isEmpty() ? "complete" : "unavailable");
        node.put("inventory_version", partition.version());
        node.put("inventory_repository_count", partition.inventoryRepositoryCount());
        node.put("total_repositories_scanned", partition.inventoryRepositoryCount());
        node.put("cell_count", partition.cellCount());
        node.put("cell_index", partition.cellIndex());
        node.put("cell_repository_count", partition.cellRepositoryCount());
        node.put("batch_size", partition.batchSize());
        node.put("batch_index", partition.batchIndex());
        node.put("batch_count", partition.batchCount());
        node.put("batch_id", partition.batchId());
        node.set("candidate_repositories", candidates);
        node.set("worker_workflows", workers);
        return node;
    }

    private static void validateInventoryScope(ControlPolicy policy, String control,
            List<RepositoryMetadata> discovered, boolean exactEnrollment, boolean complete) {
        ControlPolicy.Scope scope = policy.scope();
        Set<String> seen = new HashSet<>();
        for (RepositoryMetadata repository : discovered) {
            PolicyResolver.validateScope(scope, control, repository.fullName());
            seen.add(repository.fullName().toLowerCase(Locale.ROOT));
        }
        if (exactEnrollment && complete) {
            Set<String> enrolled = new HashSet<>();
            scope.repositories().forEach(name -> enrolled.add(name.toLowerCase(Locale.ROOT)));
            if (!enrolled.equals(seen)) {
                throw new PolicyException("inventory does not match exact allowed-repositories enrollment");
            }
        }
    }

    private static ObjectNode candidate(RepositoryMetadata repository, ControlPolicy.Campaign campaign,
            ResolutionRequest request, Resolution resolution) {
        Mode mode = campaign.targets().getOrDefault(repository.fullName().toLowerCase(Locale.ROOT), resolution.mode());
        if (request.safeOutputMode() != null && !request.safeOutputMode().isEmpty()) {
            mode = mode.lesser(Mode.parse(request.safeOutputMode(), "safe_output_mode"));
        }
        ObjectNode node = MAPPER.createObjectNode();
        node.put("id", repository.id());
        node.put("full_name", repository.fullName());
        node.put("archived", repository.archived());
        node.put("disabled", repository.disabled());
        node.put("private", repository.isPrivate());
        if (repository.pushedAt() == null) {
            node.putNull("pushed_at");
        } else {
            node.put("pushed_at", repository.pushedAt());
        }
        if (repository.defaultBranch() == null) {
            node.putNull("default_branch");
        } else {
            node.put("default_branch", repository.defaultBranch());
        }
        node.put("safe_output_mode", mode.wire());
        return node;
    }

    private static void validateReviewDestination(Resolution resolution, OrchestratorEvidence evidence,
            ArrayNode candidates) {
        String output = evidence.safeOutputRepository().toLowerCase(Locale.ROOT);
        String control = resolution.controlRepository().toLowerCase(Locale.ROOT);
        if (resolution.mode() != Mode.REVIEW) {
            return;
        }
        for (var candidate : candidates) {
            if (output.equals(candidate.get("full_name").asText().toLowerCase(Locale.ROOT))
                    && !output.equals(control) && "review".equals(candidate.get("safe_output_mode").asText())) {
                throw new PolicyException("review safe_output_repo must differ from target_repo");
            }
        }
        if (!output.equals(control) && evidence.verifiedPrivateReviewRepositories().stream()
                .noneMatch(name -> name.equalsIgnoreCase(output))) {
            throw new PolicyException("non-central review safe_output_repo must be verified private");
        }
    }

    private static int workerWorkflows(ControlPolicy.Campaign campaign, OrchestratorEvidence evidence, ArrayNode out) {
        if (evidence.configuredWorkflows().isEmpty()) {
            throw new PolicyException("an orchestrator must declare at least one worker workflow");
        }
        int eligible = 0;
        Set<String> seen = new HashSet<>();
        for (String configured : evidence.configuredWorkflows()) {
            if (configured == null || !SLUG.matcher(configured).matches() || !seen.add(configured)) {
                throw new PolicyException("configured worker workflows must be unique kebab-case slugs");
            }
            var policyEntry = campaign.workers().entrySet().stream()
                    .filter(entry -> entry.getValue().workflow().equals(configured)).findFirst().orElse(null);
            String path = ".github/workflows/" + configured + ".lock.yml";
            var match = evidence.installedWorkflows().stream()
                    .filter(workflow -> path.equals(workflow.path())).findFirst().orElse(null);
            boolean enabled = policyEntry != null && policyEntry.getValue().enabled();
            boolean active = match != null && (match.state() == null || !match.state().startsWith("disabled"));
            boolean isEligible = enabled && match != null && active;
            String skip = policyEntry == null ? "worker is not part of installed campaign"
                    : !enabled ? "worker disabled by control-plane policy"
                    : match == null ? "worker workflow unavailable"
                    : !active ? "worker workflow disabled" : null;
            ObjectNode node = MAPPER.createObjectNode();
            node.put("configured", configured);
            node.put("matched", match != null);
            if (policyEntry == null) {
                node.putNull("worker");
                node.putNull("max_mode");
            } else {
                node.put("worker", policyEntry.getKey());
                if (policyEntry.getValue().maxMode() == null) {
                    node.putNull("max_mode");
                } else {
                    node.put("max_mode", policyEntry.getValue().maxMode().wire());
                }
            }
            node.put("policy_enabled", enabled);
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
            node.put("eligible", isEligible);
            if (skip == null) {
                node.putNull("skip_reason");
            } else {
                node.put("skip_reason", skip);
            }
            out.add(node);
            if (isEligible) {
                eligible++;
            }
        }
        return eligible;
    }
}
