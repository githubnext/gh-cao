package org.cao.backend.policy;

import java.util.regex.Pattern;

/**
 * Repository metadata evidence used for inventory partitioning (specs/control-architecture.md §4.5).
 * Supplied by a caller-owned adapter; this module performs no GitHub requests.
 *
 * @param pushedAt nullable ISO timestamp exactly as reported
 * @param defaultBranch nullable
 */
public record RepositoryRecord(
        long id,
        String fullName,
        boolean archived,
        boolean disabled,
        boolean isPrivate,
        String pushedAt,
        String defaultBranch) {
    private static final Pattern REPOSITORY = Pattern.compile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$");
    private static final long MAX_SAFE_INTEGER = 9_007_199_254_740_991L;

    public RepositoryRecord {
        if (id <= 0 || id > MAX_SAFE_INTEGER || fullName == null || !REPOSITORY.matcher(fullName).matches()) {
            throw new PolicyException("repository metadata is malformed");
        }
    }
}
