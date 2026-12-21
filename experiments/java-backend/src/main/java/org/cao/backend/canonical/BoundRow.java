package org.cao.backend.canonical;

import java.time.OffsetDateTime;
import java.util.List;

/**
 * A canonical record bound to its typed columns. {@code present} is the TypeSpec presence bitmap
 * ({@code '1'} when the source supplied the field, even as null), preserving missing versus null.
 */
record BoundRow(String id, List<Object> values, String present, OffsetDateTime runAt) { }
