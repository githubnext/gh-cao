package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.atomic.AtomicInteger;
import org.junit.jupiter.api.Test;

class OrchestratorPlannerTest {
    private static final String CONTROL = "acme/control";
    private static final String SHA = "1111111111111111111111111111111111111111";
    private static final Clock CLOCK = Clock.fixed(Instant.parse("2026-01-02T03:04:05Z"), ZoneOffset.UTC);
    private static final ObjectMapper MAPPER = new ObjectMapper();
    private static final List<String> COMPARED = List.of("authorized", "reason", "control_role", "campaign",
            "worker", "target_repo", "max_repos", "max_scan_repos", "dispatch_max", "rollout_percent",
            "effective_max_repos", "safe_output_mode", "safe_output_repo", "repo_source", "repo_error",
            "inventory_version", "inventory_repository_count", "total_repositories_scanned", "cell_count",
            "cell_index", "cell_repository_count", "batch_size", "batch_index", "batch_count", "batch_id",
            "candidate_repositories", "worker_workflows");

    /** Stub that counts calls so tests can prove a denial performs no discovery. */
    private static class Stub implements OrchestratorEvidence {
        final AtomicInteger calls = new AtomicInteger();
        final List<RepositoryRecord> repositories;
        final List<WorkflowRecord> workflows;
        String error = "";
        String source = "allowed_repos";
        RepositoryRecord destination;

        Stub(List<RepositoryRecord> repositories, List<WorkflowRecord> workflows) {
            this.repositories = repositories;
            this.workflows = workflows;
        }

        @Override
        public InventoryEvidence repositories(ControlPolicy.Scope scope, String controlRepository,
                ControlPolicy.Inventory limits) {
            calls.incrementAndGet();
            return new InventoryEvidence(source, repositories, error);
        }

        @Override
        public List<WorkflowRecord> workflows(String controlRepository) {
            calls.incrementAndGet();
            return workflows;
        }

        @Override
        public RepositoryRecord repository(String fullName) {
            calls.incrementAndGet();
            return destination;
        }
    }

    private static JsonNode vectors() throws IOException {
        try (InputStream in = OrchestratorPlannerTest.class.getResourceAsStream("orchestrator-vectors.json")) {
            return MAPPER.readTree(in);
        }
    }

    private static RepositoryRecord repository(JsonNode node) {
        return new RepositoryRecord(node.get("id").asLong(), node.get("full_name").asText(),
                node.get("archived").asBoolean(), node.get("disabled").asBoolean(), node.get("private").asBoolean(),
                node.get("pushed_at").isNull() ? null : node.get("pushed_at").asText(),
                node.get("default_branch").isNull() ? null : node.get("default_branch").asText());
    }

    private static List<RepositoryRecord> repositories(JsonNode vector) {
        List<RepositoryRecord> result = new ArrayList<>();
        vector.get("repositories").forEach(node -> result.add(repository(node)));
        return result;
    }

    private static List<WorkflowRecord> workflows(JsonNode vector) {
        List<WorkflowRecord> result = new ArrayList<>();
        vector.get("workflows").forEach(node -> result.add(new WorkflowRecord(node.get("id").asLong(),
                node.get("name").asText(), node.get("path").asText(), node.get("state").asText())));
        return result;
    }

    private static List<String> configured(JsonNode vector) {
        List<String> result = new ArrayList<>();
        vector.get("configured_workers").forEach(node -> result.add(node.asText()));
        return result;
    }

    private static ControlPolicy parse(JsonNode document) throws IOException {
        return PolicyParser.parse(MAPPER.writeValueAsBytes(document));
    }

    private static Integer optionalInt(String value) {
        return value.isEmpty() ? null : Integer.valueOf(value);
    }

    @Test
    void matchesReferenceResolverRecordsGeneratedByControlMjs() throws IOException {
        JsonNode vector = vectors();
        for (JsonNode scenario : vector.get("scenarios")) {
            ControlPolicy policy = parse(scenario.get("policy"));
            JsonNode request = scenario.get("request");
            ResolutionRequest resolution = new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "dependabot", null, null,
                    request.get("mode").asText(), optionalInt(request.get("max_repos").asText()),
                    optionalInt(request.get("rollout_percent").asText()));
            OrchestratorInputs inputs = new OrchestratorInputs(SHA, configured(vector),
                    scenario.get("dispatch_max").asInt(), scenario.get("safe_output_repo").asText());
            ObjectNode actual = OrchestratorPlanner.plan(policy, resolution, inputs,
                    new Stub(repositories(vector), workflows(vector)), CLOCK);
            JsonNode expected = scenario.get("expected");
            for (String field : COMPARED) {
                assertEquals(expected.get(field).toString(), actual.get(field).toString(),
                        scenario.get("name").asText() + " " + field);
            }
            assertEquals(SHA, actual.get("workflow_sha").asText());
            assertEquals(policy.digest(), actual.get("policy_sha256").asText());
        }
    }

    private static ObjectNode plan(String policyJson, Stub stub, ResolutionRequest request, OrchestratorInputs inputs) {
        return OrchestratorPlanner.plan(PolicyParser.parse(policyJson.getBytes(StandardCharsets.UTF_8)), request,
                inputs, stub, CLOCK);
    }

    private static final String POLICY = """
            {"version":1,"control-plane":{"scope":{"allowed-repositories":["acme/a","acme/b"]},
              "campaigns":{"c":{"mode":"live","max-repositories":5,
                "workers":{"w":{"workflow":"c-w"}}},"off":{"enabled":false}}}}
            """;
    private static final ResolutionRequest REQUEST =
            new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "c", null, null, null, null, null);
    private static final OrchestratorInputs INPUTS = new OrchestratorInputs(SHA, List.of("c-w"), 1, CONTROL);

    private static Stub healthy() {
        return new Stub(List.of(new RepositoryRecord(1, "acme/a", false, false, true, null, null)),
                List.of(new WorkflowRecord(9, "W", ".github/workflows/c-w.lock.yml", "active")));
    }

    @Test
    void deniedCampaignRecordsReasonWithoutAnyDiscovery() {
        Stub stub = healthy();
        ObjectNode record = plan(POLICY, stub,
                new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "off", null, null, null, null, null), INPUTS);
        assertFalse(record.get("authorized").asBoolean());
        assertEquals("campaign-disabled", record.get("reason").asText());
        assertEquals("orchestrator", record.get("control_role").asText());
        assertEquals(0, record.get("candidate_repositories").size());
        assertEquals(0, record.get("worker_workflows").size());
        assertEquals(0, stub.calls.get());
        record = plan(POLICY, stub,
                new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "ghost", null, null, null, null, null), INPUTS);
        assertEquals("campaign-undeclared", record.get("reason").asText());
        assertEquals(0, stub.calls.get());
    }

    @Test
    void unavailableOrMalformedInventoryFailsClosed() {
        Stub unavailable = healthy();
        unavailable.error = "rate limited";
        assertThrows(PolicyException.class, () -> plan(POLICY, unavailable, REQUEST, INPUTS));
        Stub wrongSource = healthy();
        wrongSource.source = "organization";
        assertThrows(PolicyException.class, () -> plan(POLICY, wrongSource, REQUEST, INPUTS));
        OrchestratorEvidence throwing = new Stub(List.of(), List.of()) {
            @Override
            public InventoryEvidence repositories(ControlPolicy.Scope scope, String control,
                    ControlPolicy.Inventory limits) {
                throw new IllegalStateException("token=secret");
            }
        };
        PolicyException failure = assertThrows(PolicyException.class, () -> OrchestratorPlanner.plan(
                PolicyParser.parse(POLICY.getBytes(StandardCharsets.UTF_8)), REQUEST, INPUTS, throwing, CLOCK));
        assertFalse(failure.getMessage().contains("secret"));
    }

    @Test
    void inventoryOutsideScopeIsRejectedRatherThanFiltered() {
        Stub stub = new Stub(List.of(new RepositoryRecord(1, "acme/a", false, false, true, null, null),
                new RepositoryRecord(2, "acme/c", false, false, true, null, null)), healthy().workflows);
        assertThrows(PolicyException.class, () -> plan(POLICY, stub, REQUEST, INPUTS));
        Stub foreign = new Stub(List.of(new RepositoryRecord(3, "evil/a", false, false, true, null, null)),
                healthy().workflows);
        assertThrows(PolicyException.class, () -> plan(POLICY, foreign, REQUEST, INPUTS));
    }

    @Test
    void wideningRequestsAndBadBatchAreFatal() {
        assertThrows(PolicyException.class, () -> plan(POLICY, healthy(), new ResolutionRequest(
                Role.ORCHESTRATOR, CONTROL, "c", null, null, null, 6, null), INPUTS));
        String reviewPolicy = POLICY.replace("\"mode\":\"live\"", "\"mode\":\"review\"");
        assertThrows(PolicyException.class, () -> plan(reviewPolicy, healthy(), new ResolutionRequest(
                Role.ORCHESTRATOR, CONTROL, "c", null, null, "live", null, null), INPUTS));
        String badBatch = POLICY.replace("\"campaigns\"", "\"inventory\":{\"batch-index\":1},\"campaigns\"");
        assertThrows(PolicyException.class, () -> plan(badBatch, healthy(), REQUEST, INPUTS));
    }

    @Test
    void reviewDestinationMustBeAccessibleAndPrivateUnlessCentral() {
        OrchestratorInputs external = new OrchestratorInputs(SHA, List.of("c-w"), 1, "acme/review");
        String reviewPolicy = POLICY.replace("\"mode\":\"live\"", "\"mode\":\"review\"");
        Stub missing = healthy();
        assertThrows(PolicyException.class, () -> plan(reviewPolicy, missing, REQUEST, external));
        Stub open = healthy();
        open.destination = new RepositoryRecord(5, "acme/review", false, false, false, null, null);
        assertThrows(PolicyException.class, () -> plan(reviewPolicy, open, REQUEST, external));
        Stub closed = healthy();
        closed.destination = new RepositoryRecord(5, "acme/review", false, false, true, null, null);
        assertEquals("acme/review", plan(reviewPolicy, closed, REQUEST, external).get("safe_output_repo").asText());
        OrchestratorInputs foreign = new OrchestratorInputs(SHA, List.of("c-w"), 1, "evil/review");
        assertThrows(PolicyException.class, () -> plan(reviewPolicy, closed, REQUEST, foreign));
        assertTrue(plan(reviewPolicy, healthy(), REQUEST, INPUTS).get("authorized").asBoolean());
    }

    @Test
    void noEligibleWorkerAdmitsNoRepositoryAndMalformedInputsAreRejected() {
        Stub noWorkflow = new Stub(healthy().repositories, List.of());
        ObjectNode record = plan(POLICY, noWorkflow, REQUEST, INPUTS);
        assertEquals(0, record.get("effective_max_repos").asInt());
        assertEquals("worker workflow unavailable", record.get("worker_workflows").get(0).get("skip_reason").asText());
        assertThrows(PolicyException.class, () -> new OrchestratorInputs(SHA, List.of(), 1, CONTROL));
        assertThrows(PolicyException.class, () -> new OrchestratorInputs(SHA, List.of("C W"), 1, CONTROL));
        assertThrows(PolicyException.class, () -> new OrchestratorInputs(SHA, List.of("a", "a"), 1, CONTROL));
        assertThrows(PolicyException.class, () -> new OrchestratorInputs(SHA, List.of("a"), 0, CONTROL));
        assertThrows(PolicyException.class, () -> plan(POLICY, healthy(), REQUEST,
                new OrchestratorInputs("abc", List.of("c-w"), 1, CONTROL)));
        assertThrows(PolicyException.class, () -> plan(POLICY, healthy(), new ResolutionRequest(
                Role.WORKER, CONTROL, "c", "w", "acme/a", null, null, null), INPUTS));
        assertThrows(PolicyException.class, () -> new RepositoryRecord(0, "acme/a", false, false, true, null, null));
        assertThrows(PolicyException.class, () -> new RepositoryRecord(1, "nope", false, false, true, null, null));
    }

    @Test
    void inventoryPolicyValidationMatchesSchemaBounds() {
        String[] invalid = {
            "{\"cell-count\":0}", "{\"cell-count\":1001}", "{\"cell-count\":4,\"cell-index\":4}",
            "{\"batch-size\":0}", "{\"batch-size\":100001}", "{\"batch-index\":-1}",
            "{\"max-scan-repositories\":100001}", "{\"max-scan-repositories\":0}", "{\"unknown\":1}",
        };
        for (String inventory : invalid) {
            assertThrows(PolicyException.class, () -> PolicyParser.parse(
                    ("{\"version\":1,\"control-plane\":{\"inventory\":" + inventory + "}}")
                            .getBytes(StandardCharsets.UTF_8)), inventory);
        }
        assertEquals(ControlPolicy.Inventory.DEFAULT, PolicyParser.parse(
                "{\"version\":1,\"control-plane\":{}}".getBytes(StandardCharsets.UTF_8)).inventory());
    }
}
