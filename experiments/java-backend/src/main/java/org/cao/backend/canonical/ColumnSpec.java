package org.cao.backend.canonical;

/** One typed canonical column, read from the TypeSpec-generated registry. */
public record ColumnSpec(String field, String column, String kind, String sql, boolean required) { }
