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
import java.util.Set;

/**
 * The typed columns of the implemented canonical collections. The registry resource is a read-only
 * derivation of {@code server/internal/postgresx/schema.gen.go} (generated from
 * {@code server/spec/storage.tsp}); its digest is the storage contract identity.
 */
public final class ColumnRegistry {
    /** Collections implemented by this slice, all in the run-identity phase of a snapshot. */
    public static final List<String> COLLECTIONS = List.of("campaigns", "repositories", "workflows", "runs");

    /** TypeSpec {@code @parent} requirements: these relationships must be present and nonempty. */
    private static final Map<String, Set<String>> REQUIRED_PARENTS = Map.of(
        "workflows", Set.of("repositoryId"),
        "runs", Set.of("repositoryId", "workflowId"));

    private static final ColumnRegistry INSTANCE = load();

    private final Map<String, List<ColumnSpec>> columns;
    private final String digest;

    private ColumnRegistry(Map<String, List<ColumnSpec>> columns, String digest) {
        this.columns = columns;
        this.digest = digest;
    }

    public static ColumnRegistry get() {
        return INSTANCE;
    }

    public List<ColumnSpec> columns(String collection) {
        List<ColumnSpec> list = columns.get(collection);
        if (list == null) {
            throw new IllegalArgumentException("collection is not implemented: " + collection);
        }
        return list;
    }

    /** SHA-256 hex of the registry resource: the schema contract a runtime verifies before use. */
    public String digest() {
        return digest;
    }

    private static ColumnRegistry load() {
        byte[] bytes;
        try (InputStream in = ColumnRegistry.class.getResourceAsStream("canonical-columns.tsv")) {
            if (in == null) {
                throw new IllegalStateException("canonical column registry resource is missing");
            }
            bytes = in.readAllBytes();
        } catch (IOException e) {
            throw new IllegalStateException("canonical column registry unreadable", e);
        }
        Map<String, List<ColumnSpec>> parsed = new LinkedHashMap<>();
        for (String collection : COLLECTIONS) {
            parsed.put(collection, new ArrayList<>());
        }
        for (String line : new String(bytes, StandardCharsets.UTF_8).split("\n")) {
            if (line.isBlank() || line.startsWith("#")) {
                continue;
            }
            String[] f = line.split("\t", -1);
            if (f.length != 6 || !parsed.containsKey(f[0])) {
                throw new IllegalStateException("malformed canonical column registry line");
            }
            boolean required = "true".equals(f[5])
                || REQUIRED_PARENTS.getOrDefault(f[0], Set.of()).contains(f[1]);
            parsed.get(f[0]).add(new ColumnSpec(f[1], f[2], f[3], f[4], required));
        }
        parsed.replaceAll((k, v) -> List.copyOf(v));
        try {
            return new ColumnRegistry(Map.copyOf(parsed),
                HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
