package org.cao.backend.canonical;

import com.fasterxml.jackson.databind.JsonNode;
import java.math.BigDecimal;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.format.DateTimeParseException;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.regex.Pattern;

/**
 * Validates one canonical record against {@link CanonicalContract} and types it. Fields the contract
 * does not name are upstream facts and are dropped, as the Go writer drops fields without a column;
 * a field the contract names with the wrong JSON type, a missing required field, or an invalid
 * timestamp is rejected rather than coerced.
 */
final class CanonicalRowParser {
    /** Go's auditInstant expression: RFC 3339 with an explicit offset. */
    private static final Pattern INSTANT = Pattern.compile(
        "\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}([.]\\d+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])");
    private static final Set<String> EVIDENCE_CLOCK = Set.of("observedAt", "createdAt", "startedAt",
        "completedAt", "updatedAt");
    private static final int MAX_STRING = 1 << 20;

    private CanonicalRowParser() { }

    static CanonicalRow parse(CanonicalContract.Collection collection, JsonNode record, long ordinal) {
        if (record == null || !record.isObject()) {
            throw new SnapshotException(collection.name() + " record must be an object");
        }
        Map<String, Object> values = new HashMap<>();
        Set<String> present = new HashSet<>();
        for (CanonicalContract.Field field : collection.fields()) {
            JsonNode node = record.get(field.name());
            if (node == null) {
                if (field.required()) {
                    throw new SnapshotException(collection.name() + "." + field.name() + " is required");
                }
                continue;
            }
            present.add(field.name());
            if (node.isNull()) {
                if (field.required()) {
                    throw new SnapshotException(collection.name() + "." + field.name()
                        + " must not be null");
                }
                continue;
            }
            values.put(field.name(), typed(collection, field, node));
        }
        Object id = values.get("id");
        if (!(id instanceof String text) || text.isEmpty()) {
            throw new SnapshotException(collection.name() + " record requires a nonempty string id");
        }
        for (CanonicalContract.Field field : collection.fields()) {
            if (field.required() && field.parent() != null && ((String) values.get(field.name())).isEmpty()) {
                throw new SnapshotException(collection.name() + "." + field.name() + " must not be empty");
            }
        }
        return new CanonicalRow(collection.name(), text, ordinal, Map.copyOf(values), Set.copyOf(present));
    }

    /** The latest evidence timestamp contributed by a row, used as the dataset's source clock. */
    static Instant evidenceClock(CanonicalRow row) {
        Instant latest = null;
        for (String field : EVIDENCE_CLOCK) {
            if (row.values().get(field) instanceof Instant instant
                && (latest == null || instant.isAfter(latest))) {
                latest = instant;
            }
        }
        return latest;
    }

    private static Object typed(CanonicalContract.Collection collection,
        CanonicalContract.Field field, JsonNode node) {
        String where = collection.name() + "." + field.name();
        switch (field.kind()) {
            case STRING:
                if (!node.isTextual() || node.textValue().length() > MAX_STRING
                    || node.textValue().indexOf('\0') >= 0) {
                    throw new SnapshotException(where + " must be a bounded string without NUL");
                }
                return node.textValue();
            case TIMESTAMP:
                return instant(where, node);
            case BOOLEAN:
                if (!node.isBoolean()) {
                    throw new SnapshotException(where + " must be a boolean");
                }
                return node.booleanValue();
            case BIGINT:
                if (!node.isIntegralNumber() || !node.canConvertToLong()) {
                    throw new SnapshotException(where + " must be a 64-bit integer");
                }
                return node.longValue();
            case NUMERIC:
                if (!node.isNumber()) {
                    throw new SnapshotException(where + " must be a finite number");
                }
                BigDecimal decimal = node.decimalValue();
                if (decimal.precision() > 1000 || Math.abs((long) decimal.scale()) > 1000) {
                    throw new SnapshotException(where + " is out of range");
                }
                return decimal;
            case LINK:
                return link(where, node);
            default:
                throw new IllegalStateException("unhandled kind " + field.kind());
        }
    }

    private static Instant instant(String where, JsonNode node) {
        if (!node.isTextual() || !INSTANT.matcher(node.textValue()).matches()) {
            throw new SnapshotException(where + " must be an RFC 3339 timestamp with an offset");
        }
        try {
            return OffsetDateTime.parse(node.textValue()).toInstant();
        } catch (DateTimeParseException e) {
            throw new SnapshotException(where + " is not a valid timestamp");
        }
    }

    /** Object links only; the Go scalar-URL shorthand is rejected explicitly, not guessed at. */
    private static CanonicalRow.Link link(String where, JsonNode node) {
        if (!node.isObject()) {
            throw new SnapshotException(where + " must be a link object (scalar links are not implemented)");
        }
        String[] member = new String[3];
        String[] names = {"relation", "href", "label"};
        for (int i = 0; i < names.length; i++) {
            JsonNode child = node.get(names[i]);
            if (child == null || child.isNull()) {
                continue;
            }
            if (!child.isTextual() || child.textValue().length() > MAX_STRING) {
                throw new SnapshotException(where + "." + names[i] + " must be a string");
            }
            member[i] = child.textValue();
        }
        return new CanonicalRow.Link(member[0], member[1], member[2]);
    }
}
