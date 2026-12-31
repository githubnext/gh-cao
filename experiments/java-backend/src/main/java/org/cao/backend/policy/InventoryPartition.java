package org.cao.backend.policy;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Deterministic cell and batch selection over a repository inventory (specs/control-architecture.md §5.3:
 * "Inventory partitioning MUST be deterministic for the same inventory and effective values").
 */
public final class InventoryPartition {
    /** Selected batch plus the provenance fields of §6.3. */
    public record Selection(
            String inventoryVersion,
            int inventoryRepositoryCount,
            int cellCount,
            int cellIndex,
            int cellRepositoryCount,
            int batchSize,
            int batchIndex,
            int batchCount,
            String batchId,
            List<RepositoryRecord> candidates) { }

    private InventoryPartition() { }

    /**
     * @param targetShortcut an explicit target is never cell-filtered, but its batch index is still checked
     */
    public static Selection select(List<RepositoryRecord> repositories, ControlPolicy.Inventory inventory,
            boolean targetShortcut) {
        Map<Long, RepositoryRecord> unique = new LinkedHashMap<>();
        for (RepositoryRecord repository : repositories) {
            unique.put(repository.id(), repository);
        }
        List<RepositoryRecord> sorted = new ArrayList<>(unique.values());
        sorted.sort(Comparator.comparingLong(RepositoryRecord::id));
        String version = digest(sorted);
        List<RepositoryRecord> cell = targetShortcut ? sorted : sorted.stream()
                .filter(repository -> repository.id() % inventory.cellCount() == inventory.cellIndex())
                .toList();
        int batchCount = (int) ((cell.size() + (long) inventory.batchSize() - 1) / inventory.batchSize());
        if (batchCount > 0 && inventory.batchIndex() >= batchCount) {
            throw new PolicyException("batch_index must be smaller than the selected cell batch count ("
                    + batchCount + ")");
        }
        long from = (long) inventory.batchIndex() * inventory.batchSize();
        int start = (int) Math.min(from, cell.size());
        int end = (int) Math.min(from + inventory.batchSize(), cell.size());
        String batchId = version + ":cell-" + inventory.cellIndex() + "-of-" + inventory.cellCount()
                + ":batch-" + inventory.batchIndex() + "-of-" + batchCount;
        return new Selection(version, sorted.size(), inventory.cellCount(), inventory.cellIndex(), cell.size(),
                inventory.batchSize(), inventory.batchIndex(), batchCount, batchId,
                List.copyOf(cell.subList(start, end)));
    }

    /**
     * {@code sha256:} over one JSON line per repository in id order, byte-compatible with the shared control
     * module's JavaScript {@code JSON.stringify} serialization.
     */
    static String digest(List<RepositoryRecord> repositories) {
        List<RepositoryRecord> sorted = new ArrayList<>(repositories);
        sorted.sort(Comparator.comparingLong(RepositoryRecord::id));
        StringBuilder input = new StringBuilder();
        for (RepositoryRecord repository : sorted) {
            input.append(canonical(repository)).append('\n');
        }
        try {
            return "sha256:" + HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256")
                    .digest(input.toString().getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    static String canonical(RepositoryRecord repository) {
        StringBuilder out = new StringBuilder("{\"id\":").append(repository.id());
        out.append(",\"full_name\":");
        string(out, repository.fullName());
        out.append(",\"archived\":").append(repository.archived());
        out.append(",\"disabled\":").append(repository.disabled());
        out.append(",\"private\":").append(repository.isPrivate());
        out.append(",\"pushed_at\":");
        nullable(out, repository.pushedAt());
        out.append(",\"default_branch\":");
        nullable(out, repository.defaultBranch());
        return out.append('}').toString();
    }

    private static void nullable(StringBuilder out, String value) {
        if (value == null) {
            out.append("null");
        } else {
            string(out, value);
        }
    }

    /** JavaScript well-formed {@code JSON.stringify} string escaping. */
    private static void string(StringBuilder out, String value) {
        out.append('"');
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\b' -> out.append("\\b");
                case '\f' -> out.append("\\f");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    boolean highOk = Character.isHighSurrogate(c) && i + 1 < value.length()
                            && Character.isLowSurrogate(value.charAt(i + 1));
                    if (c < 0x20 || (Character.isSurrogate(c) && !highOk && !(Character.isLowSurrogate(c) && i > 0
                            && Character.isHighSurrogate(value.charAt(i - 1))))) {
                        out.append(String.format("\\u%04x", (int) c));
                    } else {
                        out.append(c);
                    }
                }
            }
        }
        out.append('"');
    }
}
