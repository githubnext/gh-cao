package org.cao.backend.operational;

import java.time.Duration;

/**
 * Delivery identity deduplication with a reservation that is distinct from the durable delivery
 * marker (specs/server-operational-storage.md, PostgreSQL operational adapter). Remembering or
 * forgetting the marker never removes a reservation; only its holder's release, or expiry, does.
 */
public interface DeliveryDeduplicator {

    /** Outcome of {@link #reserveDelivery}. */
    enum DeliveryReservation {
        /** The durable delivery marker already exists. */
        ALREADY_COMMITTED,
        /** A reservation was recorded for the caller. */
        RESERVED,
        /** Another unexpired reservation exists. */
        IN_PROGRESS
    }

    /** Records the durable marker; false when an unexpired marker already existed. */
    boolean rememberDelivery(String id, Duration ttl);

    /** Removes the durable marker, leaving any reservation in place. */
    void forgetDelivery(String id);

    DeliveryReservation reserveDelivery(String id, Duration ttl);

    /** Removes the reservation only; the durable marker is untouched. */
    void releaseDeliveryReservation(String id);
}
