package org.cao.backend.canonical;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * Typed canonical collections implemented by this backend, loaded from {@code canonical-fields.tsv}.
 * The resource is a pinned copy of the {@code campaigns}, {@code repositories}, {@code workflows} and
 * {@code runs} models in {@code server/spec/storage.tsp}; a test fails when the two diverge.
 */
public final class CanonicalContract {
    /** Native column kinds of the TypeSpec scalars. */
    public enum Kind { STRING, TIMESTAMP, BOOLEAN, BIGINT, NUMERIC, LINK }

    /** One canonical field; {@code parent} names the required or optional owning collection, or is null. */
    public record Field(String name, String column, Kind kind, boolean required, String parent) { }

    /**
     * One stored column. A link field flattens into an object marker plus relation, href and label
     * columns, as the generated storage layout does; {@code path} is the dotted source field.
     */
    public record Column(String path, String name, Kind kind, boolean required) { }

    /** One canonical collection, its table, its fields and its flattened storage columns. */
    public record Collection(String name, String table, List<Field> fields, List<Column> columns) {
        public Optional<Field> field(String fieldName) {
            return fields.stream().filter(f -> f.name().equals(fieldName)).findFirst();
        }
    }

    private static final String RESOURCE = "canonical-fields.tsv";
    private static final CanonicalContract INSTANCE = load();

    private final Map<String, Collection> collections;
    private final String digest;

    private CanonicalContract(Map<String, Collection> collections, String digest) {
        this.collections = collections;
        this.digest = digest;
    }

    public static CanonicalContract get() {
        return INSTANCE;
    }

    /** Collections in dependency order: parents before their children. */
    public List<Collection> collections() {
        return List.copyOf(collections.values());
    }

    public Optional<Collection> collection(String name) {
        return Optional.ofNullable(collections.get(name));
    }

    /** SHA-256 of the pinned field list; stored at provisioning and compared by every runtime open. */
    public String digest() {
        return digest;
    }

    static String snake(String camel) {
        StringBuilder out = new StringBuilder(camel.length() + 4);
        for (char c : camel.toCharArray()) {
            if (Character.isUpperCase(c)) {
                out.append('_').append(Character.toLowerCase(c));
            } else {
                out.append(c);
            }
        }
        return out.toString();
    }

    private static List<Column> columns(List<Field> fields) {
        List<Column> columns = new ArrayList<>();
        for (Field f : fields) {
            if (f.kind() == Kind.LINK) {
                columns.add(new Column(f.name(), f.column() + "_object", Kind.BOOLEAN, false));
                for (String member : List.of("relation", "href", "label")) {
                    columns.add(new Column(f.name() + "." + member, f.column() + "_" + member,
                        Kind.STRING, false));
                }
            } else {
                columns.add(new Column(f.name(), f.column(), f.kind(), f.required()));
            }
        }
        return List.copyOf(columns);
    }

    private static CanonicalContract load() {
        byte[] bytes;
        try (InputStream in = CanonicalContract.class.getResourceAsStream(RESOURCE)) {
            if (in == null) {
                throw new IllegalStateException("canonical field contract resource is missing");
            }
            bytes = in.readAllBytes();
        } catch (IOException e) {
            throw new IllegalStateException("canonical field contract resource unreadable", e);
        }
        Map<String, List<Field>> fields = new LinkedHashMap<>();
        for (String line : new String(bytes, StandardCharsets.UTF_8).split("\n")) {
            if (line.isBlank() || line.startsWith("#")) {
                continue;
            }
            String[] part = line.split("\t", -1);
            if (part.length != 5) {
                throw new IllegalStateException("invalid canonical field contract line");
            }
            Kind kind = Kind.valueOf(part[2].toUpperCase(java.util.Locale.ROOT));
            boolean required = "required".equals(part[3]);
            fields.computeIfAbsent(part[0], k -> new ArrayList<>()).add(new Field(part[1],
                snake(part[1]), kind, required, "-".equals(part[4]) ? null : part[4]));
        }
        Map<String, Collection> ordered = new LinkedHashMap<>();
        for (String name : List.of("campaigns", "repositories", "workflows", "runs")) {
            List<Field> list = fields.get(name);
            if (list == null || list.isEmpty()) {
                throw new IllegalStateException("canonical field contract lacks " + name);
            }
            ordered.put(name, new Collection(name, "canonical_" + name, List.copyOf(list),
                columns(list)));
        }
        try {
            String digest = HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes));
            return new CanonicalContract(ordered, digest);
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
