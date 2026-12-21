package org.cao.backend.canonical;

import java.util.List;

/**
 * Owner-only DDL for the implemented canonical subset, generated from {@link ColumnRegistry} so the
 * physical columns follow the TypeSpec registry: native scalar types, relational children, a
 * presence bitmap and no JSON/JSONB. Relationships are deferrable foreign keys checked at commit,
 * as in {@code server/internal/postgresx/schema.sql}. Runs are range-partitioned by {@code run_at}
 * with a single default partition: daily partition lifecycle is not implemented.
 */
final class CanonicalSchema {
    /** Mirrors {@code model.SchemaVersion} in the Go server at the recorded source revision. */
    static final int SCHEMA_VERSION = 20;

    private CanonicalSchema() { }

    static String tableName(String collection) {
        return collection;
    }

    static List<String> statements() {
        ColumnRegistry registry = ColumnRegistry.get();
        List<String> ddl = new java.util.ArrayList<>();
        ddl.add("CREATE TABLE IF NOT EXISTS cao_contract (digest TEXT NOT NULL, PRIMARY KEY (digest))");
        ddl.add("CREATE TABLE IF NOT EXISTS cao_state ("
            + "namespace TEXT NOT NULL, revision BIGINT NOT NULL, data_revision TEXT NOT NULL, "
            + "evaluated_at TIMESTAMPTZ NOT NULL, schema_version BIGINT NOT NULL, PRIMARY KEY (namespace))");
        for (String collection : ColumnRegistry.COLLECTIONS) {
            ddl.add(table(collection, registry.columns(collection)));
            if ("runs".equals(collection)) {
                ddl.add("CREATE TABLE IF NOT EXISTS runs_default PARTITION OF runs DEFAULT");
            }
        }
        ddl.add("CREATE INDEX IF NOT EXISTS workflows_repository_id ON workflows (namespace, repository_id, ordinal)");
        ddl.add("CREATE INDEX IF NOT EXISTS runs_repository_id ON runs (namespace, repository_id, ordinal)");
        ddl.add("CREATE INDEX IF NOT EXISTS runs_workflow_id ON runs (namespace, workflow_id, ordinal)");
        ddl.add("CREATE INDEX IF NOT EXISTS runs_identity ON runs (namespace, id)");
        return ddl;
    }

    private static String table(String collection, List<ColumnSpec> columns) {
        boolean runs = "runs".equals(collection);
        StringBuilder sql = new StringBuilder("CREATE TABLE IF NOT EXISTS ").append(collection).append(" (\n")
            .append("  namespace TEXT NOT NULL,\n")
            .append("  ordinal BIGINT NOT NULL CHECK (ordinal >= 0),\n")
            .append("  present_fields BIT VARYING NOT NULL");
        for (ColumnSpec column : columns) {
            sql.append(",\n  ").append(column.column()).append(' ').append(column.sql());
            if (column.required()) {
                sql.append(" NOT NULL CHECK (").append(column.column()).append(" <> '')");
            }
        }
        if (runs) {
            sql.append(",\n  run_at TIMESTAMPTZ NOT NULL");
        }
        sql.append(",\n  PRIMARY KEY (namespace, id").append(runs ? ", run_at" : "").append("),\n")
            .append("  UNIQUE (namespace, ordinal").append(runs ? ", run_at" : "").append("),\n")
            .append("  CHECK (bit_length(present_fields) = ").append(columns.size()).append("),\n")
            .append("  FOREIGN KEY (namespace) REFERENCES cao_state(namespace) ON DELETE CASCADE");
        if ("workflows".equals(collection)) {
            sql.append(",\n  FOREIGN KEY (namespace, campaign_id) REFERENCES campaigns(namespace, id) "
                + "DEFERRABLE INITIALLY DEFERRED")
                .append(",\n  FOREIGN KEY (namespace, repository_id) REFERENCES repositories(namespace, id) "
                    + "DEFERRABLE INITIALLY DEFERRED");
        }
        if (runs) {
            sql.append(",\n  FOREIGN KEY (namespace, repository_id) REFERENCES repositories(namespace, id) "
                + "DEFERRABLE INITIALLY DEFERRED")
                .append(",\n  FOREIGN KEY (namespace, workflow_id) REFERENCES workflows(namespace, id) "
                    + "DEFERRABLE INITIALLY DEFERRED");
        }
        sql.append("\n)");
        if (runs) {
            sql.append(" PARTITION BY RANGE (run_at)");
        }
        return sql.toString();
    }
}
