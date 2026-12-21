package org.cao.backend.canonical;

import com.fasterxml.jackson.core.JsonParser;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.Path;
import java.security.DigestInputStream;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.TreeMap;
import java.util.regex.Pattern;

/**
 * An operational canonical snapshot directory ({@code specs/dashboard-data.md} §5.2): a
 * {@code payload-hashes.json} manifest, compacted run and record JSONL shards and
 * {@code inventory-sources.json}. Opening verifies the manifest and every manifested shard hash;
 * {@link #forEachRow} re-verifies each shard against the bytes it parses, so a file changed after
 * verification is rejected. Behavior this backend does not implement fails explicitly.
 */
public final class Snapshot {
    static final long MAX_SHARD_BYTES = 64L << 20;
    private static final long MAX_INVENTORY_BYTES = 32L << 20;
    private static final long MAX_MANIFEST_BYTES = 4L << 20;
    private static final int MAX_MANIFEST_ENTRIES = 10_000;
    private static final Pattern SHA256 = Pattern.compile("[0-9a-fA-F]{64}");
    private static final ObjectMapper JSON = new ObjectMapper()
        .enable(JsonParser.Feature.STRICT_DUPLICATE_DETECTION)
        .enable(DeserializationFeature.USE_BIG_DECIMAL_FOR_FLOATS);

    /** Registered canonical collections owned by the run-identity phase of a snapshot. */
    private static final Set<String> RUN_PHASE = Set.of("campaigns", "repositories", "workflows", "runs",
        "experiments", "experimentAssignments");
    /** Remaining TypeSpec-registered collections plus local receipts; none is implemented yet. */
    private static final Set<String> RECORD_PHASE = Set.of("audits", "domains", "evals", "evalObservations",
        "friction", "graders", "graderObservations", "issues", "operationalValueEvidence",
        "operationalValues", "outputLifecycles", "skills", "tools", "workflowValueCollections",
        "transactions");

    private final Path root;
    private final Map<String, String> manifest;
    private final List<String> runShards;
    private final List<String> recordShards;
    private final String dataRevision;

    private Snapshot(Path root, Map<String, String> manifest, List<String> runShards,
        List<String> recordShards, String dataRevision) {
        this.root = root;
        this.manifest = manifest;
        this.runShards = runShards;
        this.recordShards = recordShards;
        this.dataRevision = dataRevision;
    }

    public String dataRevision() {
        return dataRevision;
    }

    public Map<String, String> manifest() {
        return Map.copyOf(manifest);
    }

    /** Verifies manifest, shard hashes and the inventory; reads no database. */
    public static Snapshot open(Path directory) {
        Path root;
        try {
            root = directory.toRealPath();
        } catch (IOException e) {
            throw new SnapshotException("snapshot directory is unavailable");
        }
        if (!Files.isDirectory(root)) {
            throw new SnapshotException("snapshot source must be a directory");
        }
        if (Files.exists(root.resolve("memory"), LinkOption.NOFOLLOW_LINKS)) {
            throw new SnapshotException("repository-memory evidence is not implemented by this backend");
        }
        Map<String, String> manifest = readManifest(root);
        List<String> runs = new ArrayList<>();
        List<String> records = new ArrayList<>();
        for (String name : manifest.keySet()) {
            if (name.startsWith("gh-aw-logs-shards/")) {
                throw new SnapshotException(
                    "raw activity JSONL is not supported; compacted run/record shards are required");
            } else if (name.startsWith("gh-aw-logs-runs/") && name.endsWith(".jsonl")) {
                runs.add(name);
            } else if (name.startsWith("gh-aw-logs-records/") && name.endsWith(".jsonl")) {
                records.add(name);
            }
        }
        if (runs.isEmpty()) {
            throw new SnapshotException("activity shard manifest is missing compacted run-information shards");
        }
        for (String name : concat(runs, records)) {
            String actual = streamHash(resolve(root, name));
            if (!actual.equalsIgnoreCase(manifest.get(name))) {
                throw new SnapshotException("payload hash mismatch for \"" + name + "\"");
            }
        }
        byte[] inventory = readBounded(resolveRegular(root, "inventory-sources.json"), MAX_INVENTORY_BYTES,
            "inventory-sources.json");
        requireNoInventoryRows(inventory);
        return new Snapshot(root, manifest, List.copyOf(runs), List.copyOf(records),
            DataRevision.compute(manifest, inventory, DataRevision.EMPTY_MEMORY));
    }

    /** Streams every record, run-identity shards first, verifying each shard's hash and header. */
    public void forEachRow(RowSink sink) {
        for (String name : runShards) {
            parse(name, "runs", sink);
        }
        for (String name : recordShards) {
            parse(name, "records", sink);
        }
    }

    private static List<String> concat(List<String> a, List<String> b) {
        List<String> all = new ArrayList<>(a);
        all.addAll(b);
        return all;
    }

    private static Map<String, String> readManifest(Path root) {
        byte[] bytes = readBounded(resolveRegular(root, "payload-hashes.json"), MAX_MANIFEST_BYTES,
            "payload manifest");
        JsonNode node;
        try {
            node = JSON.readTree(bytes);
        } catch (IOException e) {
            throw new SnapshotException("parse payload manifest: invalid JSON");
        }
        if (node == null || !node.isObject() || node.isEmpty()) {
            throw new SnapshotException("payload manifest is empty or not an object");
        }
        if (node.size() > MAX_MANIFEST_ENTRIES) {
            throw new SnapshotException("payload manifest has too many entries");
        }
        Map<String, String> manifest = new TreeMap<>();
        node.fields().forEachRemaining(entry -> {
            String name = entry.getKey();
            if (!safeName(name)) {
                throw new SnapshotException("manifest path \"" + name + "\" is unsafe");
            }
            JsonNode hash = entry.getValue();
            if (!hash.isTextual() || !SHA256.matcher(hash.textValue()).matches()) {
                throw new SnapshotException("manifest hash for \"" + name + "\" is not SHA-256");
            }
            manifest.put(name, hash.textValue().toLowerCase(Locale.ROOT));
        });
        return manifest;
    }

    private static boolean safeName(String name) {
        if (name.isEmpty() || name.startsWith("/") || name.indexOf('\\') >= 0 || name.indexOf('\0') >= 0) {
            return false;
        }
        for (String segment : name.split("/", -1)) {
            if (segment.isEmpty() || ".".equals(segment) || "..".equals(segment)) {
                return false;
            }
        }
        return true;
    }

    /** Inventory rows are not ingested yet; non-empty ones are refused instead of silently ignored. */
    private static void requireNoInventoryRows(byte[] inventory) {
        JsonNode node;
        try {
            node = JSON.readTree(inventory);
        } catch (IOException e) {
            throw new SnapshotException("inventory-sources.json must be valid JSON");
        }
        if (node == null || !node.isObject()) {
            throw new SnapshotException("inventory-sources.json must be an object");
        }
        for (String name : List.of("campaigns", "repositories", "workflows")) {
            JsonNode rows = node.get(name);
            if (rows != null && !(rows.isArray() && rows.isEmpty())) {
                throw new SnapshotException("inventory " + name + " rows are not implemented by this backend");
            }
        }
    }

    private void parse(String name, String kind, RowSink sink) {
        byte[] bytes = readBounded(resolve(root, name), MAX_SHARD_BYTES, name);
        if (!DataRevision.sha256Hex(bytes).equalsIgnoreCase(manifest.get(name))) {
            throw new SnapshotException("payload hash mismatch while ingesting \"" + name + "\"");
        }
        long expected = -1;
        long count = 0;
        boolean header = false;
        int line = 0;
        int start = 0;
        while (start < bytes.length) {
            int end = start;
            while (end < bytes.length && bytes[end] != '\n') {
                end++;
            }
            line++;
            int stop = end > start && bytes[end - 1] == '\r' ? end - 1 : end;
            String text = new String(bytes, start, stop - start, StandardCharsets.UTF_8);
            start = end + 1;
            if (text.isBlank()) {
                continue;
            }
            ObjectNode envelope = envelope(name, line, text);
            String type = envelope.path("kind").asText("");
            if ("metadata".equals(type)) {
                JsonNode records = envelope.get("records");
                String phase = envelope.path("phase").asText("");
                if (header || count != 0 || records == null || !records.isIntegralNumber()
                    || !records.canConvertToLong() || records.longValue() < 0
                    || !phase.isEmpty() && !phase.equals(kind)) {
                    throw new SnapshotException("normalized shard metadata is invalid in " + name);
                }
                header = true;
                expected = records.longValue();
                continue;
            }
            if (!"record".equals(type)) {
                throw new SnapshotException(name + ":" + line + " has unsupported canonical envelope");
            }
            if (!header) {
                throw new SnapshotException("normalized shard requires its metadata header before records");
            }
            String collection = envelope.path("collection").asText("");
            boolean runPhase = RUN_PHASE.contains(collection);
            if (!runPhase && !RECORD_PHASE.contains(collection)) {
                throw new SnapshotException("normalized shard collection is not registered by TypeSpec");
            }
            if (runPhase != "runs".equals(kind)) {
                throw new SnapshotException("normalized collection is in the wrong shard phase");
            }
            if (!ColumnRegistry.COLLECTIONS.contains(collection)) {
                throw new SnapshotException("collection \"" + collection + "\" is not implemented by this backend");
            }
            JsonNode record = envelope.get("record");
            if (record == null || !record.isObject()) {
                throw new SnapshotException(name + ":" + line + " record must be an object");
            }
            sink.accept(collection, (ObjectNode) record);
            count++;
        }
        if (!header || expected != count) {
            throw new SnapshotException("normalized shard record count does not match its metadata in " + name);
        }
    }

    private static ObjectNode envelope(String name, int line, String text) {
        try {
            JsonNode node = JSON.readTree(text);
            if (node != null && node.isObject()) {
                return (ObjectNode) node;
            }
        } catch (JsonProcessingException e) {
            // reported below without echoing source content
        }
        throw new SnapshotException(name + ":" + line + " must contain valid canonical JSON");
    }

    private static Path resolve(Path root, String name) {
        return resolveRegular(root, name);
    }

    /** A regular file strictly inside the snapshot root; symlinks and traversal are refused. */
    private static Path resolveRegular(Path root, String name) {
        Path path = root.resolve(name).normalize();
        try {
            if (!path.startsWith(root) || !Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)
                || !path.toRealPath().startsWith(root)) {
                throw new SnapshotException("read manifested payload \"" + name + "\": unavailable");
            }
        } catch (IOException e) {
            throw new SnapshotException("read manifested payload \"" + name + "\": unavailable");
        }
        return path;
    }

    private static byte[] readBounded(Path path, long limit, String label) {
        try {
            if (Files.size(path) > limit) {
                throw new SnapshotException(label + " exceeds the size limit");
            }
            return Files.readAllBytes(path);
        } catch (IOException e) {
            throw new SnapshotException("read " + label + ": unavailable");
        }
    }

    private static String streamHash(Path path) {
        try (InputStream in = Files.newInputStream(path)) {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            try (DigestInputStream hashed = new DigestInputStream(in, digest)) {
                hashed.transferTo(java.io.OutputStream.nullOutputStream());
            }
            return HexFormat.of().formatHex(digest.digest());
        } catch (IOException | NoSuchAlgorithmException e) {
            throw new SnapshotException("read manifested payload: unavailable");
        }
    }
}
