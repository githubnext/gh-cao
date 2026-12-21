package org.cao.backend.canonical;

import java.nio.file.Path;
import java.util.Map;
import org.cao.backend.operational.PostgresEndpoint;

/**
 * Operator entry point. {@code provision} (schema owner credentials) creates canonical storage;
 * {@code ingest DIR} (runtime credentials) verifies and publishes a snapshot directory. Both read
 * {@code CAO_POSTGRES_URL} and {@code CAO_DATABASE_NAMESPACE} (default {@code hosted-dashboard}).
 */
public final class CanonicalMain {
    private CanonicalMain() { }

    public static void main(String[] args) {
        Map<String, String> env = System.getenv();
        PostgresEndpoint endpoint = PostgresEndpoint.parse(env.get("CAO_POSTGRES_URL"));
        String namespace = env.getOrDefault("CAO_DATABASE_NAMESPACE", "hosted-dashboard");
        if (args.length == 1 && "provision".equals(args[0])) {
            CanonicalBootstrap.provision(endpoint, namespace);
            System.out.println("canonical namespace provisioned");
        } else if (args.length == 2 && "ingest".equals(args[0])) {
            IngestResult result = PostgresCanonicalStore.open(endpoint, namespace)
                .ingest(Path.of(args[1]), false);
            System.out.println((result.unchanged() ? "unchanged" : "published") + " revision="
                + result.state().revision() + " counts=" + result.counts());
        } else {
            System.err.println("usage: CanonicalMain provision | ingest SNAPSHOT_DIR");
            System.exit(2);
        }
    }
}
