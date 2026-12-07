package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.fail;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;
import org.junit.jupiter.params.provider.NullSource;
import org.junit.jupiter.params.provider.ValueSource;

class WorkerRevisionTest {
    private static final String CONTROL = "acme/control";
    private static final String TARGET = "acme/web";
    private static final String PATH = ".github/workflows/cao.json";
    private static final String WORKFLOW_SHA = "a".repeat(40);
    private static final String BRANCH_TIP = "b".repeat(40);
    private static final ResolutionRequest REQUEST =
            new ResolutionRequest(Role.WORKER, CONTROL, "dep", "planner", TARGET, null, null, null);
    private static final byte[] LIVE_POLICY = policy(TARGET, true, "live");
    private static final DispatchEnvelope PARENT = DispatchEnvelope.from(
            PolicyResolver.resolve(PolicyParser.parse(LIVE_POLICY), REQUEST));

    @Test
    void resolvesTheRunningCommitNotTheBranchTipOrTheParentPolicy() throws Exception {
        byte[] pinned = policy(TARGET, true, "review");
        Map<String, byte[]> revisions = Map.of(WORKFLOW_SHA, pinned, BRANCH_TIP, LIVE_POLICY);
        List<String> reads = new ArrayList<>();
        WorkflowPolicySource source = (repository, sha, path) -> {
            reads.add(repository + ":" + sha + ":" + path);
            return new WorkflowPolicySource.Document(repository, sha, path, revisions.get(sha));
        };

        WorkerRevalidator.RevisionDecision decision = revalidate(source);

        assertEquals(List.of(CONTROL + ":" + WORKFLOW_SHA + ":" + PATH), reads);
        assertTrue(decision.resolution().authorized());
        assertEquals(Mode.REVIEW, decision.resolution().mode());
        assertEquals(WORKFLOW_SHA, decision.workflowSha());
        assertEquals(WORKFLOW_SHA, decision.policyCommitSha());
        assertEquals(HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(pinned)),
                decision.resolution().policyDigest());
    }

    @Test
    void livePolicyAtThePinnedRevisionCannotWidenAReviewDispatch() throws Exception {
        ControlPolicy review = PolicyParser.parse(policy(TARGET, true, "review"));
        DispatchEnvelope parent = DispatchEnvelope.from(PolicyResolver.resolve(review, REQUEST));
        var decision = WorkerRevalidator.revalidateAtRevision(CONTROL, WORKFLOW_SHA,
                exactDocument(LIVE_POLICY), REQUEST, parent);
        assertTrue(decision.resolution().authorized());
        assertEquals(Mode.REVIEW, decision.resolution().mode());
    }

    @Test
    void pinnedPolicyCanRemoveTheTargetOrDisableTheWorker() throws Exception {
        assertThrows(PolicyException.class, () -> revalidate(exactDocument(policy("acme/other", true, "live"))));
        var denied = revalidate(exactDocument(policy(TARGET, false, "live")));
        assertFalse(denied.resolution().authorized());
        assertEquals("worker-disabled", denied.resolution().reason());
        assertEquals(WORKFLOW_SHA, denied.policyCommitSha());
    }

    @ParameterizedTest
    @NullSource
    @ValueSource(strings = {"", "main", "refs/heads/main", "abcdef12", "ABCDEFABCDEFABCDEFABCDEFABCDEFABCDEFABCD"})
    void invalidCommitIsRejectedBeforeLookingUpPolicy(String commit) {
        assertThrows(PolicyException.class, () -> WorkerRevalidator.revalidateAtRevision(CONTROL, commit,
                (repository, sha, path) -> fail("unexpected policy lookup"), REQUEST, PARENT));
    }

    @Test
    void dispatchCannotSelectAControlRepositoryEvenWithAMatchingParent() {
        ResolutionRequest request = new ResolutionRequest(Role.WORKER, "acme/other-control", "dep", "planner",
                TARGET, null, null, null);
        DispatchEnvelope parent = DispatchEnvelope.from(PolicyResolver.resolve(PolicyParser.parse(LIVE_POLICY), request));
        assertThrows(PolicyException.class, () -> WorkerRevalidator.revalidateAtRevision(CONTROL, WORKFLOW_SHA,
                (repository, sha, path) -> fail("unexpected policy lookup"), request, parent));
    }

    @Test
    void invalidParentBoundsAreRejectedBeforeLookingUpPolicy() {
        var invalidParents = List.of(
                new DispatchEnvelope(CONTROL, "dep", "planner", TARGET, null, 1, 100, PARENT.policyDigest()),
                new DispatchEnvelope(CONTROL, "dep", "planner", TARGET, Mode.REVIEW, 0, 100, PARENT.policyDigest()),
                new DispatchEnvelope(CONTROL, "dep", "planner", TARGET, Mode.REVIEW, 1, 101, PARENT.policyDigest()));
        for (DispatchEnvelope parent : invalidParents) {
            assertThrows(PolicyException.class, () -> WorkerRevalidator.revalidateAtRevision(CONTROL, WORKFLOW_SHA,
                    (repository, sha, path) -> fail("unexpected policy lookup"), REQUEST, parent));
        }
    }

    @ParameterizedTest
    @MethodSource("wrongSourceCoordinates")
    void refusesPolicyFromAnyOtherRepositoryCommitOrPath(WorkflowPolicySource.Document document) {
        assertThrows(PolicyException.class, () -> revalidate((repository, sha, path) -> document));
    }

    static Stream<WorkflowPolicySource.Document> wrongSourceCoordinates() {
        return Stream.of(
                new WorkflowPolicySource.Document(TARGET, WORKFLOW_SHA, PATH, LIVE_POLICY),
                new WorkflowPolicySource.Document(CONTROL, BRANCH_TIP, PATH, LIVE_POLICY),
                new WorkflowPolicySource.Document(CONTROL, WORKFLOW_SHA, "cao.json", LIVE_POLICY));
    }

    @Test
    void missingOrUnreadablePolicyIsFatalWithoutAFallback() {
        assertThrows(PolicyException.class, () -> revalidate((repository, sha, path) -> null));
        assertThrows(PolicyException.class, () -> revalidate(exactDocument(null)));
        assertThrows(PolicyException.class, () -> revalidate(exactDocument(new byte[0])));
        List<String> reads = new ArrayList<>();
        PolicyException failure = assertThrows(PolicyException.class, () -> revalidate((repository, sha, path) -> {
            reads.add(sha);
            throw new IOException("untrusted source diagnostic");
        }));
        assertEquals(List.of(WORKFLOW_SHA), reads);
        assertEquals("control policy is unavailable at the workflow commit", failure.getMessage());
    }

    @Test
    void invalidPolicyIsFatalWithoutEchoingSuppliedContent() {
        byte[] invalid = "{\"version\":1,\"untrusted\":true}".getBytes(StandardCharsets.UTF_8);
        PolicyException failure = assertThrows(PolicyException.class, () -> revalidate(exactDocument(invalid)));
        assertEquals("control policy is invalid at the workflow commit", failure.getMessage());
    }

    @Test
    void cancellationCannotProduceAPolicyDecision() {
        assertThrows(InterruptedException.class, () -> revalidate((repository, sha, path) -> {
            throw new InterruptedException("synthetic cancellation");
        }));
    }

    private static WorkerRevalidator.RevisionDecision revalidate(WorkflowPolicySource source) throws InterruptedException {
        return WorkerRevalidator.revalidateAtRevision(CONTROL, WORKFLOW_SHA, source, REQUEST, PARENT);
    }

    private static WorkflowPolicySource exactDocument(byte[] bytes) {
        return (repository, sha, path) -> new WorkflowPolicySource.Document(repository, sha, path, bytes);
    }

    private static byte[] policy(String target, boolean enabled, String mode) {
        return """
                {"version":1,"gh-aw-version":"v1.4.8","control-plane":{
                  "scope":{"allowed-repositories":["%s"]},
                  "campaigns":{"dep":{"mode":"%s","workers":{
                    "planner":{"workflow":"dep-planner","enabled":%s}}}}}}
                """.formatted(target, mode, enabled).getBytes(StandardCharsets.UTF_8);
    }
}
