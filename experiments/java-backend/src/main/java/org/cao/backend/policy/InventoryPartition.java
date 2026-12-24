package org.cao.backend.policy;

import java.io.ByteArrayOutputStream;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.Comparator;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Deterministic cell and batch partition of the enrolled inventory (specs/control-architecture.md §5.3:
 * "Inventory partitioning MUST be deterministic for the same inventory and effective values").
 * Repositories are de-duplicated by id (last occurrence wins), ordered by id, then the cell is
 * {@code id % cellCount == cellIndex} and the batch is a fixed-size window over it.
 */
public final class InventoryPartition {
    private InventoryPartition() { }

    /**
     * Selection result.
     *
     * @param version {@code sha256:} digest over the ordered canonical rows of the whole inventory
     * @param batchId {@code <version>:cell-I-of-N:batch-J-of-M}
     */
    public record Selection(
            List<RepositoryMetadata> candidates,
            String version,
            int inventoryCount,
            int cellCount,
            int cellIndex,
            int cellRepositoryCount,
            int batchSize,
            int batchIndex,
            int batchCount,
            String batchId) { }

    public static Selection select(List<RepositoryMetadata> repositories, ControlPolicy.Inventory inventory) {
        Map<Long, RepositoryMetadata> unique = new LinkedHashMap<>();
        for (RepositoryMetadata repository : repositories) {
            unique.put(repository.id(), repository);
        }
        List<RepositoryMetadata> sorted = unique.values().stream()
                .sorted(Comparator.comparingLong(RepositoryMetadata::id)).toList();
        String version = "sha256:" + digest(sorted);
        List<RepositoryMetadata> cell = sorted.stream()
                .filter(repository -> repository.id() % inventory.cellCount() == inventory.cellIndex()).toList();
        int batchCount = (int) ((cell.size() + (long) inventory.batchSize() - 1) / inventory.batchSize());
        if (batchCount > 0 && inventory.batchIndex() >= batchCount) {
            throw new PolicyException("batch_index must be smaller than the selected cell batch count ("
                    + batchCount + ")");
        }
        List<RepositoryMetadata> candidates = List.of();
        if (batchCount > 0) {
            int from = inventory.batchIndex() * inventory.batchSize();
            candidates = cell.subList(from, Math.min(cell.size(), from + inventory.batchSize()));
        }
        String batchId = version + ":cell-" + inventory.cellIndex() + "-of-" + inventory.cellCount()
                + ":batch-" + inventory.batchIndex() + "-of-" + batchCount;
        return new Selection(List.copyOf(candidates), version, sorted.size(), inventory.cellCount(),
                inventory.cellIndex(), cell.size(), inventory.batchSize(), inventory.batchIndex(), batchCount, batchId);
    }

    private static String digest(List<RepositoryMetadata> sorted) {
        ByteArrayOutputStream input = new ByteArrayOutputStream();
        for (RepositoryMetadata repository : sorted) {
            input.writeBytes(JsonText.row(repository));
            input.write('\n');
        }
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(input.toByteArray()));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
