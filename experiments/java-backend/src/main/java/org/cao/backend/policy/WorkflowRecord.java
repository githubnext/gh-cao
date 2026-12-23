package org.cao.backend.policy;

/** One workflow of the control repository as reported by the Actions workflow inventory. */
public record WorkflowRecord(long id, String name, String path, String state) { }
