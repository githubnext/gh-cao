package org.cao.backend.http;

import java.util.Map;
import org.cao.backend.canonical.CanonicalStore;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.PostgresOperationalStore;

/** Entry point: reads listener and storage settings from the environment and serves until terminated. */
public final class Main {
    static final String POSTGRES_URL = "CAO_POSTGRES_URL";
    static final String DATABASE_NAMESPACE = "CAO_DATABASE_NAMESPACE";
    static final String OPERATIONAL_NAMESPACE = "CAO_OPERATIONAL_NAMESPACE";
    static final String DEFAULT_NAMESPACE = "hosted-dashboard";

    private Main() { }

    public static void main(String[] args) throws Exception {
        Map<String, String> env = System.getenv();
        ServerConfig config = ServerConfig.fromEnvironment(env);
        PostgresOperationalStore store = openStore(env);
        CanonicalStore canonical = store == null ? null : openCanonical(env);
        ServiceState state = store == null ? ServiceState.unconfigured()
            : new PostgresServiceState(store, canonical);
        ApiServer server = new ApiServer(config, state);
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            server.stop(config.shutdownGraceSeconds());
            if (store != null) {
                store.close();
                canonical.close();
            }
        }));
        server.start();
        System.out.println("listening on " + config.bind() + ":" + server.port());
    }

    /**
     * Opens pre-provisioned operational storage when {@code CAO_POSTGRES_URL} is set. A configured
     * but invalid, insecure or unprovisioned store fails startup rather than silently running without it.
     */
    static PostgresOperationalStore openStore(Map<String, String> env) {
        String url = env.get(POSTGRES_URL);
        if (url == null || url.isBlank()) {
            return null;
        }
        String canonical = env.getOrDefault(DATABASE_NAMESPACE, DEFAULT_NAMESPACE);
        String namespace = env.getOrDefault(OPERATIONAL_NAMESPACE, canonical);
        return PostgresOperationalStore.open(PostgresEndpoint.parse(url), namespace);
    }

    /**
     * Opens the pre-provisioned canonical namespace ({@code CAO_DATABASE_NAMESPACE}, else
     * {@code hosted-dashboard}) on the same PostgreSQL endpoint. An unprovisioned namespace or a
     * different schema digest fails startup: the server never serves a store it did not verify.
     */
    static CanonicalStore openCanonical(Map<String, String> env) {
        String namespace = env.getOrDefault(DATABASE_NAMESPACE, DEFAULT_NAMESPACE);
        return CanonicalStore.open(PostgresEndpoint.parse(env.get(POSTGRES_URL)), namespace);
    }
}
