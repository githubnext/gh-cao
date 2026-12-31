package org.cao.backend.policy;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.time.Clock;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.Locale;
import java.util.Optional;
import java.util.regex.Pattern;

/**
 * Standalone workflow precompute (specs/control-architecture.md CAO-EXE-005, §4.5, §6.3): identity match,
 * deterministic partition, archived/disabled exclusion, {@code max-repositories} and {@code rollout-percent}
 * caps, per-target mode and destination validation. Inventory and destination evidence come from caller-owned
 * adapters; this class makes no remote request and never discovers repositories itself.
 */
public final class StandaloneAdmission {
    private static final Pattern SHA = Pattern.compile("^[0-9a-f]{40,64}$");
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private StandaloneAdmission() { }

    /**
     * @return the effective record; an expected denial yields a denial record with no candidates
     * @throws PolicyException for every fatal condition, including unavailable or inconsistent evidence
     */
    public static ObjectNode admit(ControlPolicy policy, ResolutionRequest request, StandaloneContext context,
            InventoryEvidence evidence, ReviewDestinations destinations, Clock clock) {
        if (request == null || request.role() != Role.STANDALONE) {
            throw new PolicyException("standalone admission requires a standalone request");
        }
        if (context == null || evidence == null || destinations == null) {
            throw new PolicyException("standalone admission requires context, inventory and destination evidence");
        }
        Resolution resolution = PolicyResolver.resolve(policy, request);
        if (!resolution.authorized()) {
            return record(policy, resolution, context, null, 0, clock, evidence);
        }
        requireIdentity(request, context);
        if (notBlank(context.correlationId()) || notBlank(context.centralRepository())
                || notBlank(context.controlPlaneRunUrl())) {
            throw new PolicyException("standalone workflows must not carry a dispatcher envelope");
        }
        if (context.workflowSha() == null || !SHA.matcher(context.workflowSha()).matches()) {
            throw new PolicyException("workflow SHA must be a lowercase hex commit");
        }
        String control = request.controlRepository();
        String reviewRepository = notBlank(context.safeOutputRepository()) ? context.safeOutputRepository() : control;
        if (!reviewRepository.matches("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$")) {
            throw new PolicyException("safe_output_repo must use owner/repository form");
        }
        PolicyResolver.validateOwner(policy.scope(), control, reviewRepository, "safe_output_repo");

        ControlPolicy.Inventory inventory = policy.inventory();
        checkEvidence(policy, request, evidence, inventory);
        InventoryPartition.Selection selection =
                InventoryPartition.select(evidence.repositories(), inventory, request.targetRepository() != null);
        List<RepositoryRecord> candidates = selection.candidates().stream()
                .filter(repository -> !repository.archived() && !repository.disabled()).toList();
        int percentCap = candidates.isEmpty() ? 0
                : Math.max(1, (candidates.size() * resolution.rolloutPercent() + 99) / 100);
        int maximum = Math.min(resolution.maxRepositories(), percentCap);
        List<RepositoryRecord> admitted = candidates.subList(0, Math.min(maximum, candidates.size()));

        ArrayNode nodes = MAPPER.createArrayNode();
        for (RepositoryRecord repository : admitted) {
            PolicyResolver.validateScope(policy.scope(), control, repository.fullName());
            Mode mode = resolution.targetModes().getOrDefault(repository.fullName().toLowerCase(Locale.ROOT),
                    resolution.mode());
            String destination = mode == Mode.LIVE ? repository.fullName() : reviewRepository;
            validateDestination(mode, destination, repository.fullName(), control, destinations);
            ObjectNode node = nodes.addObject();
            node.put("id", repository.id());
            node.put("full_name", repository.fullName());
            node.put("archived", repository.archived());
            node.put("disabled", repository.disabled());
            node.put("private", repository.isPrivate());
            node.put("pushed_at", repository.pushedAt());
            node.put("default_branch", repository.defaultBranch());
            node.put("safe_output_mode", mode.wire());
            node.put("safe_output_repo", destination);
        }
        ObjectNode result = record(policy, resolution, context, selection, maximum, clock, evidence);
        result.put("safe_output_repo", reviewRepository);
        result.set("candidate_repositories", nodes);
        return result;
    }

    private static void requireIdentity(ResolutionRequest request, StandaloneContext context) {
        String reference = request.controlRepository() + "/.github/workflows/" + request.workflow() + ".lock.yml@";
        if (context.workflowRef() == null || !context.workflowRef().startsWith(reference)
                || context.workflowRef().length() == reference.length()) {
            throw new PolicyException("standalone workflow identity must match GITHUB_WORKFLOW_REF");
        }
    }

    private static void checkEvidence(ControlPolicy policy, ResolutionRequest request, InventoryEvidence evidence,
            ControlPolicy.Inventory inventory) {
        if (!evidence.error().isEmpty()) {
            throw new PolicyException("standalone inventory unavailable: " + evidence.error());
        }
        List<String> allowed = policy.scope().repositories();
        if (allowed.size() > inventory.maxScanRepositories()) {
            throw new PolicyException("allowed repos exceed max_scan_repos");
        }
        if (evidence.repositories().size() > inventory.maxScanRepositories()) {
            throw new PolicyException("inventory exceeds max-scan-repositories");
        }
        if (request.targetRepository() != null) {
            if (evidence.source() != InventoryEvidence.Source.TARGET_REPO || evidence.repositories().size() != 1
                    || !evidence.repositories().get(0).fullName().equalsIgnoreCase(request.targetRepository())) {
                throw new PolicyException("inventory must contain exactly the enrolled target_repo");
            }
        } else if (!allowed.isEmpty()) {
            if (evidence.source() != InventoryEvidence.Source.ALLOWED_REPOS
                    || evidence.repositories().size() != allowed.size()
                    || !evidence.repositories().stream().map(r -> r.fullName().toLowerCase(Locale.ROOT)).toList()
                            .containsAll(allowed.stream().map(a -> a.toLowerCase(Locale.ROOT)).toList())) {
                throw new PolicyException("inventory must contain exactly the allowed repositories");
            }
        } else if (evidence.source() != InventoryEvidence.Source.ORGANIZATION) {
            throw new PolicyException("inventory source does not match the policy scope");
        }
    }

    private static void validateDestination(Mode mode, String destination, String target, String control,
            ReviewDestinations destinations) {
        if (mode == Mode.LIVE) {
            if (!destination.equalsIgnoreCase(target)) {
                throw new PolicyException("live standalone safe_output_repo must equal target_repo");
            }
            return;
        }
        if (destination.equalsIgnoreCase(target) && !destination.equalsIgnoreCase(control)) {
            throw new PolicyException("review safe_output_repo must differ from target_repo");
        }
        if (destination.equalsIgnoreCase(control)) {
            return;
        }
        Optional<Boolean> isPrivate = destinations.isPrivate(destination);
        if (isPrivate == null || isPrivate.isEmpty()) {
            throw new PolicyException("review safe_output_repo must be accessible");
        }
        if (!isPrivate.get()) {
            throw new PolicyException("non-central review safe_output_repo must be private");
        }
    }

    private static ObjectNode record(ControlPolicy policy, Resolution resolution, StandaloneContext context,
            InventoryPartition.Selection selection, int effectiveMax, Clock clock,
            InventoryEvidence evidence) {
        ObjectNode node = MAPPER.createObjectNode();
        node.put("schema_version", EffectiveRecord.SCHEMA_VERSION);
        node.put("authorized", resolution.authorized());
        node.put("reason", resolution.reason());
        node.put("control_role", "standalone");
        node.put("workflow", resolution.workflow());
        node.put("campaign", "");
        node.put("worker", "");
        node.put("enabled", resolution.authorized());
        node.put("control_repository", resolution.controlRepository());
        node.put("workflow_sha", context.workflowSha());
        node.put("policy_sha256", resolution.policyDigest());
        node.put("resolved_at", Instant.now(clock).truncatedTo(ChronoUnit.SECONDS).toString());
        node.put("safe_output_mode", resolution.mode().wire());
        node.put("target_repo", resolution.targetRepository() == null ? "" : resolution.targetRepository());
        node.put("max_repos", resolution.maxRepositories());
        node.put("rollout_percent", resolution.rolloutPercent());
        node.put("effective_max_repos", effectiveMax);
        if (selection != null) {
            node.put("repo_source", evidence.source().wire());
            node.put("repo_error", "");
            node.put("inventory_version", selection.inventoryVersion());
            node.put("inventory_repository_count", selection.inventoryRepositoryCount());
            node.put("cell_count", selection.cellCount());
            node.put("cell_index", selection.cellIndex());
            node.put("cell_repository_count", selection.cellRepositoryCount());
            node.put("batch_size", selection.batchSize());
            node.put("batch_index", selection.batchIndex());
            node.put("batch_count", selection.batchCount());
            node.put("batch_id", selection.batchId());
            node.put("total_repositories_scanned", selection.inventoryRepositoryCount());
        }
        node.putArray("candidate_repositories");
        node.putArray("worker_workflows");
        return node;
    }

    private static boolean notBlank(String value) {
        return value != null && !value.isEmpty();
    }
}
