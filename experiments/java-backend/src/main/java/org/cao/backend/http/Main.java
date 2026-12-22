package org.cao.backend.http;

import java.util.Map;
import org.cao.backend.operational.PostgresEndpoint;
import org.cao.backend.operational.PostgresOperationalStore;
import org.cao.backend.operational.PostgresRequestLimiter;

/** Entry point: reads listener and storage settings from the environment and serves until terminated. */
public final class Main {
    static final String POSTGRES_URL = "CAO_POSTGRES_URL";
    static final String DATABASE_NAMESPACE = "CAO_DATABASE_NAMESPACE";
    static final String OPERATIONAL_NAMESPACE = "CAO_OPERATIONAL_NAMESPACE";
    static final String DEFAULT_NAMESPACE = "hosted-dashboard";
    static final String HOSTED = "CAO_HOSTED";

    private Main() { }

    public static void main(String[] args) throws Exception {
        Map<String, String> env = System.getenv();
        ServerConfig config = ServerConfig.fromEnvironment(env);
        PostgresOperationalStore store = openStore(env);
        ServiceState state = store == null ? ServiceState.unconfigured() : new PostgresServiceState(store);
        ApiServer server = new ApiServer(config, state, openEdge(env, config, store));
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            server.stop(config.shutdownGraceSeconds());
            if (store != null) {
                store.close();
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
     * Returns the hosted edge when {@code CAO_HOSTED=true}, otherwise null (the unmetered loopback
     * local profile; any other value but unset is rejected). Hosted mode requires operational
     * storage, so a missing limiter store fails startup instead of silently serving unmetered. A
     * loopback listener without configured prefixes trusts only loopback proxies; any other listener
     * ignores forwarding headers until {@code CAO_TRUSTED_PROXY_CIDRS} names a trusted boundary.
     */
    static HostedEdge openEdge(Map<String, String> env, ServerConfig config,
        PostgresOperationalStore store) {
        String hosted = env.get(HOSTED);
        if (hosted == null || hosted.isEmpty() || "false".equals(hosted)) {
            return null;
        }
        if (!"true".equals(hosted)) {
            throw new IllegalArgumentException(HOSTED + " must be true or false");
        }
        if (store == null) {
            throw new IllegalArgumentException(
                "hosted mode requires operational storage (" + POSTGRES_URL + ")");
        }
        TrustedProxyPolicy proxies = TrustedProxyPolicy.parse(env.get(TrustedProxyPolicy.CIDRS));
        if (!proxies.configured() && config.loopback()) {
            proxies = TrustedProxyPolicy.parse("127.0.0.0/8,::1/128");
        }
        return new HostedEdge(PostgresRequestLimiter.open(store), proxies);
    }
}
