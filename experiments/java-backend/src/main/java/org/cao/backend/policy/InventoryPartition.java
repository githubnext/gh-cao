package org.cao.backend.policy;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * Deterministic inventory partition of specs/control-architecture.md §5.3: the same inventory and
 * effective values always select the same cell, batch and candidates.
 */
public record InventoryPartition(
        String version,
        int inventoryRepositoryCount,
        int cellRepositoryCount,
        int batchCount,
        int batchIndex,
        int cellCount,
        int cellIndex,
        int batchSize,
        String batchId,
        List<RepositoryMetadata> candidates) {

    public static InventoryPartition of(ControlPolicy.Inventory inventory, List<RepositoryMetadata> repositories) {
        Map<Long, RepositoryMetadata> unique = new TreeMap<>();
        for (RepositoryMetadata repository : repositories) {
            unique.put(repository.id(), repository);
        }
        List<RepositoryMetadata> sorted = new ArrayList<>(unique.values());
        sorted.sort(Comparator.comparingLong(RepositoryMetadata::id));
        String version = digest(sorted);
        List<RepositoryMetadata> cell = sorted.stream()
                .filter(repository -> repository.id() % inventory.cellCount() == inventory.cellIndex()).toList();
        int batchCount = (int) ((cell.size() + (long) inventory.batchSize() - 1) / inventory.batchSize());
        if (batchCount > 0 && inventory.batchIndex() >= batchCount) {
            throw new PolicyException("batch_index must be smaller than the selected cell batch count");
        }
        long from = (long) inventory.batchIndex() * inventory.batchSize();
        int start = (int) Math.min(from, cell.size());
        int end = (int) Math.min(from + inventory.batchSize(), cell.size());
        return new InventoryPartition(version, sorted.size(), cell.size(), batchCount, inventory.batchIndex(),
                inventory.cellCount(), inventory.cellIndex(), inventory.batchSize(),
                version + ":cell-" + inventory.cellIndex() + "-of-" + inventory.cellCount()
                        + ":batch-" + inventory.batchIndex() + "-of-" + batchCount,
                List.copyOf(cell.subList(start, end)));
    }

    static String digest(List<RepositoryMetadata> sorted) {
        StringBuilder input = new StringBuilder();
        for (RepositoryMetadata repository : sorted) {
            input.append(repository.canonicalJson()).append('\n');
        }
        try {
            byte[] hash = MessageDigest.getInstance("SHA-256").digest(input.toString().getBytes(StandardCharsets.UTF_8));
            return "sha256:" + HexFormat.of().formatHex(hash);
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
