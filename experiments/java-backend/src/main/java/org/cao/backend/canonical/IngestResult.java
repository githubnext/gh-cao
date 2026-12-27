package org.cao.backend.canonical;

import java.util.Map;

/** Outcome of one ingestion: {@code changed} is false when the identical data revision was already current. */
public record IngestResult(boolean changed, CanonicalState state, Map<String, Long> counts) { }
