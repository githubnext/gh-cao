package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import org.junit.jupiter.api.Test;

class RowBinderTest {
    private static final ObjectMapper JSON = new ObjectMapper();
    private static final OffsetDateTime NOW = OffsetDateTime.of(2026, 1, 1, 0, 0, 0, 0, ZoneOffset.UTC);

    private static ObjectNode node(String json) throws Exception {
        return (ObjectNode) JSON.readTree(json);
    }

    private static Object value(BoundRow row, String collection, String field) {
        var columns = ColumnRegistry.get().columns(collection);
        for (int i = 0; i < columns.size(); i++) {
            if (columns.get(i).field().equals(field)) {
                return row.values().get(i);
            }
        }
        throw new AssertionError(field);
    }

    @Test
    void scalarLinkDerivesHrefRelationAndRunLabel() throws Exception {
        BoundRow row = RowBinder.bind("runs", node("{\"id\":\"run:1\",\"repositoryId\":\"r\","
            + "\"workflowId\":\"w\",\"runLink\":\"https://github.com/o/r/actions/runs/77\"}"), NOW);
        assertEquals("View run 77", value(row, "runs", "runLink.label"));
        assertEquals("run", value(row, "runs", "runLink.relation"));
        assertEquals(NOW, row.runAt());
    }

    @Test
    void coordinateDerivesOwnerAndRejectsConflicts() throws Exception {
        BoundRow row = RowBinder.bind("repositories",
            node("{\"id\":\"repository:o/r\",\"fullName\":\"o/r\"}"), NOW);
        assertEquals("o", value(row, "repositories", "owner"));
        assertEquals("r", value(row, "repositories", "name"));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("repositories",
            node("{\"id\":\"x\",\"fullName\":\"o/r\",\"owner\":\"evil\"}"), NOW));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("repositories",
            node("{\"id\":\"x\",\"fullName\":\"not-a-coordinate\"}"), NOW));
    }

    @Test
    void missingNullAndTypeErrorsAreDistinguished() throws Exception {
        BoundRow row = RowBinder.bind("repositories", node("{\"id\":\"x\",\"name\":null}"), NOW);
        assertEquals(null, value(row, "repositories", "name"));
        // "name" present-as-null is bit 1; "owner" absent is bit 0.
        assertEquals('1', row.present().charAt(1));
        assertEquals('0', row.present().charAt(5));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("repositories", node("{}"), NOW));
        assertThrows(SnapshotException.class,
            () -> RowBinder.bind("runs", node("{\"id\":\"r\",\"workflowId\":\"w\"}"), NOW));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("campaigns",
            node("{\"id\":\"c\",\"enabled\":\"yes\"}"), NOW));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("campaigns",
            node("{\"id\":\"c\",\"observedAt\":\"yesterday\"}"), NOW));
        assertThrows(SnapshotException.class, () -> RowBinder.bind("campaigns",
            node("{\"id\":\"c\",\"workerCount\":1.5}"), NOW));
    }
}
