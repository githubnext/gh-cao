package org.cao.backend.canonical;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.math.BigDecimal;
import java.nio.charset.StandardCharsets;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Binds one canonical record to its typed columns, mirroring {@code entityColumn.bind} and
 * {@code normalizeProjectedFacts} of {@code server/internal/postgresx}. Fields outside the TypeSpec
 * registry are not persisted; type mismatches, conflicting recomputable facts and absent required
 * identities fail instead of being coerced.
 */
final class RowBinder {
    private static final Pattern INSTANT = Pattern.compile(
        "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}([.]\\d+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$");
    private static final Pattern COORDINATE = Pattern.compile(
        "^([A-Za-z0-9][A-Za-z0-9-]*)/([A-Za-z0-9._-]+)$");
    private static final List<String> RUN_CLOCK = List.of("createdAt", "startedAt", "completedAt", "updatedAt");

    private RowBinder() { }

    static BoundRow bind(String collection, ObjectNode source, OffsetDateTime ingestedAt) {
        ObjectNode record = normalize(collection, source);
        StringBuilder present = new StringBuilder();
        List<Object> values = new ArrayList<>();
        for (ColumnSpec column : ColumnRegistry.get().columns(collection)) {
            JsonNode value = lookup(record, column.field());
            present.append(value != null ? '1' : '0');
            Object bound = bindValue(collection, column, value);
            if (column.required() && (bound == null || bound.toString().isEmpty())) {
                throw new SnapshotException(collection + "." + column.field() + " is required");
            }
            values.add(bound);
        }
        String id = (String) values.get(idIndex(collection));
        OffsetDateTime runAt = null;
        if ("runs".equals(collection)) {
            runAt = ingestedAt;
            for (String field : RUN_CLOCK) {
                JsonNode value = record.get(field);
                if (value != null && !value.isNull()) {
                    runAt = (OffsetDateTime) bindValue(collection,
                        new ColumnSpec(field, field, "timestamp", "TIMESTAMPTZ", false), value);
                    break;
                }
            }
        }
        return new BoundRow(id, java.util.Collections.unmodifiableList(values), present.toString(), runAt);
    }

    private static int idIndex(String collection) {
        List<ColumnSpec> columns = ColumnRegistry.get().columns(collection);
        for (int i = 0; i < columns.size(); i++) {
            if ("id".equals(columns.get(i).field())) {
                return i;
            }
        }
        throw new IllegalStateException("registry has no id column for " + collection);
    }

    /** Child of a link: a scalar URL supplies href, relation and a derived label (DLS-LINK-001). */
    private static JsonNode lookup(ObjectNode record, String field) {
        int dot = field.indexOf('.');
        if (dot < 0) {
            return record.get(field);
        }
        String parent = field.substring(0, dot);
        String child = field.substring(dot + 1);
        int next = child.indexOf('.');
        if (next >= 0) {
            child = child.substring(0, next);
        }
        JsonNode value = record.get(parent);
        if (value == null) {
            return null;
        }
        if (value.isTextual() && parent.endsWith("Link")) {
            String relation = parent.substring(0, parent.length() - "Link".length());
            return switch (child) {
                case "href" -> value;
                case "relation" -> new com.fasterxml.jackson.databind.node.TextNode(relation);
                case "label" -> new com.fasterxml.jackson.databind.node.TextNode(
                    label(relation, value.textValue()));
                default -> null;
            };
        }
        return value.isObject() ? value.get(child) : null;
    }

    private static String label(String relation, String href) {
        int slash = href.lastIndexOf('/');
        if ("run".equals(relation) && slash >= 0 && slash < href.length() - 1) {
            return "View run " + href.substring(slash + 1);
        }
        return "View " + relation;
    }

    private static Object bindValue(String collection, ColumnSpec column, JsonNode value) {
        if (value == null || value.isNull()) {
            return null;
        }
        String where = collection + "." + column.field();
        switch (column.kind()) {
            case "object":
                if (value.isObject() || value.isTextual()) {
                    return Boolean.TRUE;
                }
                break;
            case "boolean":
                if (value.isBoolean()) {
                    return value.booleanValue();
                }
                break;
            case "numeric":
                return numeric(where, column, value);
            case "timestamp":
                if (value.isTextual() && INSTANT.matcher(value.textValue()).matches()) {
                    try {
                        return OffsetDateTime.parse(value.textValue()).withOffsetSameInstant(ZoneOffset.UTC);
                    } catch (DateTimeParseException e) {
                        throw new SnapshotException(where + ": invalid canonical timestamp");
                    }
                }
                throw new SnapshotException(where + ": invalid canonical timestamp");
            default:
                if (value.isTextual()) {
                    return value.textValue();
                }
                break;
        }
        throw new SnapshotException(where + ": invalid native field type");
    }

    private static Object numeric(String where, ColumnSpec column, JsonNode value) {
        if (!value.isNumber()) {
            throw new SnapshotException(where + ": expected a native number");
        }
        if ("BIGINT".equals(column.sql())) {
            if (value.isIntegralNumber() && value.canConvertToLong()) {
                return value.longValue();
            }
            throw new SnapshotException(where + ": expected an int64");
        }
        BigDecimal decimal = value.decimalValue();
        return decimal;
    }

    /** Recomputable owner/repository facts and the workflow campaign slug, as the Go adapter derives them. */
    private static ObjectNode normalize(String collection, ObjectNode source) {
        ObjectNode row = source;
        switch (collection) {
            case "workflows" -> {
                JsonNode slug = source.get("campaign");
                if (isAbsent(source.get("campaignId")) && slug != null && !slug.isNull()
                    && !(slug.isTextual() && slug.textValue().isEmpty())) {
                    if (!slug.isTextual() || slug.textValue().isBlank()) {
                        throw new SnapshotException("workflow.campaign must be a nonempty slug");
                    }
                    row = source.deepCopy();
                    row.put("campaignId", "campaign:dashboard-sources:" + encode(slug.textValue().strip()));
                }
            }
            case "repositories" -> row = coordinate(source, "fullName", "owner", "name");
            case "runs" -> row = coordinate(source, "repositoryFullName", "owner", "repository");
            default -> { }
        }
        return row;
    }

    private static boolean isAbsent(JsonNode node) {
        return node == null || node.isNull();
    }

    private static ObjectNode coordinate(ObjectNode source, String field, String owner, String repository) {
        JsonNode value = source.get(field);
        if (value == null || value.isNull()) {
            return source;
        }
        Matcher parts = value.isTextual() ? COORDINATE.matcher(value.textValue()) : null;
        if (parts == null || !parts.matches()) {
            throw new SnapshotException(field + " must be an owner/repository coordinate");
        }
        ObjectNode row = source.deepCopy();
        String[] names = {owner, repository};
        for (int i = 0; i < names.length; i++) {
            JsonNode existing = source.get(names[i]);
            if (existing != null && !(existing.isTextual() && existing.textValue().equals(parts.group(i + 1)))) {
                throw new SnapshotException(names[i] + " conflicts with recomputable " + field);
            }
            row.put(names[i], parts.group(i + 1));
        }
        return row;
    }

    /** Percent-encoding of {@code model.EncodeCoordinate}: unreserved set {@code -_.!~*'()} kept. */
    static String encode(String value) {
        StringBuilder out = new StringBuilder();
        for (byte b : value.getBytes(StandardCharsets.UTF_8)) {
            char c = (char) (b & 0xff);
            if (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
                || "-_.!~*'()".indexOf(c) >= 0) {
                out.append(c);
            } else {
                out.append('%').append(Character.toUpperCase(Character.forDigit((b >> 4) & 15, 16)))
                    .append(Character.toUpperCase(Character.forDigit(b & 15, 16)));
            }
        }
        return out.toString();
    }
}
