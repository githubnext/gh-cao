package org.cao.backend.canonical;

import com.fasterxml.jackson.core.JsonFactory;
import com.fasterxml.jackson.core.JsonParser;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.core.StreamReadFeature;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.json.JsonMapper;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;
import java.util.regex.Pattern;

/**
 * A verified operational snapshot directory (specs/dashboard-data.md section 36.1 and 36.2,
 * {@code payload-hashes.json}). Construction validates the manifest and the inventory document;
 * {@link #verifyShards()} hashes every shard. Entries must be {@code gh-aw-logs-runs/*.jsonl} or
 * {@code inventory-sources.json}. Run-owned record shards ({@code gh-aw-logs-records/}), repository
 * memory, raw activity JSONL, any other path, a symbolic link or a path escaping the directory fail
 * closed: those evidence classes are not implemented, so they are never silently dropped.
 */
public final class SnapshotManifest {
    static final String REVISION_DOMAIN = "java-canonical-snapshot:1";
    static final int MAX_MANIFEST_BYTES = 1 << 20;
    static final int MAX_ENTRIES = 10_000;
    static final long MAX_INVENTORY_BYTES = 64L << 20;
    private static final Pattern SHARD = Pattern.compile(
        "gh-aw-logs-runs/[A-Za-z0-9][A-Za-z0-9._-]{0,127}\\.jsonl");
    private static final Pattern SHA256 = Pattern.compile("[0-9a-fA-F]{64}");
    private static final String INVENTORY = "inventory-sources.json";

    /** One manifested run-phase shard. */
    public record Shard(String name, String sha256) { }

    private final Path root;
    private final List<Shard> shards;
    private final String inventoryHash;
    /** Sorted by name: the revision must not depend on JVM-specific hash-map iteration order. */
    private final Map<String, String> manifest;

    private SnapshotManifest(Path root, List<Shard> shards, String inventoryHash,
        Map<String, String> manifest) {
        this.root = root;
        this.shards = List.copyOf(shards);
        this.inventoryHash = inventoryHash;
        this.manifest = java.util.Collections.unmodifiableSortedMap(new TreeMap<>(manifest));
    }

    /** Reads and validates {@code payload-hashes.json}; run shards are ordered before record shards. */
    public static SnapshotManifest read(Path directory) {
        Path root;
        try {
            root = directory.toRealPath();
        } catch (IOException e) {
            throw new SnapshotException("snapshot directory is not readable");
        }
        if (Files.exists(root.resolve("memory").resolve("manifest.json"), LinkOption.NOFOLLOW_LINKS)
            || Files.exists(root.resolve("memory"), LinkOption.NOFOLLOW_LINKS)) {
            throw new SnapshotException("repository-memory evidence is not implemented");
        }
        byte[] bytes = readBounded(resolve(root, "payload-hashes.json"), MAX_MANIFEST_BYTES,
            "payload manifest");
        JsonNode node = parse(bytes, "payload manifest");
        if (!node.isObject() || node.isEmpty()) {
            throw new SnapshotException("payload manifest must be a non-empty object");
        }
        if (node.size() > MAX_ENTRIES) {
            throw new SnapshotException("payload manifest has too many entries");
        }
        Map<String, String> manifest = new TreeMap<>();
        List<Shard> runs = new ArrayList<>();
        String inventory = null;
        Iterator<Map.Entry<String, JsonNode>> entries = node.fields();
        while (entries.hasNext()) {
            Map.Entry<String, JsonNode> entry = entries.next();
            String name = entry.getKey();
            if (!entry.getValue().isTextual() || !SHA256.matcher(entry.getValue().asText()).matches()) {
                throw new SnapshotException("manifest hash is not SHA-256");
            }
            String hash = entry.getValue().asText().toLowerCase(java.util.Locale.ROOT);
            manifest.put(name, hash);
            if (INVENTORY.equals(name)) {
                inventory = hash;
            } else if (name.startsWith("gh-aw-logs-shards/")) {
                throw new SnapshotException(
                    "raw activity JSONL is not supported; compacted run/record shards are required");
            } else if (name.startsWith("gh-aw-logs-records/")) {
                throw new SnapshotException("run-owned record shards are not implemented");
            } else if (SHARD.matcher(name).matches()) {
                runs.add(new Shard(name, hash));
            } else {
                throw new SnapshotException("manifest path is unsupported or unsafe");
            }
        }
        if (runs.isEmpty()) {
            throw new SnapshotException(
                "activity shard manifest is missing compacted run-information shards");
        }
        runs.sort(java.util.Comparator.comparing(Shard::name));
        for (Shard shard : runs) {
            resolve(root, shard.name());
        }
        if (inventory == null) {
            throw new SnapshotException("payload manifest does not cover inventory-sources.json");
        }
        byte[] inventoryBytes = readBounded(resolve(root, INVENTORY), MAX_INVENTORY_BYTES,
            "inventory-sources.json");
        validateInventory(inventoryBytes);
        String inventoryHash = sha256(inventoryBytes);
        if (!inventory.equals(inventoryHash)) {
            throw new SnapshotException("payload hash mismatch for inventory-sources.json");
        }
        return new SnapshotManifest(root, runs, inventoryHash, manifest);
    }

    public List<Shard> shards() {
        return shards;
    }

    /** Streams every shard through SHA-256 and fails on the first mismatch, before any write. */
    public void verifyShards() {
        for (Shard shard : shards) {
            try (InputStream in = Files.newInputStream(path(shard))) {
                MessageDigest digest = MessageDigest.getInstance("SHA-256");
                byte[] buffer = new byte[64 * 1024];
                int read;
                while ((read = in.read(buffer)) >= 0) {
                    digest.update(buffer, 0, read);
                }
                if (!HexFormat.of().formatHex(digest.digest()).equals(shard.sha256())) {
                    throw new SnapshotException("payload hash mismatch for " + shard.name());
                }
            } catch (IOException e) {
                throw new SnapshotException("shard is unreadable: " + shard.name());
            } catch (NoSuchAlgorithmException e) {
                throw new IllegalStateException(e);
            }
        }
    }

    Path path(Shard shard) {
        return resolve(root, shard.name());
    }

    /** Deterministic identity of exactly these manifested bytes; not compatible with the Go revision. */
    public String dataRevision() {
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            digest.update((REVISION_DOMAIN + "\0").getBytes(StandardCharsets.UTF_8));
            for (Map.Entry<String, String> entry : manifest.entrySet()) {
                digest.update((entry.getKey() + "\0" + entry.getValue() + "\0")
                    .getBytes(StandardCharsets.UTF_8));
            }
            digest.update(("inventory\0" + inventoryHash).getBytes(StandardCharsets.UTF_8));
            return "sha256:" + HexFormat.of().formatHex(digest.digest());
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    private static void validateInventory(byte[] content) {
        JsonFactory factory = JsonFactory.builder().enable(StreamReadFeature.STRICT_DUPLICATE_DETECTION)
            .build();
        try (JsonParser parser = factory.createParser(content)) {
            if (parser.nextToken() != com.fasterxml.jackson.core.JsonToken.START_OBJECT) {
                throw new SnapshotException("inventory-sources.json must be a JSON object");
            }
            parser.skipChildren();
            if (parser.nextToken() != null) {
                throw new SnapshotException("inventory-sources.json has trailing content");
            }
        } catch (JsonProcessingException e) {
            throw new SnapshotException("inventory-sources.json is not valid JSON");
        } catch (IOException e) {
            throw new SnapshotException("inventory-sources.json is unreadable");
        }
    }

    /** Resolves a name inside the snapshot root, rejecting symlinks and anything outside it. */
    private static Path resolve(Path root, String name) {
        Path path = root.resolve(name).normalize();
        try {
            if (!path.startsWith(root) || !Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)
                || !path.toRealPath().equals(path)) {
                throw new SnapshotException("manifested file is missing, linked or outside the snapshot");
            }
        } catch (IOException e) {
            throw new SnapshotException("manifested file is unreadable");
        }
        return path;
    }

    private static byte[] readBounded(Path path, long limit, String what) {
        try (InputStream in = Files.newInputStream(path)) {
            byte[] bytes = in.readNBytes((int) Math.min(limit + 1, Integer.MAX_VALUE - 8));
            if (bytes.length > limit) {
                throw new SnapshotException(what + " exceeds its size limit");
            }
            return bytes;
        } catch (IOException e) {
            throw new SnapshotException(what + " is unreadable");
        }
    }

    private static String sha256(byte[] bytes) {
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    static ObjectMapper strictMapper() {
        ObjectMapper mapper = JsonMapper.builder().enable(StreamReadFeature.STRICT_DUPLICATE_DETECTION)
            .build();
        mapper.enable(DeserializationFeature.USE_BIG_DECIMAL_FOR_FLOATS);
        mapper.enable(DeserializationFeature.FAIL_ON_TRAILING_TOKENS);
        return mapper;
    }

    private static JsonNode parse(byte[] bytes, String what) {
        try {
            return strictMapper().readTree(bytes);
        } catch (IOException e) {
            throw new SnapshotException(what + " is not valid canonical JSON");
        }
    }
}
