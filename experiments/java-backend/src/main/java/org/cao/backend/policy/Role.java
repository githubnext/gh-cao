package org.cao.backend.policy;

/** Static workflow role; never derived from dispatch input. */
public enum Role {
    ORCHESTRATOR,
    WORKER,
    STANDALONE
}
