package org.cao.backend.canonical;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

/** Builds synthetic snapshot directories with correct manifests; tests then corrupt them on purpose. */
public final class SnapshotFixtures {
    static final String INVENTORY = "{\"usage\":{\"rows\":[],\"metadata\":{\"completeness\":\"complete\"}}}";
    /** Read-only shared fixture from the Go server tests; only its run-phase shard is used. */
    static final Path DEPLOYED_SUBSET = Path.of("..", "..", "server", "testdata", "deployed-subset");

    private SnapshotFixtures() { }

    static String sha256(byte[] bytes) {
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes));
        } catch (java.security.NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    static String line(String collection, String record) {
        return "{\"kind\":\"record\",\"collection\":\"" + collection + "\",\"record\":" + record + "}";
    }

    static String header(int records) {
        return "{\"kind\":\"metadata\",\"phase\":\"runs\",\"records\":" + records + "}";
    }

    /** A run shard whose metadata count matches its record lines. */
    static String shard(String... records) {
        return header(records.length) + "\n" + String.join("\n", records) + "\n";
    }

    static String campaign(String id, String observedAt) {
        return line("campaigns", "{\"id\":\"" + id + "\",\"slug\":\"s\",\"name\":\"C\",\"mode\":\"review\","
            + "\"enabled\":true,\"workerCount\":1,\"rolloutPercent\":12.5,\"observedAt\":\""
            + observedAt + "\"}");
    }

    static String repository(String id, String observedAt) {
        return line("repositories", "{\"id\":\"" + id + "\",\"owner\":\"contoso\",\"name\":\"app\","
            + "\"visibility\":\"private\",\"rolloutMode\":\"review\",\"observedAt\":\"" + observedAt
            + "\",\"repositoryLink\":{\"href\":\"https://github.com/contoso/app\"}}");
    }

    static String workflow(String id, String repositoryId, String campaignId) {
        return line("workflows", "{\"id\":\"" + id + "\",\"repositoryId\":\"" + repositoryId + "\""
            + (campaignId == null ? "" : ",\"campaignId\":\"" + campaignId + "\"")
            + ",\"path\":\".github/workflows/w.md\",\"state\":\"active\"}");
    }

    static String run(String id, String repositoryId, String workflowId, String completedAt) {
        return line("runs", "{\"id\":\"" + id + "\",\"repositoryId\":\"" + repositoryId
            + "\",\"workflowId\":\"" + workflowId + "\",\"attempt\":1,\"status\":\"completed\","
            + "\"conclusion\":\"success\",\"aicTotal\":7.25,\"inputTokens\":100,\"completedAt\":\""
            + completedAt + "\",\"unmodelledUpstreamField\":{\"kept\":\"upstream\"}}");
    }

    /** A complete, valid, self-consistent dataset whose newest evidence is {@code newest}. */
    static String[] coherent(String suffix, String newest) {
        return new String[] {campaign("campaign:" + suffix, "2026-09-23T18:00:00Z"),
            repository("repository:contoso/" + suffix, "2026-09-23T18:00:00Z"),
            workflow("workflow:" + suffix, "repository:contoso/" + suffix, "campaign:" + suffix),
            run("run:" + suffix, "repository:contoso/" + suffix, "workflow:" + suffix, newest)};
    }

    /** Writes the files and a payload-hashes.json that hashes exactly those bytes. */
    static Path write(Path directory, Map<String, String> files) throws IOException {
        Map<String, String> hashes = new LinkedHashMap<>();
        for (Map.Entry<String, String> file : files.entrySet()) {
            Path path = directory.resolve(file.getKey());
            Files.createDirectories(path.getParent());
            byte[] bytes = file.getValue().getBytes(StandardCharsets.UTF_8);
            Files.write(path, bytes);
            hashes.put(file.getKey(), sha256(bytes));
        }
        Files.writeString(directory.resolve("payload-hashes.json"), hashes.entrySet().stream()
            .map(e -> "\"" + e.getKey() + "\":\"" + e.getValue() + "\"")
            .collect(Collectors.joining(",", "{", "}")));
        return directory;
    }

    static Path snapshot(Path directory, String... runRecords) throws IOException {
        return write(directory, Map.of("gh-aw-logs-runs/one.jsonl", shard(runRecords),
            "inventory-sources.json", INVENTORY));
    }

    public static Path coherentSnapshot(Path directory, String suffix, String newest) throws IOException {
        return snapshot(directory, coherent(suffix, newest));
    }

    static List<String> lines(Path file) throws IOException {
        return Files.readAllLines(file);
    }
}
