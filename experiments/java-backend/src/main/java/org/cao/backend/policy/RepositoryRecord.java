package org.cao.backend.policy;

import java.util.regex.Pattern;

/**
 * Minimal repository identity and state used for inventory partitioning. It mirrors the seven fields the
 * reference inventory reads; {@code pushedAt} and {@code defaultBranch} may be absent.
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

    public RepositoryRecord {
        if (id <= 0 || id > 9_007_199_254_740_991L) {
            throw new PolicyException("repository id must be a positive safe integer");
        }
        if (fullName == null || !REPOSITORY.matcher(fullName).matches()) {
            throw new PolicyException("repository metadata is malformed");
        }
    }

    /** Canonical bytes of one inventory line, identical to JavaScript {@code JSON.stringify}. */
    String canonicalJson() {
        StringBuilder json = new StringBuilder(192);
        json.append("{\"id\":").append(id).append(",\"full_name\":");
        JsonText.quote(json, fullName);
        json.append(",\"archived\":").append(archived).append(",\"disabled\":").append(disabled)
                .append(",\"private\":").append(isPrivate).append(",\"pushed_at\":");
        JsonText.quoteOrNull(json, pushedAt);
        json.append(",\"default_branch\":");
        JsonText.quoteOrNull(json, defaultBranch);
        return json.append('}').toString();
    }
}
