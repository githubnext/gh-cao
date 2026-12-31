package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.JsonNode;
import java.nio.charset.StandardCharsets;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.Test;

class StandaloneAdmissionTest {
    private static final String CONTROL = "acme/control";
    private static final String SHA = "0123456789abcdef0123456789abcdef01234567";
    private static final String REF = CONTROL + "/.github/workflows/audit.lock.yml@refs/heads/main";
    private static final Clock CLOCK = Clock.fixed(Instant.parse("2026-01-02T03:04:05.678Z"), ZoneOffset.UTC);

    private static ControlPolicy policy(String workflow, String control) {
        return PolicyParser.parse(("""
                {"version":1,"control-plane":{
                  "scope":{"allowed-owners":["acme"]},
                  %s
                  "workflows":{"audit":%s}}}
                """.formatted(control, workflow)).getBytes(StandardCharsets.UTF_8));
    }

    private static RepositoryRecord repo(long id, String name, boolean archived, boolean disabled) {
        return new RepositoryRecord(id, name, archived, disabled, false, "2025-01-01T00:00:00Z", "main");
    }

    private static final List<RepositoryRecord> ORG = List.of(
            repo(10, "acme/a", false, false), repo(20, "acme/b", true, false), repo(30, "acme/c", false, true),
            repo(40, "acme/d", false, false), repo(50, "acme/e", false, false));

    private static ResolutionRequest request(String target, String mode, Integer max, Integer rollout) {
        return ResolutionRequest.standalone(CONTROL, "audit", target, mode, max, rollout);
    }

    private static StandaloneContext context(String destination) {
        return StandaloneContext.of(REF, SHA, destination);
    }

    private static JsonNode admit(ControlPolicy p, ResolutionRequest r, StandaloneContext c, InventoryEvidence e) {
        return StandaloneAdmission.admit(p, r, c, e, repository -> Optional.of(true), CLOCK);
    }

    @Test
    void admitsDeterministicSubsetExcludingArchivedAndDisabledWithReviewRouting() {
        ControlPolicy p = policy("{\"max-repositories\":10,\"rollout-percent\":100}", "");
        JsonNode record = admit(p, request(null, null, null, null), context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG));
        assertTrue(record.get("authorized").asBoolean());
        assertEquals("standalone", record.get("control_role").asText());
        assertEquals("audit", record.get("workflow").asText());
        assertEquals("", record.get("campaign").asText());
        assertEquals("", record.get("worker").asText());
        assertEquals(0, record.get("worker_workflows").size());
        assertEquals(3, record.get("effective_max_repos").asInt());
        assertEquals(5, record.get("inventory_repository_count").asInt());
        assertEquals("organization", record.get("repo_source").asText());
        assertEquals(CONTROL, record.get("safe_output_repo").asText());
        assertEquals(SHA, record.get("workflow_sha").asText());
        assertEquals("2026-01-02T03:04:05Z", record.get("resolved_at").asText());
        assertEquals(64 + "sha256:".length(), record.get("inventory_version").asText().length());
        JsonNode candidates = record.get("candidate_repositories");
        assertEquals(3, candidates.size());
        for (JsonNode candidate : candidates) {
            assertFalse(candidate.get("archived").asBoolean());
            assertFalse(candidate.get("disabled").asBoolean());
            assertEquals("review", candidate.get("safe_output_mode").asText());
            assertEquals(CONTROL, candidate.get("safe_output_repo").asText());
        }
        assertEquals("acme/a", candidates.get(0).get("full_name").asText());
    }

    @Test
    void capsByMaxRepositoriesAndRolloutPercentAtLeastOne() {
        ControlPolicy p = policy("{\"max-repositories\":2,\"rollout-percent\":100}", "");
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        assertEquals(2, admit(p, request(null, null, null, null), context(null), evidence)
                .get("candidate_repositories").size());
        ControlPolicy tiny = policy("{\"max-repositories\":9,\"rollout-percent\":1}", "");
        assertEquals(1, admit(tiny, request(null, null, null, null), context(null), evidence)
                .get("candidate_repositories").size());
        assertEquals(1, admit(p, request(null, null, 1, null), context(null), evidence).get("effective_max_repos").asInt());
    }

    @Test
    void emptySetIsAllowedAndPermitsOnlyNoop() {
        ControlPolicy p = policy("{}", "");
        JsonNode record = admit(p, request(null, null, null, null), context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, List.of()));
        assertTrue(record.get("authorized").asBoolean());
        assertEquals(0, record.get("effective_max_repos").asInt());
        assertEquals(0, record.get("candidate_repositories").size());
    }

    @Test
    void liveTargetRoutesOnlyToItselfAndWorkflowMaxModeNarrowsEveryTarget() {
        String workflow = "{\"mode\":\"live\",\"max-repositories\":5,\"targets\":{\"acme/a\":{\"mode\":\"live\"},"
                + "\"acme/d\":{\"mode\":\"review\"}}}";
        ControlPolicy p = policy(workflow, "");
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        JsonNode live = admit(p, request(null, null, null, null), context(null), evidence);
        for (JsonNode c : live.get("candidate_repositories")) {
            boolean review = c.get("full_name").asText().equals("acme/d");
            assertEquals(review ? "review" : "live", c.get("safe_output_mode").asText());
            assertEquals(review ? CONTROL : c.get("full_name").asText(), c.get("safe_output_repo").asText());
        }
        ControlPolicy ceiling = policy(workflow.replace("\"mode\":\"live\",", "\"mode\":\"live\",\"max-mode\":\"review\","), "");
        for (JsonNode c : admit(ceiling, request(null, null, null, null), context(null), evidence)
                .get("candidate_repositories")) {
            assertEquals("review", c.get("safe_output_mode").asText());
        }
        for (JsonNode c : admit(p, request(null, "review", null, null), context(null), evidence)
                .get("candidate_repositories")) {
            assertEquals("review", c.get("safe_output_mode").asText());
        }
    }

    @Test
    void reviewDefaultNeverYieldsLiveAndWideningRequestsFail() {
        ControlPolicy p = policy("{}", "");
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        assertThrows(PolicyException.class, () -> admit(p, request(null, "live", null, null), context(null), evidence));
        assertThrows(PolicyException.class, () -> admit(p, request(null, null, 2, null), context(null), evidence));
        assertThrows(PolicyException.class, () -> admit(p, request(null, "debug", null, null), context(null), evidence));
    }

    @Test
    void undeclaredAndDisabledWorkflowsDenyWithoutCandidates() {
        ControlPolicy disabled = policy("{\"enabled\":false}", "");
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        JsonNode record = admit(disabled, request(null, null, null, null), context(null), evidence);
        assertFalse(record.get("authorized").asBoolean());
        assertEquals("workflow-disabled", record.get("reason").asText());
        assertEquals(0, record.get("candidate_repositories").size());
        ControlPolicy other = PolicyParser.parse(
                "{\"version\":1,\"control-plane\":{\"campaigns\":{\"audit\":{}}}}".getBytes(StandardCharsets.UTF_8));
        assertEquals("workflow-undeclared",
                admit(other, request(null, null, null, null), context(null), evidence).get("reason").asText());
    }

    @Test
    void identityMustMatchWorkflowRefAndDispatcherEnvelopeIsRejected() {
        ControlPolicy p = policy("{}", "");
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        ResolutionRequest r = request(null, null, null, null);
        for (String ref : new String[] {CONTROL + "/.github/workflows/other.lock.yml@refs/heads/main",
            "evil/control/.github/workflows/audit.lock.yml@refs/heads/main",
            CONTROL + "/.github/workflows/audit.lock.yml@", null}) {
            assertThrows(PolicyException.class, () -> admit(p, r, StandaloneContext.of(ref, SHA, null), evidence));
        }
        assertThrows(PolicyException.class, () -> admit(p, r,
                new StandaloneContext(REF, SHA, null, "1-1", null, null), evidence));
        assertThrows(PolicyException.class, () -> admit(p, r,
                new StandaloneContext(REF, SHA, null, null, CONTROL, null), evidence));
        assertThrows(PolicyException.class, () -> admit(p, r,
                new StandaloneContext(REF, SHA, null, null, null, "https://example.invalid/run"), evidence));
        assertThrows(PolicyException.class, () -> admit(p, r, StandaloneContext.of(REF, "main", null), evidence));
    }

    @Test
    void unavailableOrInconsistentInventoryFailsClosed() {
        ControlPolicy p = policy("{}", "");
        ResolutionRequest r = request(null, null, null, null);
        assertThrows(PolicyException.class, () -> admit(p, r, context(null),
                InventoryEvidence.unavailable(InventoryEvidence.Source.ORGANIZATION, "api down")));
        ControlPolicy tight = policy("{}", "\"inventory\":{\"max-scan-repositories\":2},");
        assertThrows(PolicyException.class, () -> admit(tight, r, context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG)));
        ControlPolicy listed = PolicyParser.parse(("""
                {"version":1,"control-plane":{"scope":{"allowed-repositories":["acme/a","acme/d"]},
                 "workflows":{"audit":{"max-repositories":5}}}}
                """).getBytes(StandardCharsets.UTF_8));
        assertThrows(PolicyException.class, () -> admit(listed, r, context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG)));
        assertThrows(PolicyException.class, () -> admit(listed, r, context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ALLOWED_REPOS, List.of(repo(10, "acme/a", false, false)))));
        JsonNode ok = admit(listed, r, context(null), InventoryEvidence.of(InventoryEvidence.Source.ALLOWED_REPOS,
                List.of(repo(10, "acme/a", false, false), repo(40, "acme/d", false, false))));
        assertEquals("allowed_repos", ok.get("repo_source").asText());
    }

    @Test
    void explicitTargetMustBeInScopeAndTheOnlyInventoryEntry() {
        ControlPolicy p = policy("{}", "");
        InventoryEvidence one = InventoryEvidence.of(InventoryEvidence.Source.TARGET_REPO,
                List.of(repo(10, "acme/a", false, false)));
        JsonNode record = admit(p, request("acme/a", null, null, null), context(null), one);
        assertEquals("acme/a", record.get("target_repo").asText());
        assertEquals(1, record.get("candidate_repositories").size());
        assertThrows(PolicyException.class, () -> admit(p, request("other/a", null, null, null), context(null), one));
        assertThrows(PolicyException.class, () -> admit(p, request("acme/b", null, null, null), context(null), one));
        assertThrows(PolicyException.class, () -> admit(p, request("acme/a", null, null, null), context(null),
                InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG)));
    }

    @Test
    void reviewDestinationRulesRequireControlOrAccessiblePrivateRepository() {
        ControlPolicy p = policy("{}", "");
        ResolutionRequest r = request(null, null, null, null);
        InventoryEvidence evidence = InventoryEvidence.of(InventoryEvidence.Source.ORGANIZATION, ORG);
        JsonNode privateOk = StandaloneAdmission.admit(p, r, context("acme/reviews"), evidence,
                repository -> Optional.of(true), CLOCK);
        assertEquals("acme/reviews", privateOk.get("candidate_repositories").get(0).get("safe_output_repo").asText());
        assertThrows(PolicyException.class, () -> StandaloneAdmission.admit(p, r, context("acme/reviews"), evidence,
                repository -> Optional.of(false), CLOCK));
        assertThrows(PolicyException.class, () -> StandaloneAdmission.admit(p, r, context("acme/reviews"), evidence,
                repository -> Optional.empty(), CLOCK));
        assertThrows(PolicyException.class, () -> StandaloneAdmission.admit(p, r, context("other/reviews"), evidence,
                repository -> Optional.of(true), CLOCK));
        assertThrows(PolicyException.class, () -> admit(p, r, context("acme/a"), evidence));
    }

    @Test
    void campaignRolesStillRejectWorkflowIdentityAndStandaloneRejectsCampaigns() {
        ControlPolicy p = policy("{}", "");
        assertThrows(PolicyException.class, () -> PolicyResolver.resolve(p,
                new ResolutionRequest(Role.ORCHESTRATOR, CONTROL, "audit", null, null, null, null, null, "audit")));
        assertThrows(PolicyException.class, () -> PolicyResolver.resolve(p,
                new ResolutionRequest(Role.STANDALONE, CONTROL, "audit", null, null, null, null, null, "audit")));
        assertThrows(PolicyException.class, () -> PolicyResolver.resolve(p,
                new ResolutionRequest(Role.STANDALONE, CONTROL, null, null, null, null, null, null, "Bad_Slug")));
    }
}
