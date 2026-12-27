package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.LinkedHashMap;
import java.util.Map;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class SnapshotManifestTest {
    @TempDir
    Path dir;

    private String rejection(Runnable action) {
        return assertThrows(SnapshotException.class, action::run).getMessage();
    }

    private Map<String, String> files(String runShard) {
        Map<String, String> files = new LinkedHashMap<>();
        files.put("gh-aw-logs-runs/one.jsonl", runShard);
        files.put("inventory-sources.json", SnapshotFixtures.INVENTORY);
        return files;
    }

    @Test
    void acceptsRunShardsAndInventory() throws IOException {
        SnapshotFixtures.write(dir, files(SnapshotFixtures.shard()));
        SnapshotManifest manifest = SnapshotManifest.read(dir);
        assertEquals(1, manifest.shards().size());
        manifest.verifyShards();
    }

    @Test
    void failsClosedWithoutManifestRunShardsOrInventory() throws IOException {
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("missing, linked or outside"));
        Files.writeString(dir.resolve("payload-hashes.json"), "{}");
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("non-empty object"));
        Files.writeString(dir.resolve("payload-hashes.json"), "[]");
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("non-empty object"));

        Map<String, String> noRuns = new LinkedHashMap<>();
        noRuns.put("inventory-sources.json", SnapshotFixtures.INVENTORY);
        SnapshotFixtures.write(dir, noRuns);
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("run-information shards"));

        SnapshotFixtures.write(dir, Map.of("gh-aw-logs-runs/one.jsonl", SnapshotFixtures.shard()));
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("inventory-sources.json"));
    }

    @Test
    void rejectsUnsafeUnsupportedAndUnimplementedEntries() throws IOException {
        for (String name : new String[] {"../escape.jsonl", "gh-aw-logs-runs/../x.jsonl",
            "/etc/passwd", "gh-aw-logs-runs/a/b.jsonl", "gh-aw-logs-runs/.hidden.jsonl",
            "other/file.jsonl", "gh-aw-logs-runs/a.json"}) {
            Map<String, String> files = files(SnapshotFixtures.shard());
            SnapshotFixtures.write(dir, files);
            String hash = SnapshotFixtures.sha256(SnapshotFixtures.INVENTORY.getBytes());
            Files.writeString(dir.resolve("payload-hashes.json"), "{\"" + name + "\":\"" + hash
                + "\",\"inventory-sources.json\":\"" + hash + "\"}");
            assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("unsupported or unsafe"), name);
        }
        Map<String, String> records = files(SnapshotFixtures.shard());
        records.put("gh-aw-logs-records/one.jsonl", SnapshotFixtures.header(0));
        SnapshotFixtures.write(dir, records);
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("record shards are not implemented"));

        Map<String, String> raw = files(SnapshotFixtures.shard());
        raw.put("gh-aw-logs-shards/raw.jsonl", "{}");
        SnapshotFixtures.write(dir, raw);
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("raw activity JSONL"));
    }

    @Test
    void rejectsBadHashesAndInventory() throws IOException {
        SnapshotFixtures.write(dir, files(SnapshotFixtures.shard()));
        Files.writeString(dir.resolve("payload-hashes.json"), "{\"gh-aw-logs-runs/one.jsonl\":\"abc\","
            + "\"inventory-sources.json\":\"abc\"}");
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("not SHA-256"));

        String zero = "0".repeat(64);
        Files.writeString(dir.resolve("payload-hashes.json"), "{\"gh-aw-logs-runs/one.jsonl\":\"" + zero
            + "\",\"inventory-sources.json\":\"" + zero + "\"}");
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("payload hash mismatch"));

        Map<String, String> badInventory = files(SnapshotFixtures.shard());
        badInventory.put("inventory-sources.json", "[1]");
        SnapshotFixtures.write(dir, badInventory);
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("must be a JSON object"));
        badInventory.put("inventory-sources.json", "{\"a\":1,\"a\":2}");
        SnapshotFixtures.write(dir, badInventory);
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("not valid JSON"));
    }

    @Test
    void rejectsSymbolicLinksAndRepositoryMemory() throws IOException {
        SnapshotFixtures.write(dir, files(SnapshotFixtures.shard()));
        Path outside = Files.createTempFile("cao-outside", ".jsonl");
        try {
            Files.writeString(outside, SnapshotFixtures.shard());
            Path shard = dir.resolve("gh-aw-logs-runs/one.jsonl");
            Files.delete(shard);
            Files.createSymbolicLink(shard, outside);
            assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("missing, linked or outside"));
        } finally {
            Files.deleteIfExists(outside);
        }
        SnapshotFixtures.write(dir, files(SnapshotFixtures.shard()));
        Files.createDirectories(dir.resolve("memory"));
        Files.writeString(dir.resolve("memory/manifest.json"), "{\"version\":1,\"campaigns\":[]}");
        assertTrue(rejection(() -> SnapshotManifest.read(dir)).contains("repository-memory"));
    }
}
