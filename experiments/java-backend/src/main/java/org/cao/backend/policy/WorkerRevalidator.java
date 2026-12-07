package org.cao.backend.policy;

import java.io.IOException;
import java.util.Locale;
import java.util.regex.Pattern;

/**
 * Worker revalidation (specs/control-architecture.md §6.4, T-RES-004/005): current policy is resolved
 * independently and intersected with the parent envelope. Newer policy may narrow or revoke an
 * outstanding dispatch, never widen it.
 */
public final class WorkerRevalidator {
    private static final String POLICY_PATH = ".github/workflows/cao.json";
    private static final Pattern COMMIT_SHA = Pattern.compile("[0-9a-f]{40}");

    private WorkerRevalidator() { }

    public record RevisionDecision(String workflowSha, Resolution resolution) {
        public String policyCommitSha() {
            return workflowSha;
        }
    }

    /**
     * Resolves policy at the running workflow's commit (CAO-RES-003). The runtime, not dispatch,
     * must supply the trusted repository, workflow SHA and source. This is a policy-only decision.
     */
    public static RevisionDecision revalidateAtRevision(String controlRepository, String workflowSha,
            WorkflowPolicySource source, ResolutionRequest request, DispatchEnvelope envelope)
            throws InterruptedException {
        if (source == null || workflowSha == null || !COMMIT_SHA.matcher(workflowSha).matches()) {
            throw new PolicyException("an exact workflow commit and policy source are required");
        }
        PolicyResolver.requireRepository(controlRepository, "verified control repository");
        validateDispatch(request, envelope);
        PolicyResolver.requireRepository(request.controlRepository(), "control repository");
        if (!controlRepository.equalsIgnoreCase(request.controlRepository())) {
            throw new PolicyException("dispatch does not match the verified control repository");
        }

        ControlPolicy policy = loadPolicy(controlRepository, workflowSha, source);
        Resolution resolution = intersect(policy, request, envelope);
        checkInterrupted();
        return new RevisionDecision(workflowSha, resolution);
    }

    private static ControlPolicy loadPolicy(String controlRepository, String workflowSha, WorkflowPolicySource source)
            throws InterruptedException {
        WorkflowPolicySource.Document document;
        checkInterrupted();
        try {
            document = source.readAtCommit(controlRepository, workflowSha, POLICY_PATH);
        } catch (IOException e) {
            throw new PolicyException("control policy is unavailable at the workflow commit");
        }
        checkInterrupted();
        if (document == null) {
            throw new PolicyException("control policy is unavailable at the workflow commit");
        }
        if (!controlRepository.equals(document.repository()) || !workflowSha.equals(document.commitSha())
                || !POLICY_PATH.equals(document.path())) {
            throw new PolicyException("control policy source does not match the workflow repository, commit and path");
        }
        byte[] bytes = document.bytes();
        if (bytes == null || bytes.length == 0) {
            throw new PolicyException("control policy is unavailable at the workflow commit");
        }
        try {
            return PolicyParser.parse(bytes);
        } catch (PolicyException e) {
            throw new PolicyException("control policy is invalid at the workflow commit");
        }
    }

    public static Resolution revalidate(ControlPolicy current, ResolutionRequest request, DispatchEnvelope envelope) {
        if (current == null) {
            throw new PolicyException("current policy is required");
        }
        validateDispatch(request, envelope);
        return intersect(current, request, envelope);
    }

    private static void validateDispatch(ResolutionRequest request, DispatchEnvelope envelope) {
        if (request == null || envelope == null) {
            throw new PolicyException("request and parent envelope are required");
        }
        if (request.role() != Role.WORKER) {
            throw new PolicyException("only workers revalidate against a parent envelope");
        }
        if (envelope.controlRepository() == null
                || !envelope.controlRepository().equalsIgnoreCase(request.controlRepository())
                || envelope.campaign() == null || !envelope.campaign().equals(request.campaign())
                || envelope.worker() == null || !envelope.worker().equals(request.worker())
                || envelope.targetRepository() == null || request.targetRepository() == null
                || !envelope.targetRepository().toLowerCase(Locale.ROOT)
                        .equals(request.targetRepository().toLowerCase(Locale.ROOT))) {
            throw new PolicyException("dispatch envelope does not match the static worker identity or target");
        }
        if (envelope.mode() == null || envelope.maxRepositories() < 1 || envelope.maxRepositories() > 1000
                || envelope.rolloutPercent() < 1 || envelope.rolloutPercent() > 100) {
            throw new PolicyException("dispatch envelope has invalid bounds");
        }
    }

    private static Resolution intersect(ControlPolicy policy, ResolutionRequest request, DispatchEnvelope envelope) {
        Resolution now = PolicyResolver.resolve(policy, request);
        if (!now.authorized()) {
            return now;
        }
        return new Resolution(true, "authorized", now.role(), now.campaign(), now.worker(),
                now.targetRepository(), now.mode().lesser(envelope.mode()),
                Math.min(now.maxRepositories(), envelope.maxRepositories()),
                Math.min(now.rolloutPercent(), envelope.rolloutPercent()),
                now.controlRepository(), now.policyDigest());
    }

    private static void checkInterrupted() throws InterruptedException {
        if (Thread.currentThread().isInterrupted()) {
            throw new InterruptedException("workflow policy revalidation interrupted");
        }
    }
}
