package org.cao.backend.policy;

import java.util.Optional;

/** Evidence about a non-control review destination. Empty means the repository is unreadable. */
@FunctionalInterface
public interface ReviewDestinations {
    Optional<Boolean> isPrivate(String repository);
}
