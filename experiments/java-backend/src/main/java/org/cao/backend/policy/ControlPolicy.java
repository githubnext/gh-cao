package org.cao.backend.policy;

import java.util.List;
import java.util.Map;

/** Validated subset of {@code .github/workflows/cao.json} control-plane policy (version 1). */
public record ControlPolicy(
        String digest,
        Scope scope,
        Inventory inventory,
        Defaults defaults,
        Map<String, Campaign> campaigns,
        Map<String, Workflow> workflows) {

    /** Owner and repository allow-lists; empty means "not restricted by this list". */
    public record Scope(List<String> owners, List<String> repositories) { }

    /** Scan, cell and batch ceilings (§5.3); absent members take the schema defaults. */
    public record Inventory(int maxScanRepositories, int cellCount, int cellIndex, int batchSize, int batchIndex) {
        public static final Inventory DEFAULTS = new Inventory(1000, 1, 0, 100_000, 0);
    }

    /** Nullable members mean the declaration is absent. */
    public record Defaults(Mode mode, Integer maxRepositories, Integer rolloutPercent) { }

    public record Worker(String workflow, boolean enabled, Mode maxMode) { }

    public record Campaign(
            boolean enabled,
            Mode mode,
            Integer maxRepositories,
            Integer rolloutPercent,
            Map<String, Mode> targets,
            Map<String, Worker> workers) { }

    /** A standalone workflow keyed by its exact compiled slug (§4.5, §5.3). */
    public record Workflow(
            boolean enabled,
            Mode mode,
            Mode maxMode,
            Integer maxRepositories,
            Integer rolloutPercent,
            Map<String, Mode> targets) { }
}
