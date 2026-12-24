package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.ObjectMapper;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

class InventoryPartitionTest {
    private static RepositoryMetadata repo(long id) {
        return new RepositoryMetadata(id, "acme/r" + id, false, false, false, null, "main");
    }

    private static ControlPolicy.Inventory inventory(int cells, int cell, int size, int batch) {
        return new ControlPolicy.Inventory(1000, cells, cell, size, batch);
    }

    private static List<RepositoryMetadata> repos(long... ids) {
        List<RepositoryMetadata> list = new ArrayList<>();
        for (long id : ids) {
            list.add(repo(id));
        }
        return list;
    }

    private static List<Long> ids(InventoryPartition.Selection selection) {
        return selection.candidates().stream().map(RepositoryMetadata::id).toList();
    }

    @Test
    void sameInventoryAndValuesAlwaysSelectTheSameBatchRegardlessOfInputOrder() {
        InventoryPartition.Selection one = InventoryPartition.select(repos(9, 4, 6, 2, 8), inventory(2, 0, 2, 1));
        InventoryPartition.Selection two = InventoryPartition.select(repos(8, 2, 6, 4, 9), inventory(2, 0, 2, 1));
        assertEquals(one, two);
        assertEquals(List.of(6L, 8L), ids(one));
        assertEquals(2, one.batchCount());
    }

    @Test
    void cellsPartitionTheInventoryWithoutOverlapOrLoss() {
        List<Long> all = new ArrayList<>();
        for (int cell = 0; cell < 3; cell++) {
            InventoryPartition.Selection selection =
                    InventoryPartition.select(repos(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), inventory(3, cell, 100, 0));
            all.addAll(ids(selection));
            assertEquals(10, selection.inventoryCount());
        }
        assertEquals(List.of(3L, 6L, 9L, 1L, 4L, 7L, 10L, 2L, 5L, 8L), all);
    }

    @Test
    void duplicateIdsKeepTheLastOccurrence() {
        List<RepositoryMetadata> input = new ArrayList<>(repos(1, 2));
        input.add(new RepositoryMetadata(1, "acme/renamed", false, false, false, null, "main"));
        InventoryPartition.Selection selection = InventoryPartition.select(input, inventory(1, 0, 10, 0));
        assertEquals(2, selection.inventoryCount());
        assertEquals("acme/renamed", selection.candidates().get(0).fullName());
    }

    @Test
    void emptyCellHasNoBatchesAndAnyBatchIndexIsAccepted() {
        InventoryPartition.Selection selection = InventoryPartition.select(repos(2), inventory(2, 1, 5, 7));
        assertEquals(0, selection.batchCount());
        assertTrue(selection.candidates().isEmpty());
        assertTrue(selection.batchId().endsWith(":cell-1-of-2:batch-7-of-0"));
    }

    @Test
    void batchIndexBeyondTheCellIsFatal() {
        PolicyException failure = assertThrows(PolicyException.class,
                () -> InventoryPartition.select(repos(1, 2, 3), inventory(1, 0, 2, 2)));
        assertEquals("batch_index must be smaller than the selected cell batch count (2)", failure.getMessage());
    }

    @Test
    void versionChangesWithAnyInventoryFieldButNotWithinCellSelection() {
        String base = InventoryPartition.select(repos(1, 2), inventory(1, 0, 1, 0)).version();
        assertEquals(base, InventoryPartition.select(repos(1, 2), inventory(1, 0, 5, 0)).version());
        List<RepositoryMetadata> changed = List.of(repo(1), new RepositoryMetadata(2, "acme/r2", true, false, false, null, "main"));
        assertTrue(!base.equals(InventoryPartition.select(changed, inventory(1, 0, 1, 0)).version()));
        assertTrue(base.matches("sha256:[0-9a-f]{64}"));
    }

    @Test
    void canonicalRowsMatchJavaScriptJsonStringify() throws Exception {
        RepositoryMetadata row = new RepositoryMetadata(7, "acme/web", false, true, true, null,
                "a\"b\\c\n\u0001\u2028\u007f\ud83d\ude00\ud800");
        String expected = "{\"id\":7,\"full_name\":\"acme/web\",\"archived\":false,\"disabled\":true,\"private\":true,"
                + "\"pushed_at\":null,\"default_branch\":\"a\\\"b\\\\c\\n\\u0001\u2028\u007f\ud83d\ude00\\ud800\"}";
        assertEquals(expected, new String(JsonText.row(row), StandardCharsets.UTF_8));
        assertTrue(new ObjectMapper().readTree(JsonText.row(repo(1))).isObject());
    }

    @Test
    void malformedMetadataIsFatal() throws Exception {
        ObjectMapper mapper = new ObjectMapper();
        assertThrows(PolicyException.class, () -> new RepositoryMetadata(0, "acme/a", false, false, false, null, null));
        assertThrows(PolicyException.class, () -> new RepositoryMetadata(1, "acme", false, false, false, null, null));
        assertThrows(PolicyException.class, () -> new RepositoryMetadata(1, "acme/..", false, false, false, null, null));
        assertThrows(PolicyException.class, () -> RepositoryMetadata.fromJson(mapper.readTree(
                "{\"id\":\"1\",\"full_name\":\"acme/a\",\"archived\":false,\"disabled\":false,\"private\":true}")));
        assertThrows(PolicyException.class, () -> RepositoryMetadata.fromJson(mapper.readTree(
                "{\"id\":1,\"full_name\":\"acme/a\",\"archived\":\"no\",\"disabled\":false,\"private\":true,"
                        + "\"pushed_at\":null,\"default_branch\":null}")));
        assertThrows(PolicyException.class, () -> WorkflowInfo.fromJson(mapper.readTree("{\"id\":1}")));
    }
}
