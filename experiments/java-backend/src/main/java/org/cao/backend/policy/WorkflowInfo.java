package org.cao.backend.policy;

import com.fasterxml.jackson.databind.JsonNode;

/** One installed workflow of the control repository as reported by its Actions inventory. */
public record WorkflowInfo(long id, String name, String path, String state) {
    public WorkflowInfo {
        if (path == null || name == null) {
            throw new PolicyException("workflow inventory entry is malformed");
        }
        state = state == null ? "" : state;
    }

    public static WorkflowInfo fromJson(JsonNode node) {
        if (node == null || !node.path("id").isIntegralNumber() || !node.path("name").isTextual()
                || !node.path("path").isTextual() || !(node.path("state").isTextual() || node.path("state").isMissingNode())) {
            throw new PolicyException("workflow inventory entry is malformed");
        }
        return new WorkflowInfo(node.get("id").asLong(), node.get("name").asText(), node.get("path").asText(),
                node.path("state").asText(""));
    }

    boolean active() {
        return !state.startsWith("disabled");
    }
}
