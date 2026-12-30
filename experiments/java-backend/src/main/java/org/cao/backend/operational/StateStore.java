package org.cao.backend.operational;

import java.util.Optional;

/** Durable named operational state (comparison: {@code operational.StateStore}). */
public interface StateStore {

    /** Replaces the value atomically; capacity failure leaves the previous value in place. */
    void setOperationalState(String name, byte[] value);

    /** Empty when the name was never set; a stored empty value is present, not absent. */
    Optional<byte[]> operationalState(String name);
}
