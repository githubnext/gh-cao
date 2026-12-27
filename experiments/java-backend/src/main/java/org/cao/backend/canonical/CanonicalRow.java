package org.cao.backend.canonical;

import java.util.Map;
import java.util.Set;

/**
 * One validated canonical record. {@code values} holds typed Java values for fields that were present
 * and non-null (String, Instant, Boolean, Long, BigDecimal or {@link Link}); {@code present} also
 * contains fields that were explicitly null, so missing and null stay distinguishable.
 */
public record CanonicalRow(String collection, String id, long ordinal, Map<String, Object> values,
    Set<String> present) {

    /** A Dashboard Language link object (storage.tsp {@code Values.Link}). */
    public record Link(String relation, String href, String label) { }
}
