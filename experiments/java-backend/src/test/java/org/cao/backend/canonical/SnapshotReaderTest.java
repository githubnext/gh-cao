package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Instant;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class SnapshotReaderTest {
    @TempDir
    Path dir;

    private static String message(Throwable t) {
        return t.getMessage();
    }

    private SnapshotReader.Summary read(Path snapshot, List<CanonicalRow> sink) {
        return SnapshotReader.read(SnapshotManifest.read(snapshot), sink::add, () -> false);
    }

    @Test
    void readsTypedRowsAndTheSourceClock() throws IOException {
        SnapshotFixtures.coherentSnapshot(dir, "a", "2026-09-23T18:01:00.5Z");
        List<CanonicalRow> rows = new ArrayList<>();
        SnapshotReader.Summary summary = read(dir, rows);
        assertEquals(Map.of("campaigns", 1L, "repositories", 1L, "workflows", 1L, "runs", 1L),
            summary.counts());
        assertEquals(Instant.parse("2026-09-23T18:01:00.5Z"), summary.evidenceClock());
        CanonicalRow run = rows.get(3);
        assertEquals("runs", run.collection());
        assertEquals(new java.math.BigDecimal("7.25"), run.values().get("aicTotal"));
        assertEquals(100L, run.values().get("inputTokens"));
        assertTrue(run.values().get("completedAt") instanceof Instant);
        assertTrue(!run.values().containsKey("unmodelledUpstreamField"));
        assertEquals(new CanonicalRow.Link(null, "https://github.com/contoso/app", null),
            rows.get(1).values().get("repositoryLink"));
    }

    @Test
    void explicitNullStaysDistinctFromMissing() throws IOException {
        SnapshotFixtures.snapshot(dir, SnapshotFixtures.line("campaigns",
            "{\"id\":\"campaign:n\",\"name\":null}"));
        List<CanonicalRow> rows = new ArrayList<>();
        read(dir, rows);
        CanonicalRow row = rows.get(0);
        assertTrue(row.present().contains("name"));
        assertTrue(!row.values().containsKey("name"));
        assertTrue(!row.present().contains("slug"));
        assertEquals(null, read(dir, new ArrayList<>()).evidenceClock());
    }

    @Test
    void deployedSubsetRunShardReadsThroughTheSameReader() throws IOException {
        Path shard = SnapshotFixtures.DEPLOYED_SUBSET.resolve("gh-aw-logs-runs/subset.jsonl");
        SnapshotFixtures.write(dir, Map.of("gh-aw-logs-runs/subset.jsonl", Files.readString(shard),
            "inventory-sources.json", SnapshotFixtures.INVENTORY));
        List<CanonicalRow> rows = new ArrayList<>();
        SnapshotReader.Summary summary = read(dir, rows);
        assertEquals(Map.of("campaigns", 1L, "repositories", 1L, "workflows", 1L, "runs", 1L),
            summary.counts());
        assertEquals(Instant.parse("2026-09-23T18:01:00Z"), summary.evidenceClock());
    }

    private void assertRejected(String expected, String... records) throws IOException {
        SnapshotFixtures.snapshot(dir, records);
        SnapshotException e = assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>()));
        assertTrue(message(e).contains(expected), message(e));
    }

    @Test
    void rejectsInvalidRecords() throws IOException {
        assertRejected("campaigns.id is required", SnapshotFixtures.line("campaigns", "{\"name\":\"x\"}"));
        assertRejected("must be a boolean", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"enabled\":\"true\"}"));
        assertRejected("64-bit integer", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"workerCount\":1.5}"));
        assertRejected("RFC 3339", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"observedAt\":\"2026-09-23 18:00:00\"}"));
        assertRejected("RFC 3339", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"observedAt\":\"2026-09-23T18:00:00\"}"));
        assertRejected("not a valid timestamp", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"observedAt\":\"2026-13-23T18:00:00Z\"}"));
        assertRejected("scalar links are not implemented", SnapshotFixtures.line("repositories",
            "{\"id\":\"r\",\"repositoryLink\":\"https://github.com/x/y\"}"));
        assertRejected("must not be null", SnapshotFixtures.line("workflows",
            "{\"id\":\"w\",\"repositoryId\":null}"));
        assertRejected("must not be empty", SnapshotFixtures.line("workflows",
            "{\"id\":\"w\",\"repositoryId\":\"\"}"));
        assertRejected("must be a finite number", SnapshotFixtures.line("campaigns",
            "{\"id\":\"c\",\"rolloutPercent\":\"12\"}"));
    }

    @Test
    void rejectsUnimplementedCollectionsInsteadOfDroppingThem() throws IOException {
        assertRejected("not implemented by this backend: audits",
            SnapshotFixtures.line("audits", "{\"id\":\"a\",\"runId\":\"r\"}"));
        assertRejected("not implemented by this backend: nope",
            SnapshotFixtures.line("nope", "{\"id\":\"a\"}"));
    }

    @Test
    void rejectsMalformedEnvelopesAndMetadata() throws IOException {
        Map<String, String> inventory = Map.of("inventory-sources.json", SnapshotFixtures.INVENTORY);
        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.shard(
            SnapshotFixtures.campaign("c", "2026-09-23T18:00:00Z")).replace("\"records\":1",
            "\"records\":2")), inventory);
        assertTrue(message(assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>())))
            .contains("record count does not match"));

        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.campaign("c", "2026-09-23T18:00:00Z")
            + "\n"), inventory);
        assertTrue(message(assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>())))
            .contains("metadata header"));

        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.header(0).replace("\"runs\"", "\"records\"")
            + "\n"), inventory);
        assertTrue(message(assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>())))
            .contains("metadata is invalid"));

        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.header(0) + "\n"
            + SnapshotFixtures.header(0) + "\n"), inventory);
        assertTrue(message(assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>())))
            .contains("metadata is invalid"));

        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.header(1) + "\n{not json}\n"), inventory);
        assertTrue(message(assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>())))
            .contains("valid canonical JSON"));

        write(Map.of("gh-aw-logs-runs/a.jsonl", SnapshotFixtures.header(1) + "\n"
            + "{\"kind\":\"record\",\"collection\":\"campaigns\",\"collection\":\"runs\",\"record\":{}}\n"),
            inventory);
        assertThrows(SnapshotException.class, () -> read(dir, new ArrayList<>()));
    }

    private void write(Map<String, String> shards, Map<String, String> extra) throws IOException {
        Map<String, String> files = new LinkedHashMap<>(shards);
        files.putAll(extra);
        SnapshotFixtures.write(dir, files);
    }

    @Test
    void hashMismatchIsDetectedBeforeAndDuringIngestion() throws IOException {
        SnapshotFixtures.coherentSnapshot(dir, "h", "2026-09-23T18:01:00Z");
        Path shard = dir.resolve("gh-aw-logs-runs/one.jsonl");
        Files.writeString(shard, Files.readString(shard).replace("\"C\"", "\"D\""));
        SnapshotManifest manifest = SnapshotManifest.read(dir);
        assertTrue(message(assertThrows(SnapshotException.class, manifest::verifyShards))
            .contains("payload hash mismatch"));
        assertTrue(message(assertThrows(SnapshotException.class,
            () -> SnapshotReader.read(manifest, row -> { }, () -> false)))
            .contains("payload hash mismatch"));
    }

    @Test
    void cancellationStopsReading() throws IOException {
        SnapshotFixtures.coherentSnapshot(dir, "x", "2026-09-23T18:01:00Z");
        List<CanonicalRow> rows = new ArrayList<>();
        SnapshotException e = assertThrows(SnapshotException.class,
            () -> SnapshotReader.read(SnapshotManifest.read(dir), rows::add, () -> true));
        assertTrue(message(e).contains("cancelled"));
        assertTrue(rows.isEmpty());
    }

    @Test
    void dataRevisionIsDeterministicAndContentSensitive() throws IOException {
        Path other = Files.createDirectory(dir.resolve("other"));
        Path same = Files.createDirectory(dir.resolve("same"));
        SnapshotFixtures.coherentSnapshot(same, "r", "2026-09-23T18:01:00Z");
        SnapshotFixtures.coherentSnapshot(other, "r", "2026-09-23T18:01:00Z");
        assertEquals(SnapshotManifest.read(same).dataRevision(), SnapshotManifest.read(other).dataRevision());
        assertTrue(SnapshotManifest.read(same).dataRevision().matches("sha256:[0-9a-f]{64}"));
        Path changed = Files.createDirectory(dir.resolve("changed"));
        SnapshotFixtures.coherentSnapshot(changed, "r", "2026-09-23T18:02:00Z");
        assertTrue(!SnapshotManifest.read(same).dataRevision()
            .equals(SnapshotManifest.read(changed).dataRevision()));
    }

    /** Computed independently in Python: sorted names, NUL separators, domain prefix, inventory hash. */
    @Test
    void dataRevisionMatchesAnIndependentlyComputedVector() throws IOException {
        String empty = SnapshotFixtures.header(0) + "\n";
        SnapshotFixtures.write(dir, Map.of("gh-aw-logs-runs/b.jsonl", empty + "\n",
            "gh-aw-logs-runs/a.jsonl", empty, "inventory-sources.json", SnapshotFixtures.INVENTORY));
        assertEquals("sha256:c87c2530de0c8a4bb068ec0c14856f531da98ba74b1ba35f27064e7f7d905ad2",
            SnapshotManifest.read(dir).dataRevision());
    }
}
