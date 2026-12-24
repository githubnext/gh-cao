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
import java.util.Collections;
import java.util.Iterator;
import java.util.List;
import java.util.Set;
import java.util.TreeSet;
import org.junit.jupiter.api.Test;

class OrchestratorRecordTest {
    private static final ObjectMapper MAPPER = new ObjectMapper();
    private static final Clock CLOCK = Clock.fixed(Instant.parse("2026-02-03T04:05:06.789Z"), ZoneOffset.UTC);
    private static final String SHA = "1234567890abcdef1234567890abcdef12345678";
    private static final String CONTROL = "acme/control";

    private static class FakeReader implements InventoryReader {
        private final List<RepositoryMetadata> repositories;
        private final List<WorkflowInfo> workflows;
        private List<String> requested;

        FakeReader(List<RepositoryMetadata> repositories, List<WorkflowInfo> workflows) {
            this.repositories = repositories;
            this.workflows = workflows;
        }

        @Override
        public List<RepositoryMetadata> readEnrolled(List<String> names) {
            requested = names;
            List<RepositoryMetadata> shuffled = new ArrayList<>(repositories);
            Collections.reverse(shuffled);
            return shuffled;
        }

        @Override
        public List<WorkflowInfo> readWorkflows(String controlRepository) {
            assertEquals(CONTROL, controlRepository);
            return workflows;
        }
    }

    private static JsonNode vectors() throws IOException {
        try (InputStream in = OrchestratorRecordTest.class.getResourceAsStream("orchestrator-vectors.json")) {
            return MAPPER.readTree(in);
        }
    }

    private static ControlPolicy policy(String control) {
        return PolicyParser.parse(("{\"version\":1,\"gh-aw-version\":\"v0.89.15\",\"control-plane\":" + control + "}")
                .getBytes(StandardCharsets.UTF_8));
    }

    private static RepositoryMetadata repo(long id, String name) {
        return new RepositoryMetadata(id, name, false, false, true, "2026-01-02T03:04:05Z", "main");
    }

    private static ResolutionRequest request(String campaign, String mode, Integer max, Integer rollout) {
        return new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, campaign, null, null, mode, max, rollout);
    }

    private static final String BASIC = "{\"scope\":{\"allowed-owners\":[\"acme\"],"
            + "\"allowed-repositories\":[\"acme/a\",\"acme/b\"]},"
            + "\"campaigns\":{\"dep\":{\"mode\":\"review\",\"max-repositories\":2,"
            + "\"workers\":{\"planner\":{\"workflow\":\"dep-planner\"}}},\"off\":{\"enabled\":false}}}";

    private static ObjectNode build(ControlPolicy policy, ResolutionRequest request, FakeReader reader, int dispatch,
            String... workers) {
        return OrchestratorRecord.build(policy, request,
                new OrchestratorRecord.Inputs(List.of(workers), dispatch, CONTROL), reader, SHA, CLOCK);
    }

    private static FakeReader basicReader() {
        return new FakeReader(List.of(repo(1, "acme/a"), repo(2, "acme/b")),
                List.of(new WorkflowInfo(9, "Planner", ".github/workflows/dep-planner.lock.yml", "active")));
    }

    /** Every field of the record the real control.mjs wrote must be reproduced exactly. */
    @Test
    void matchesRecordsWrittenByTheReferenceControlProgram() throws IOException {
        int compared = 0;
        for (JsonNode scenario : vectors().get("scenarios")) {
            String name = scenario.get("name").asText();
            ControlPolicy parsed = PolicyParser.parse(MAPPER.writeValueAsBytes(scenario.get("policy")));
            List<RepositoryMetadata> repositories = new ArrayList<>();
            scenario.get("repositories").forEach(node -> repositories.add(RepositoryMetadata.fromJson(node)));
            List<WorkflowInfo> workflows = new ArrayList<>();
            scenario.get("workflows").forEach(node -> workflows.add(WorkflowInfo.fromJson(node)));
            List<String> configured = new ArrayList<>();
            scenario.get("configuredWorkers").forEach(node -> configured.add(node.asText()));
            ResolutionRequest request = request("dependabot", textOrNull(scenario, "requestedMode"),
                    intOrNull(scenario, "requestedMaxRepositories"), intOrNull(scenario, "requestedRolloutPercent"));
            OrchestratorRecord.Inputs inputs = new OrchestratorRecord.Inputs(configured,
                    scenario.get("dispatchMax").asInt(), scenario.get("safeOutputRepository").asText());
            FakeReader reader = new FakeReader(repositories, workflows);
            if (scenario.get("exitCode").asInt() != 0) {
                PolicyException failure = assertThrows(PolicyException.class,
                        () -> OrchestratorRecord.build(parsed, request, inputs, reader, SHA, CLOCK), name);
                assertTrue(scenario.get("stderr").get(0).asText().contains(failure.getMessage()), name);
                continue;
            }
            ObjectNode actual = OrchestratorRecord.build(parsed, request, inputs, reader, SHA, CLOCK);
            Iterator<String> fields = scenario.get("expected").fieldNames();
            Set<String> expectedFields = new TreeSet<>();
            while (fields.hasNext()) {
                String field = fields.next();
                expectedFields.add(field);
                assertEquals(MAPPER.writeValueAsString(scenario.get("expected").get(field)),
                        MAPPER.writeValueAsString(actual.get(field)), name + ": " + field);
            }
            Set<String> actualFields = new TreeSet<>();
            actual.fieldNames().forEachRemaining(actualFields::add);
            actualFields.removeAll(expectedFields);
            assertEquals(Set.of("schema_version", "control_repository", "workflow_sha", "policy_sha256", "resolved_at"),
                    actualFields, name);
            assertEquals(parsed.digest(), actual.get("policy_sha256").asText(), name);
            compared++;
        }
        assertEquals(6, compared);
    }

    private static String textOrNull(JsonNode node, String field) {
        return node.get(field).isNull() ? null : node.get(field).asText();
    }

    private static Integer intOrNull(JsonNode node, String field) {
        return node.get(field).isNull() ? null : node.get(field).asInt();
    }

    @Test
    void recordsPolicyDigestSchemaVersionAndResolutionTime() {
        ControlPolicy policy = policy(BASIC);
        ObjectNode record = build(policy, request("dep", null, null, null), basicReader(), 5, "dep-planner");
        assertEquals(policy.digest(), record.get("policy_sha256").asText());
        assertEquals(EffectiveRecord.SCHEMA_VERSION, record.get("schema_version").asInt());
        assertEquals("2026-02-03T04:05:06Z", record.get("resolved_at").asText());
        assertEquals(SHA, record.get("workflow_sha").asText());
        assertEquals(CONTROL, record.get("control_repository").asText());
        assertEquals(2, record.get("effective_max_repos").asInt());
    }

    @Test
    void deniedCampaignWritesStableReasonWithoutReadingInventory() {
        FakeReader reader = new FakeReader(List.of(), List.of()) {
            @Override
            public List<RepositoryMetadata> readEnrolled(List<String> names) {
                throw new AssertionError("a denied run must not read inventory");
            }
        };
        ObjectNode off = build(policy(BASIC), request("off", null, null, null), reader, 5, "dep-planner");
        assertFalse(off.get("authorized").asBoolean());
        assertEquals("campaign-disabled", off.get("reason").asText());
        assertEquals(0, off.get("effective_max_repos").asInt());
        assertEquals(0, off.get("candidate_repositories").size());
        assertEquals(0, off.get("worker_workflows").size());
        ObjectNode missing = build(policy(BASIC), request("ghost", null, null, null), reader, 5, "dep-planner");
        assertEquals("campaign-undeclared", missing.get("reason").asText());
        assertEquals(policy(BASIC).digest(), missing.get("policy_sha256").asText());
    }

    @Test
    void widenedRequestsAreFatal() {
        ControlPolicy policy = policy(BASIC);
        assertThrows(PolicyException.class,
                () -> build(policy, request("dep", "live", null, null), basicReader(), 5, "dep-planner"));
        assertThrows(PolicyException.class,
                () -> build(policy, request("dep", null, 3, null), basicReader(), 5, "dep-planner"));
        assertThrows(PolicyException.class,
                () -> build(policy, request("dep", null, null, 101), basicReader(), 5, "dep-planner"));
    }

    @Test
    void partialInventoryIsUnavailableNotAShorterFleet() {
        FakeReader partial = new FakeReader(List.of(repo(1, "acme/a")), List.of());
        assertThrows(InventoryUnavailableException.class,
                () -> build(policy(BASIC), request("dep", null, null, null), partial, 5, "dep-planner"));
    }

    @Test
    void inventoryOutsideExactEnrollmentOrDuplicatedIsRejected() {
        FakeReader extra = new FakeReader(List.of(repo(1, "acme/a"), repo(2, "acme/b"), repo(3, "acme/c")), List.of());
        assertThrows(PolicyException.class,
                () -> build(policy(BASIC), request("dep", null, null, null), extra, 5, "dep-planner"));
        FakeReader duplicate = new FakeReader(List.of(repo(1, "acme/a"), repo(2, "ACME/A")), List.of());
        assertThrows(PolicyException.class,
                () -> build(policy(BASIC), request("dep", null, null, null), duplicate, 5, "dep-planner"));
    }

    @Test
    void enrollmentMustBeExactAndWithinScanCeiling() {
        String owners = "{\"scope\":{\"allowed-owners\":[\"acme\"]},\"campaigns\":{\"dep\":{}}}";
        assertThrows(PolicyException.class,
                () -> build(policy(owners), request("dep", null, null, null), basicReader(), 5, "dep-planner"));
        String small = "{\"scope\":{\"allowed-repositories\":[\"acme/a\",\"acme/b\"]},"
                + "\"inventory\":{\"max-scan-repositories\":1},\"campaigns\":{\"dep\":{}}}";
        assertThrows(PolicyException.class,
                () -> build(policy(small), request("dep", null, null, null), basicReader(), 5, "dep-planner"));
    }

    @Test
    void destinationAndDispatchInputsFailClosed() {
        ControlPolicy policy = policy(BASIC);
        FakeReader reader = basicReader();
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(policy, request("dep", null, null, null),
                new OrchestratorRecord.Inputs(List.of("dep-planner"), 5, "acme/web"), reader, SHA, CLOCK));
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(policy, request("dep", null, null, null),
                new OrchestratorRecord.Inputs(List.of("dep-planner"), 5, "other/control"), reader, SHA, CLOCK));
        assertThrows(PolicyException.class, () -> build(policy, request("dep", null, null, null), reader, 0, "dep-planner"));
        assertThrows(PolicyException.class, () -> build(policy, request("dep", null, null, null), reader, 1001, "dep-planner"));
        assertThrows(PolicyException.class, () -> build(policy, request("dep", null, null, null), reader, 5));
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(policy, request("dep", null, null, null),
                new OrchestratorRecord.Inputs(List.of("dep-planner"), 5, CONTROL), reader, "ABC", CLOCK));
        assertThrows(PolicyException.class, () -> OrchestratorRecord.build(policy,
                new ResolutionRequest(Role.WORKER, CONTROL, "dep", "planner", "acme/a", null, null, null),
                new OrchestratorRecord.Inputs(List.of("dep-planner"), 5, CONTROL), reader, SHA, CLOCK));
    }

    @Test
    void readsOnlyTheEnrolledRepositories() {
        FakeReader reader = basicReader();
        build(policy(BASIC), request("dep", null, null, null), reader, 5, "dep-planner");
        assertEquals(List.of("acme/a", "acme/b"), reader.requested);
    }
}
