package org.cao.backend.policy;

import java.util.List;
import java.util.Locale;
import java.util.regex.Pattern;

/**
 * Static facts of a compiled orchestrator workflow plus its dispatch request context.
 *
 * @param workflowSha exact {@code github.workflow_sha} the policy was read at
 * @param workerWorkflows exact workflow slugs the compiled orchestrator may dispatch
 * @param dispatchMax maximum dispatches per run (1..1000)
 * @param safeOutputRepository review destination; the control repository for a self campaign
 */
public record OrchestratorInputs(
        String workflowSha, List<String> workerWorkflows, int dispatchMax, String safeOutputRepository) {
    private static final Pattern SLUG = Pattern.compile("^[a-z0-9]+(?:-[a-z0-9]+)*$");

    public OrchestratorInputs {
        workerWorkflows = workerWorkflows == null ? List.of() : List.copyOf(workerWorkflows);
        if (workerWorkflows.isEmpty()) {
            throw new PolicyException("an orchestrator must declare at least one dispatchable worker workflow");
        }
        for (String workflow : workerWorkflows) {
            if (workflow == null || !SLUG.matcher(workflow).matches()) {
                throw new PolicyException("worker workflow must be a lowercase kebab-case slug");
            }
        }
        if (workerWorkflows.stream().map(value -> value.toLowerCase(Locale.ROOT)).distinct().count()
                != workerWorkflows.size()) {
            throw new PolicyException("worker workflows must be unique");
        }
        if (dispatchMax < 1 || dispatchMax > 1000) {
            throw new PolicyException("dispatch_max must be an integer from 1 through 1000");
        }
    }
}
