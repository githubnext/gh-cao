package org.cao.backend.policy;

/**
 * Static identity plus dispatch requests. Request fields are narrowing-only and null when absent.
 *
 * @param controlRepository owner/repository running the workflow
 * @param campaign static campaign slug; null for standalone workflows
 * @param worker static worker slug; required for {@link Role#WORKER}
 * @param targetRepository requested single target; required for workers, optional for standalone
 * @param safeOutputMode requested mode string exactly as supplied ("debug" is rejected)
 * @param maxRepositories requested repository ceiling
 * @param rolloutPercent requested rollout ceiling
 * @param workflow static compiled workflow slug; required for and only for {@link Role#STANDALONE}
 */
public record ResolutionRequest(
        Role role,
        String controlRepository,
        String campaign,
        String worker,
        String targetRepository,
        String safeOutputMode,
        Integer maxRepositories,
        Integer rolloutPercent,
        String workflow) {

    /** Campaign orchestrator or worker request. */
    public ResolutionRequest(Role role, String controlRepository, String campaign, String worker,
            String targetRepository, String safeOutputMode, Integer maxRepositories, Integer rolloutPercent) {
        this(role, controlRepository, campaign, worker, targetRepository, safeOutputMode, maxRepositories,
                rolloutPercent, null);
    }

    /** Standalone workflow request (specs/control-architecture.md §4.5). */
    public static ResolutionRequest standalone(String controlRepository, String workflow, String targetRepository,
            String safeOutputMode, Integer maxRepositories, Integer rolloutPercent) {
        return new ResolutionRequest(Role.STANDALONE, controlRepository, null, null, targetRepository,
                safeOutputMode, maxRepositories, rolloutPercent, workflow);
    }
}
