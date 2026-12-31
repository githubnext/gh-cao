package org.cao.backend.policy;

/**
 * Verified execution context for a standalone run. The dispatcher fields exist only so their presence can be
 * rejected: a standalone run carries no dispatcher envelope (CAO-EXE-005).
 *
 * @param workflowRef {@code GITHUB_WORKFLOW_REF} of the running workflow
 * @param workflowSha exact {@code github.workflow_sha}
 * @param safeOutputRepository requested review destination; null or empty means the control repository
 */
public record StandaloneContext(
        String workflowRef,
        String workflowSha,
        String safeOutputRepository,
        String correlationId,
        String centralRepository,
        String controlPlaneRunUrl) {

    public static StandaloneContext of(String workflowRef, String workflowSha, String safeOutputRepository) {
        return new StandaloneContext(workflowRef, workflowSha, safeOutputRepository, null, null, null);
    }
}
