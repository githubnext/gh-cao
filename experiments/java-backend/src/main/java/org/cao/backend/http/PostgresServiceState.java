package org.cao.backend.http;

import java.util.Optional;
import org.cao.backend.canonical.CanonicalState;
import org.cao.backend.canonical.CanonicalStore;
import org.cao.backend.canonical.CanonicalStoreException;
import org.cao.backend.operational.OperationalStoreException;
import org.cao.backend.operational.PostgresOperationalStore;

/**
 * Readiness facts backed by real PostgreSQL stores, probed on every call so a lost database turns
 * health and readiness unavailable immediately. Operational state is required; canonical data is
 * reported from the published revision of the canonical store when one is configured, and as
 * unavailable otherwise or whenever that store cannot be read.
 */
public final class PostgresServiceState implements ServiceState {
    private final PostgresOperationalStore store;
    private final CanonicalStore canonical;

    public PostgresServiceState(PostgresOperationalStore store) {
        this(store, null);
    }

    public PostgresServiceState(PostgresOperationalStore store, CanonicalStore canonical) {
        this.store = store;
        this.canonical = canonical;
    }

    @Override
    public Operational operational() {
        try {
            store.ping();
            return new Operational(true, true);
        } catch (OperationalStoreException e) {
            return new Operational(false, false);
        }
    }

    @Override
    public Data data() {
        if (canonical == null) {
            return new Data(false, false, Optional.empty());
        }
        try {
            CanonicalState state = canonical.state();
            if (!state.ready()) {
                return new Data(false, true, Optional.empty());
            }
            return new Data(true, false, state.evaluatedAt());
        } catch (CanonicalStoreException e) {
            return new Data(false, true, Optional.empty());
        }
    }
}
