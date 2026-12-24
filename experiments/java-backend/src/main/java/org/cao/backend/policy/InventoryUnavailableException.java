package org.cao.backend.policy;

/**
 * Required inventory evidence could not be read or was incomplete. Fatal before model invocation; an
 * orchestrator never proceeds with a partial fleet.
 */
public final class InventoryUnavailableException extends PolicyException {
    private static final long serialVersionUID = 1L;

    public InventoryUnavailableException(String message) {
        super(message);
    }
}
