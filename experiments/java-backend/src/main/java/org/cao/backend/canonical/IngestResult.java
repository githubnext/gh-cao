package org.cao.backend.canonical;

import java.util.Map;

/** Outcome of one publication; {@code unchanged} means the verified content was already active. */
public record IngestResult(CanonicalState state, Map<String, Integer> counts, boolean unchanged) { }
