package org.cao.backend.policy;

import java.util.Map;

/**
 * Outcome of policy resolution. A denial is an expected outcome (native noop, no model
 * invocation); fatal errors are thrown as {@link PolicyException} instead.
 *
 * @param workflow standalone workflow slug; null for campaign roles
 * @param targetModes effective per-repository mode ceilings (lower-case keys) for orchestrator and
 *     standalone roles; empty for workers, whose single target mode is already {@code mode}
 */
public record Resolution(
        boolean authorized,
        String reason,
        Role role,
        String campaign,
        String worker,
        String targetRepository,
        Mode mode,
        int maxRepositories,
        int rolloutPercent,
        String controlRepository,
        String policyDigest,
        String workflow,
        Map<String, Mode> targetModes) {

    public Resolution {
        targetModes = targetModes == null ? Map.of() : Map.copyOf(targetModes);
    }

    public Resolution(boolean authorized, String reason, Role role, String campaign, String worker,
            String targetRepository, Mode mode, int maxRepositories, int rolloutPercent,
            String controlRepository, String policyDigest) {
        this(authorized, reason, role, campaign, worker, targetRepository, mode, maxRepositories,
                rolloutPercent, controlRepository, policyDigest, null, Map.of());
    }

    public static Resolution denied(String reason, ResolutionRequest request, String digest) {
        return new Resolution(false, reason, request.role(), request.campaign(), request.worker(),
                request.targetRepository(), Mode.REVIEW, 0, 0, request.controlRepository(), digest,
                request.workflow(), Map.of());
    }
}
