package org.cao.backend.policy;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.nio.charset.StandardCharsets;
import org.junit.jupiter.api.Test;

class StandalonePolicyParserTest {
    private static ControlPolicy parse(String control) {
        return PolicyParser.parse(("{\"version\":1,\"control-plane\":" + control + "}").getBytes(StandardCharsets.UTF_8));
    }

    private static void rejects(String control) {
        assertThrows(PolicyException.class, () -> parse(control), control);
    }

    @Test
    void parsesInventoryDefaultsAndWorkflowDeclarations() {
        ControlPolicy p = parse("""
                {"inventory":{"cell-count":4,"cell-index":3,"batch-size":10},
                 "workflows":{"audit":{"mode":"live","max-mode":"review","max-repositories":7,"rollout-percent":20,
                   "monthly-ai-credit-budget":5,"targets":{"Acme/Web":{"mode":"live"}}}}}
                """);
        assertEquals(new ControlPolicy.Inventory(1000, 4, 3, 10, 0), p.inventory());
        ControlPolicy.Workflow w = p.workflows().get("audit");
        assertEquals(Mode.LIVE, w.mode());
        assertEquals(Mode.REVIEW, w.maxMode());
        assertEquals(7, w.maxRepositories());
        assertEquals(Mode.LIVE, w.targets().get("acme/web"));
        assertEquals(ControlPolicy.Inventory.DEFAULTS, parse("{}").inventory());
    }

    @Test
    void rejectsInvalidInventoryWorkflowsAndStandaloneDebug() {
        rejects("{\"inventory\":{\"cell-count\":1001}}");
        rejects("{\"inventory\":{\"cell-count\":2,\"cell-index\":2}}");
        rejects("{\"inventory\":{\"cell-index\":1}}");
        rejects("{\"inventory\":{\"batch-size\":0}}");
        rejects("{\"inventory\":{\"max-scan-repositories\":100001}}");
        rejects("{\"inventory\":{\"surprise\":1}}");
        rejects("{\"workflows\":{\"Bad_Name\":{}}}");
        rejects("{\"workflows\":{\"audit\":{\"workers\":{}}}}");
        rejects("{\"workflows\":{\"audit\":{\"mode\":\"debug\"}}}");
        rejects("{\"workflows\":{\"audit\":{\"max-mode\":\"debug\"}}}");
        rejects("{\"workflows\":{\"audit\":{\"targets\":{\"acme/a\":{\"mode\":\"debug\"}}}}}");
        rejects("{\"workflows\":{\"audit\":{\"targets\":{\"acme/a\":{\"mode\":\"live\"},\"ACME/A\":{\"mode\":\"live\"}}}}}");
        rejects("{\"workflows\":{\"audit\":{\"max-repositories\":1001}}}");
        rejects("{\"workflows\":{\"audit\":{\"engine\":\"copilot\"}}}");
    }
}
