package org.cao.backend.policy;

import java.util.regex.Pattern;

/**
 * Repository identity evidence used for deterministic inventory partitioning. The canonical text matches
 * the reference resolver's {@code JSON.stringify} of the same seven fields, so inventory versions agree.
 */
public record RepositoryMetadata(
        long id,
        String fullName,
        boolean archived,
        boolean disabled,
        boolean isPrivate,
        String pushedAt,
        String defaultBranch) {
    private static final Pattern REPOSITORY = Pattern.compile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$");
    private static final long MAX_SAFE_ID = 9_007_199_254_740_991L;

    public RepositoryMetadata {
        if (id <= 0 || id > MAX_SAFE_ID) {
            throw new PolicyException("repository id must be a positive safe integer");
        }
        if (fullName == null || !REPOSITORY.matcher(fullName).matches()) {
            throw new PolicyException("repository metadata must use owner/repository form");
        }
    }

    String canonicalJson() {
        StringBuilder out = new StringBuilder(160);
        out.append("{\"id\":").append(id).append(",\"full_name\":");
        JsText.quote(out, fullName);
        out.append(",\"archived\":").append(archived).append(",\"disabled\":").append(disabled)
                .append(",\"private\":").append(isPrivate).append(",\"pushed_at\":");
        JsText.quoteOrNull(out, pushedAt);
        out.append(",\"default_branch\":");
        JsText.quoteOrNull(out, defaultBranch);
        return out.append('}').toString();
    }
}
