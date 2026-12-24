package org.cao.backend.policy;

import com.fasterxml.jackson.databind.JsonNode;
import java.util.regex.Pattern;

/**
 * Inventory metadata of one enrolled repository, validated like the reference loader: positive safe-integer
 * id, exact {@code owner/repository} name and boolean flags. Pushed time and default branch may be null.
 */
public record RepositoryMetadata(
        long id,
        String fullName,
        boolean archived,
        boolean disabled,
        boolean isPrivate,
        String pushedAt,
        String defaultBranch) {
    private static final long MAX_SAFE_INTEGER = 9_007_199_254_740_991L;
    private static final Pattern REPOSITORY = Pattern.compile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$");

    public RepositoryMetadata {
        if (id < 1 || id > MAX_SAFE_INTEGER || fullName == null || !REPOSITORY.matcher(fullName).matches()
                || fullName.endsWith("/.") || fullName.endsWith("/..")) {
            throw new PolicyException("repository metadata is malformed or does not match the enrolled identity");
        }
    }

    /** Strict conversion of an adapter-supplied JSON object; wrong types are fatal, never coerced. */
    public static RepositoryMetadata fromJson(JsonNode node) {
        if (node == null || !node.isObject() || !node.path("id").isIntegralNumber() || !node.path("id").canConvertToLong()
                || !node.path("full_name").isTextual() || !node.path("archived").isBoolean()
                || !node.path("disabled").isBoolean() || !node.path("private").isBoolean()
                || !nullableText(node.get("pushed_at")) || !nullableText(node.get("default_branch"))) {
            throw new PolicyException("repository metadata is malformed or does not match the enrolled identity");
        }
        return new RepositoryMetadata(node.get("id").asLong(), node.get("full_name").asText(),
                node.get("archived").asBoolean(), node.get("disabled").asBoolean(), node.get("private").asBoolean(),
                text(node.get("pushed_at")), text(node.get("default_branch")));
    }

    private static boolean nullableText(JsonNode node) {
        return node != null && (node.isNull() || node.isTextual());
    }

    private static String text(JsonNode node) {
        return node.isNull() ? null : node.asText();
    }
}
