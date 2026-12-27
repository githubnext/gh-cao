package org.cao.backend.canonical;

import java.nio.file.Path;
import java.util.Map;
import java.util.TreeMap;
import org.cao.backend.operational.PostgresEndpoint;

/**
 * Owner-run provisioning of the canonical namespace. Reads the owner connection from
 * {@code CAO_POSTGRES_URL} and the namespace from {@code CAO_DATABASE_NAMESPACE} (default
 * {@code hosted-dashboard}). Never run with the runtime login.
 */
public final class CanonicalMain {
    private CanonicalMain() { }

    /** {@code provision} or {@code ingest <snapshot-directory>}; see the README. */
    public static void main(String[] args) {
        Map<String, String> env = System.getenv();
        PostgresEndpoint endpoint = PostgresEndpoint.parse(env.get("CAO_POSTGRES_URL"));
        String namespace = env.getOrDefault("CAO_DATABASE_NAMESPACE", "hosted-dashboard");
        if (args.length == 1 && "provision".equals(args[0])) {
            CanonicalBootstrap.provision(endpoint, namespace);
            System.out.println("canonical namespace provisioned");
        } else if (args.length == 2 && "ingest".equals(args[0])) {
            try (CanonicalStore store = CanonicalStore.open(endpoint, namespace)) {
                IngestResult result = store.ingest(SnapshotManifest.read(Path.of(args[1])), () -> false);
                System.out.println((result.changed() ? "published" : "unchanged") + " revision="
                    + result.state().revision() + " counts=" + new TreeMap<>(result.counts()));
            }
        } else {
            System.err.println("usage: CanonicalMain provision | ingest <snapshot-directory>");
            System.exit(2);
        }
    }
}
