package org.cao.backend.operational;

import java.time.Duration;

/**
 * Owner-checked, expiring leases (comparison: {@code operational.LeaseStore}). Expired leases never
 * grant authority, and a stale owner can neither renew nor release a lease another owner holds.
 */
public interface LeaseStore {

    /** Acquires {@code name} for {@code owner} unless a live lease exists; true when acquired. */
    boolean tryLock(String name, String owner, Duration ttl);

    /** Extends a live lease held by {@code owner}; false for any other owner or an expired lease. */
    boolean renewLock(String name, String owner, Duration ttl);

    /** Releases only a live lease held by {@code owner}; anything else is a no-op. */
    void unlock(String name, String owner);

    boolean lockHeld(String name);
}
