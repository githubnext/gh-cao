package org.cao.backend.canonical;

import com.fasterxml.jackson.databind.node.ObjectNode;

/** Receives each verified canonical record, in shard order, as it is parsed. */
@FunctionalInterface
public interface RowSink {
    void accept(String collection, ObjectNode record);
}
