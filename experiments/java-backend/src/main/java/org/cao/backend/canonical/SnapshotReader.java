package org.cao.backend.canonical;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.io.BufferedInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.security.DigestInputStream;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Instant;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.function.BooleanSupplier;
import java.util.function.Consumer;

/**
 * Streams the run-phase shards of a {@link SnapshotManifest} as typed {@link CanonicalRow}s
 * (specs/dashboard-data.md sections 36.2 and 36.3). Each shard must begin with a metadata header whose
 * {@code records} count matches the records read, may only name implemented collections, and must hash to
 * its manifest entry over the exact bytes read. A violation throws {@link SnapshotException}; the caller
 * must then discard everything it received, so a partly read shard is never published.
 */
public final class SnapshotReader {
    static final int MAX_LINE_BYTES = 16 << 20;
    static final long MAX_ROWS = 500_000;
    private static final ObjectMapper JSON = SnapshotManifest.strictMapper();

    /** Rows streamed per collection and the newest evidence timestamp seen. */
    public record Summary(Map<String, Long> counts, Instant evidenceClock) { }

    private SnapshotReader() { }

    /**
     * Streams every shard; rows reach {@code sink} in manifest order. A shard's hash is checked over the
     * exact bytes read only once it is fully read, so a caller must run {@link SnapshotManifest#verifyShards()}
     * first when it needs verification before any side effect, and must discard received rows on failure.
     */
    public static Summary read(SnapshotManifest manifest, Consumer<CanonicalRow> sink,
        BooleanSupplier cancelled) {
        Map<String, Long> counts = new LinkedHashMap<>();
        CanonicalContract contract = CanonicalContract.get();
        for (CanonicalContract.Collection collection : contract.collections()) {
            counts.put(collection.name(), 0L);
        }
        Instant clock = null;
        long total = 0;
        for (SnapshotManifest.Shard shard : manifest.shards()) {
            long records = -1;
            long seen = 0;
            boolean header = false;
            MessageDigest digest = digest();
            try (InputStream in = new BufferedInputStream(new DigestInputStream(
                Files.newInputStream(manifest.path(shard)), digest), 64 * 1024)) {
                long line = 0;
                byte[] content;
                while ((content = nextLine(in)) != null) {
                    line++;
                    if (cancelled.getAsBoolean()) {
                        throw new SnapshotException("ingestion cancelled");
                    }
                    if (isBlank(content)) {
                        continue;
                    }
                    JsonNode envelope = parse(shard, line, content);
                    String kind = envelope.path("kind").asText("");
                    if ("metadata".equals(kind)) {
                        if (header || seen != 0) {
                            throw new SnapshotException("normalized shard metadata is invalid");
                        }
                        records = metadata(envelope);
                        header = true;
                        continue;
                    }
                    if (!"record".equals(kind) || !header) {
                        throw new SnapshotException(shard.name() + ":" + line
                            + " is not a record after the metadata header");
                    }
                    if (++total > MAX_ROWS) {
                        throw new SnapshotException("snapshot exceeds the bounded row budget");
                    }
                    String name = envelope.path("collection").asText("");
                    CanonicalContract.Collection collection = contract.collection(name)
                        .orElseThrow(() -> new SnapshotException(
                            "collection is not implemented by this backend: " + name));
                    CanonicalRow row = CanonicalRowParser.parse(collection, envelope.get("record"),
                        counts.get(name));
                    counts.merge(name, 1L, Long::sum);
                    seen++;
                    Instant instant = CanonicalRowParser.evidenceClock(row);
                    if (instant != null && (clock == null || instant.isAfter(clock))) {
                        clock = instant;
                    }
                    sink.accept(row);
                }
            } catch (IOException e) {
                throw new SnapshotException("shard is unreadable: " + shard.name());
            }
            if (!header || records != seen) {
                throw new SnapshotException("normalized shard record count does not match its metadata");
            }
            if (!HexFormat.of().formatHex(digest.digest()).equals(shard.sha256())) {
                throw new SnapshotException("payload hash mismatch while ingesting " + shard.name());
            }
        }
        return new Summary(Map.copyOf(counts), clock);
    }

    private static long metadata(JsonNode envelope) {
        JsonNode records = envelope.get("records");
        JsonNode phase = envelope.get("phase");
        if (records == null || !records.isIntegralNumber() || !records.canConvertToLong()
            || records.longValue() < 0 || phase != null && !"runs".equals(phase.asText())) {
            throw new SnapshotException("normalized shard metadata is invalid");
        }
        return records.longValue();
    }

    private static JsonNode parse(SnapshotManifest.Shard shard, long line, byte[] content) {
        try {
            JsonNode node = JSON.readTree(content);
            if (node == null || !node.isObject()) {
                throw new SnapshotException(shard.name() + ":" + line + " must contain a JSON object");
            }
            return node;
        } catch (IOException e) {
            throw new SnapshotException(shard.name() + ":" + line + " must contain valid canonical JSON");
        }
    }

    private static boolean isBlank(byte[] content) {
        for (byte b : content) {
            if (b != ' ' && b != '\t' && b != '\r') {
                return false;
            }
        }
        return true;
    }

    /** Reads one line without the delimiter, failing closed on lines over {@link #MAX_LINE_BYTES}. */
    private static byte[] nextLine(InputStream in) throws IOException {
        ByteArrayOutputStream line = new ByteArrayOutputStream(512);
        int b;
        boolean any = false;
        while ((b = in.read()) >= 0) {
            any = true;
            if (b == '\n') {
                return line.toByteArray();
            }
            if (line.size() >= MAX_LINE_BYTES) {
                throw new SnapshotException("shard line exceeds the bounded record size");
            }
            line.write(b);
        }
        return any ? line.toByteArray() : null;
    }

    private static MessageDigest digest() {
        try {
            return MessageDigest.getInstance("SHA-256");
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
