package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.node.ObjectNode;
import java.nio.charset.StandardCharsets;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.List;
import java.util.Set;
import org.cao.backend.policy.OrchestratorEvidence.InstalledWorkflow;
import org.cao.backend.policy.OrchestratorEvidence.InventoryEvidence;
import org.junit.jupiter.api.Test;

class OrchestratorRecordTest {
    private static final String CONTROL = "acme/control";
    private static final String SHA = "0123456789abcdef0123456789abcdef01234567";
    private static final Clock CLOCK = Clock.fixed(Instant.parse("2026-01-02T03:04:05Z"), ZoneOffset.UTC);
    private static final ResolutionRequest REQUEST =
            new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "dep", null, null, null, null, null);
    private static final String WORKERS = "\"workers\":{\"planner\":{\"workflow\":\"dep-planner\"},"
            + "\"off\":{\"workflow\":\"dep-off\",\"enabled\":false,\"max-mode\":\"live\"}}";

    private static ControlPolicy policy(String control) {
        return PolicyParser.parse(("{\"version\":1,\"control-plane\":" + control + "}").getBytes(StandardCharsets.UTF_8));
    }

    private static ControlPolicy open(String inventory, String campaignExtras) {
        return policy("{\"inventory\":" + inventory + ",\"campaigns\":{\"dep\":{" + campaignExtras + WORKERS + "}}}");
    }

    private static RepositoryMetadata repo(long id, String name) {
        return new RepositoryMetadata(id, name, false, false, true, "2026-01-02T03:04:05Z", "main");
    }

    private static List<RepositoryMetadata> repos(int count) {
        List<RepositoryMetadata> list = new ArrayList<>();
        for (int i = 1; i <= count; i++) {
            list.add(repo(i, "acme/r" + i));
        }
        return list;
    }

    private static OrchestratorEvidence evidence(List<RepositoryMetadata> repositories, int dispatchMax) {
        return new OrchestratorEvidence(CONTROL, dispatchMax, new InventoryEvidence(repositories, ""),
                List.of("dep-planner", "dep-off", "dep-missing"),
                List.of(new InstalledWorkflow(11, "Planner", ".github/workflows/dep-planner.lock.yml", "active"),
                        new InstalledWorkflow(12, "Off", ".github/workflows/dep-off.lock.yml", "active")),
                Set.of());
    }

    private static ObjectNode build(ControlPolicy policy, ResolutionRequest request, OrchestratorEvidence evidence) {
        return OrchestratorRecord.build(policy, request, PolicyResolver.resolve(policy, request), evidence, SHA, CLOCK);
    }

    // Vectors produced by the reference resolver's inventoryDigest (control.mjs) over these exact rows.
    @Test
    void inventoryVersionMatchesReferenceDigest() {
        List<RepositoryMetadata> rows = List.of(
                new RepositoryMetadata(30, "acme/web", false, false, true, "2026-01-02T03:04:05Z", "main"),
                new RepositoryMetadata(7, "acme/api.v2", true, false, false, null,
                        "feat/\u00e9\u2028\"q\"\\\u0001\u007f\ud800"),
                new RepositoryMetadata(12, "acme/docs", false, true, true, "2025-12-31T23:59:59Z", null));
        assertEquals("sha256:56eb56ccb53a8e0ba9f88f2df9ef4e5200a5ecf7ed76682c66987911a1799b21",
                InventoryPartition.of(ControlPolicy.Inventory.DEFAULT, rows).version());
        assertEquals("sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
                InventoryPartition.of(ControlPolicy.Inventory.DEFAULT, List.of()).version());
    }

    @Test
    void partitionIsDeterministicAndOrderIndependent() {
        List<RepositoryMetadata> forward = repos(10);
        List<RepositoryMetadata> reversed = new ArrayList<>(forward);
        java.util.Collections.reverse(reversed);
        reversed.add(forward.get(0));
        ControlPolicy.Inventory inventory = new ControlPolicy.Inventory(1000, 2, 1, 2, 1);
        InventoryPartition a = InventoryPartition.of(inventory, forward);
        InventoryPartition b = InventoryPartition.of(inventory, reversed);
        assertEquals(a, b);
        assertEquals(10, a.inventoryRepositoryCount());
        assertEquals(5, a.cellRepositoryCount());
        assertEquals(3, a.batchCount());
        assertEquals(List.of(5L, 7L), a.candidates().stream().map(RepositoryMetadata::id).toList());
        assertEquals(a.version() + ":cell-1-of-2:batch-1-of-3", a.batchId());
    }

    @Test
    void batchIndexBeyondCellFailsClosed() {
        assertThrows(PolicyException.class, () -> InventoryPartition.of(
                new ControlPolicy.Inventory(1000, 1, 0, 5, 2), repos(5)));
        assertEquals(0, InventoryPartition.of(new ControlPolicy.Inventory(1000, 1, 0, 5, 0), List.of()).batchCount());
    }

    @Test
    void parsesInventoryAndRejectsInvalidCeilings() {
        ControlPolicy parsed = policy("{\"inventory\":{\"cell-count\":4,\"cell-index\":3,\"batch-size\":10}}");
        assertEquals(new ControlPolicy.Inventory(1000, 4, 3, 10, 0), parsed.inventory());
        for (String bad : new String[] {
            "{\"cell-count\":2,\"cell-index\":2}", "{\"cell-count\":0}", "{\"batch-size\":100001}",
            "{\"max-scan-repositories\":0}", "{\"batch-index\":-1}", "{\"unknown\":1}", "[]"}) {
            assertThrows(PolicyException.class, () -> policy("{\"inventory\":" + bad + "}"), bad);
        }
    }

    @Test
    void authorizedRecordCarriesRoleSpecificFieldsAndCaps() {
        ControlPolicy p = open("{\"max-scan-repositories\":50}", "\"max-repositories\":8,\"rollout-percent\":50,");
        ObjectNode record = build(p, REQUEST, evidence(repos(5), 4));
        assertTrue(record.get("authorized").asBoolean());
        assertEquals("orchestrator", record.get("control_role").asText());
        assertEquals("review", record.get("safe_output_mode").asText());
        assertEquals(CONTROL, record.get("safe_output_repo").asText());
        assertEquals(SHA, record.get("workflow_sha").asText());
        assertEquals(p.digest(), record.get("policy_sha256").asText());
        assertEquals(1, record.get("schema_version").asInt());
        assertEquals("2026-01-02T03:04:05Z", record.get("resolved_at").asText());
        assertEquals(8, record.get("max_repos").asInt());
        assertEquals(50, record.get("max_scan_repos").asInt());
        assertEquals(50, record.get("rollout_percent").asInt());
        // 5 candidates * 50% rounds up to 3; one eligible worker leaves dispatch cap 4; policy cap 8.
        assertEquals(3, record.get("effective_max_repos").asInt());
        assertEquals(5, record.get("candidate_repositories").size());
        assertTrue(record.get("inventory_version").asText().startsWith("sha256:"));
        assertTrue(record.get("batch_id").asText().endsWith(":cell-0-of-1:batch-0-of-1"));
        assertEquals("organization", record.get("repo_source").asText());
        assertEquals("", record.get("repo_error").asText());
        assertEquals("review", record.get("candidate_repositories").get(0).get("safe_output_mode").asText());
    }

    @Test
    void workerWorkflowsReportEligibilityAndSkipReasons() {
        ObjectNode record = build(open("{}", ""), REQUEST, evidence(repos(2), 2));
        var workers = record.get("worker_workflows");
        assertEquals(3, workers.size());
        assertTrue(workers.get(0).get("eligible").asBoolean());
        assertEquals("planner", workers.get(0).get("worker").asText());
        assertEquals("worker disabled by control-plane policy", workers.get(1).get("skip_reason").asText());
        assertEquals("live", workers.get(1).get("max_mode").asText());
        assertFalse(workers.get(2).get("eligible").asBoolean());
        assertEquals("worker is not part of installed campaign", workers.get(2).get("skip_reason").asText());
        assertTrue(workers.get(2).get("id").isNull());
    }

    @Test
    void disabledInstalledWorkflowAndNoEligibleWorkersAdmitNothing() {
        OrchestratorEvidence base = evidence(repos(3), 2);
        OrchestratorEvidence disabled = new OrchestratorEvidence(CONTROL, 2, base.inventory(), base.configuredWorkflows(),
                List.of(new InstalledWorkflow(11, "Planner", ".github/workflows/dep-planner.lock.yml", "disabled_manually")),
                Set.of());
        ObjectNode record = build(open("{}", ""), REQUEST, disabled);
        assertEquals("worker workflow disabled", record.get("worker_workflows").get(0).get("skip_reason").asText());
        assertEquals(0, record.get("effective_max_repos").asInt());
    }

    @Test
    void dispatchMaximumBoundsRepositoriesPerEligibleWorker() {
        String two = "\"workers\":{\"a\":{\"workflow\":\"dep-a\"},\"b\":{\"workflow\":\"dep-b\"}}";
        ControlPolicy p = policy("{\"campaigns\":{\"dep\":{\"max-repositories\":20," + two + "}}}");
        List<InstalledWorkflow> installed = List.of(
                new InstalledWorkflow(1, "A", ".github/workflows/dep-a.lock.yml", "active"),
                new InstalledWorkflow(2, "B", ".github/workflows/dep-b.lock.yml", "active"));
        OrchestratorEvidence evidence = new OrchestratorEvidence(CONTROL, 5, new InventoryEvidence(repos(10), ""),
                List.of("dep-a", "dep-b"), installed, Set.of());
        assertEquals(2, build(p, REQUEST, evidence).get("effective_max_repos").asInt());
    }

    @Test
    void requestNarrowsCapsAndModesAndWideningThrows() {
        String targets = "\"mode\":\"live\",\"targets\":{\"acme/r2\":{\"mode\":\"review\"}},";
        ControlPolicy p = open("{}", targets + "\"max-repositories\":6,");
        ObjectNode live = build(p, REQUEST, evidence(repos(3), 6));
        assertEquals("live", live.get("safe_output_mode").asText());
        assertEquals("live", live.get("candidate_repositories").get(0).get("safe_output_mode").asText());
        assertEquals("review", live.get("candidate_repositories").get(1).get("safe_output_mode").asText());
        ResolutionRequest narrowed = new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "dep", null, null,
                "review", 2, null);
        ObjectNode review = build(p, narrowed, evidence(repos(3), 6));
        assertEquals("review", review.get("safe_output_mode").asText());
        assertEquals(2, review.get("effective_max_repos").asInt());
        assertEquals("review", review.get("candidate_repositories").get(0).get("safe_output_mode").asText());
        ResolutionRequest widening = new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "dep", null, null,
                null, 7, null);
        assertThrows(PolicyException.class, () -> PolicyResolver.resolve(p, widening));
    }

    @Test
    void scopeIsExactAndOutOfScopeInventoryFailsClosed() {
        ControlPolicy owners = policy("{\"scope\":{\"allowed-owners\":[\"acme\"]},\"campaigns\":{\"dep\":{" + WORKERS + "}}}");
        List<RepositoryMetadata> foreign = List.of(repo(1, "evil/steal"));
        assertThrows(PolicyException.class, () -> build(owners, REQUEST, evidence(foreign, 1)));
        ControlPolicy exact = policy("{\"scope\":{\"allowed-repositories\":[\"acme/r1\",\"acme/r2\"]},"
                + "\"campaigns\":{\"dep\":{" + WORKERS + "}}}");
        ObjectNode ok = build(exact, REQUEST, evidence(repos(2), 1));
        assertEquals("allowed_repos", ok.get("repo_source").asText());
        assertThrows(PolicyException.class, () -> build(exact, REQUEST, evidence(repos(3), 1)));
        assertThrows(PolicyException.class, () -> build(exact, REQUEST, evidence(repos(1), 1)));
    }

    @Test
    void unavailableDiscoveryAdmitsNoRepositoriesAndIsRecorded() {
        OrchestratorEvidence base = evidence(List.of(), 2);
        OrchestratorEvidence down = new OrchestratorEvidence(CONTROL, 2,
                new InventoryEvidence(List.of(), "inventory unavailable"), base.configuredWorkflows(),
                base.installedWorkflows(), Set.of());
        ObjectNode record = build(open("{}", ""), REQUEST, down);
        assertEquals("unavailable", record.get("repository_discovery").asText());
        assertEquals("inventory unavailable", record.get("repo_error").asText());
        assertEquals(0, record.get("candidate_repositories").size());
        assertEquals(0, record.get("effective_max_repos").asInt());
        assertThrows(PolicyException.class, () -> new InventoryEvidence(repos(1), "partial"));
    }

    @Test
    void inventoryBeyondScanCeilingCannotExecutePartially() {
        ControlPolicy p = open("{\"max-scan-repositories\":2}", "");
        assertThrows(PolicyException.class, () -> build(p, REQUEST, evidence(repos(3), 1)));
    }

    @Test
    void reviewDestinationRules() {
        ControlPolicy p = open("{}", "");
        OrchestratorEvidence base = evidence(repos(2), 2);
        OrchestratorEvidence selfTarget = new OrchestratorEvidence("acme/r1", 2, base.inventory(),
                base.configuredWorkflows(), base.installedWorkflows(), Set.of("acme/r1"));
        assertThrows(PolicyException.class, () -> build(p, REQUEST, selfTarget));
        OrchestratorEvidence unverified = new OrchestratorEvidence("acme/review", 2, base.inventory(),
                base.configuredWorkflows(), base.installedWorkflows(), Set.of());
        assertThrows(PolicyException.class, () -> build(p, REQUEST, unverified));
        OrchestratorEvidence verified = new OrchestratorEvidence("acme/review", 2, base.inventory(),
                base.configuredWorkflows(), base.installedWorkflows(), Set.of("ACME/review"));
        assertEquals("acme/review", build(p, REQUEST, verified).get("safe_output_repo").asText());
        OrchestratorEvidence foreign = new OrchestratorEvidence("evil/review", 2, base.inventory(),
                base.configuredWorkflows(), base.installedWorkflows(), Set.of("evil/review"));
        assertThrows(PolicyException.class, () -> build(p, REQUEST, foreign));
    }

    @Test
    void deniedOrchestratorsGetADenialRecordWithoutCandidates() {
        ControlPolicy p = policy("{\"campaigns\":{\"dep\":{\"enabled\":false}}}");
        Resolution denied = PolicyResolver.resolve(p, REQUEST);
        ObjectNode record = EffectiveRecord.build(p, denied, null, SHA, CLOCK);
        assertFalse(record.get("authorized").asBoolean());
        assertEquals("campaign-disabled", record.get("reason").asText());
        assertEquals("orchestrator", record.get("control_role").asText());
        assertEquals(0, record.get("candidate_repositories").size());
        assertEquals(0, record.get("worker_workflows").size());
        assertFalse(record.has("dispatch_envelope"));
        assertThrows(PolicyException.class, () -> build(p, REQUEST, evidence(repos(1), 1)));
        ControlPolicy ok = open("{}", "");
        Resolution authorized = PolicyResolver.resolve(ok, REQUEST);
        assertThrows(PolicyException.class, () -> EffectiveRecord.build(ok, authorized, null, SHA, CLOCK));
    }

    @Test
    void invalidEvidenceIsFatal() {
        ControlPolicy p = open("{}", "");
        Resolution r = PolicyResolver.resolve(p, REQUEST);
        OrchestratorEvidence good = evidence(repos(1), 1);
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(p, REQUEST, r, good, "abc", CLOCK));
        assertThrows(PolicyException.class, () -> build(p, REQUEST, evidence(repos(1), 0)));
        assertThrows(PolicyException.class, () -> build(p, REQUEST, evidence(repos(1), 1001)));
        OrchestratorEvidence noWorkers = new OrchestratorEvidence(CONTROL, 1, good.inventory(), List.of(),
                good.installedWorkflows(), Set.of());
        assertThrows(PolicyException.class, () -> build(p, REQUEST, noWorkers));
        OrchestratorEvidence duplicate = new OrchestratorEvidence(CONTROL, 1, good.inventory(),
                List.of("dep-planner", "dep-planner"), good.installedWorkflows(), Set.of());
        assertThrows(PolicyException.class, () -> build(p, REQUEST, duplicate));
        ControlPolicy other = policy("{\"campaigns\":{\"dep\":{" + WORKERS + "}}}");
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(other, REQUEST, r, good, SHA, CLOCK));
        Resolution worker = PolicyResolver.resolve(policy("{\"campaigns\":{\"dep\":{" + WORKERS + "}}}"),
                new ResolutionRequest(Role.WORKER, CONTROL, "dep", "planner", "acme/web", null, null, null));
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(p, REQUEST, worker, good, SHA, CLOCK));
        assertThrows(PolicyException.class, () -> new RepositoryMetadata(0, "acme/x", false, false, false, null, null));
        assertThrows(PolicyException.class, () -> new RepositoryMetadata(1, "bad", false, false, false, null, null));
    }
}
