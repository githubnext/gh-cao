package org.cao.backend.policy;

import java.nio.charset.StandardCharsets;

/**
 * Canonical text of inventory rows, byte-identical to the reference {@code JSON.stringify} (well-formed):
 * only the quote, backslash and C0 controls are escaped, lone surrogates become lowercase {@code \\udxxx},
 * and everything else (including U+2028 and U+007F) is emitted literally as UTF-8.
 */
final class JsonText {
    private JsonText() { }

    static byte[] row(RepositoryMetadata repository) {
        StringBuilder text = new StringBuilder(160);
        text.append("{\"id\":").append(repository.id())
                .append(",\"full_name\":").append(quote(repository.fullName()))
                .append(",\"archived\":").append(repository.archived())
                .append(",\"disabled\":").append(repository.disabled())
                .append(",\"private\":").append(repository.isPrivate())
                .append(",\"pushed_at\":").append(nullable(repository.pushedAt()))
                .append(",\"default_branch\":").append(nullable(repository.defaultBranch()))
                .append('}');
        return text.toString().getBytes(StandardCharsets.UTF_8);
    }

    private static String nullable(String value) {
        return value == null ? "null" : quote(value);
    }

    static String quote(String value) {
        StringBuilder out = new StringBuilder(value.length() + 2).append('"');
        for (int index = 0; index < value.length(); index++) {
            char c = value.charAt(index);
            if (Character.isHighSurrogate(c) && index + 1 < value.length()
                    && Character.isLowSurrogate(value.charAt(index + 1))) {
                out.append(c).append(value.charAt(++index));
                continue;
            }
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\b' -> out.append("\\b");
                case '\f' -> out.append("\\f");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    if (c < 0x20 || Character.isSurrogate(c)) {
                        out.append(String.format("\\u%04x", (int) c));
                    } else {
                        out.append(c);
                    }
                }
            }
        }
        return out.append('"').toString();
    }
}
