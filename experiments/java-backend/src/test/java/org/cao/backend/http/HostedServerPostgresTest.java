package org.cao.backend.http;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.util.HexFormat;
import java.util.Map;
import org.cao.backend.operational.OperationalBootstrap;
import org.cao.backend.operational.PostgresOperationalStore;
import org.cao.backend.operational.TestPostgres;
import org.junit.jupiter.api.Test;

/** Hosted edge wired by {@link Main#openEdge} to real PostgreSQL buckets, over numeric loopback. */
class HostedServerPostgresTest {
    private static final HttpClient CLIENT = HttpClient.newHttpClient();

    private static HttpResponse<String> get(ApiServer s, String path, String... headers)
        throws Exception {
        HttpRequest.Builder b = HttpRequest.newBuilder(
            URI.create("http://127.0.0.1:" + s.port() + path)).GET();
        for (int i = 0; i < headers.length; i += 2) {
            b.header(headers[i], headers[i + 1]);
        }
        return CLIENT.send(b.build(), HttpResponse.BodyHandlers.ofString());
    }

    private static String bucket(String policy, String address) throws Exception {
        byte[] digest = MessageDigest.getInstance("SHA-256")
            .digest(("client:" + address).getBytes(StandardCharsets.UTF_8));
        return policy + ":" + HexFormat.of().formatHex(digest);
    }

    /** Seeds an unexpired bucket holding {@code tokens} for a client, as the Go adapter would store it. */
    private static void seed(TestPostgres pg, String namespace, String name, double tokens)
        throws Exception {
        try (Connection c = DriverManager.getConnection(
            "jdbc:postgresql://127.0.0.1:" + pg.port() + "/postgres?user=" + TestPostgres.OWNER);
             PreparedStatement s = c.prepareStatement("INSERT INTO cao_operational_records("
                 + "namespace, kind, name, field, value, expires_at) VALUES (?, 'limiter', ?, '', ?, "
                 + "clock_timestamp() + interval '2 minutes')")) {
            s.setString(1, namespace);
            s.setString(2, name);
            s.setBytes(3, ("{\"Tokens\":" + tokens + ",\"At\":\""
                + java.time.Instant.now().toString() + "\"}").getBytes(StandardCharsets.UTF_8));
            s.executeUpdate();
        }
    }

    @Test
    void publicProbeBucketIsEnforcedPerClientAddressByThePostgresAdapter() throws Exception {
        try (TestPostgres pg = TestPostgres.start()) {
            OperationalBootstrap.provision(pg.endpoint(), "hosted-dashboard");
            String forwarded = "198.51.100.77";
            seed(pg, "hosted-dashboard", bucket("public", forwarded), 1.0);
            Map<String, String> env = Map.of("CAO_POSTGRES_URL", pg.endpointUrl(), "CAO_HOSTED", "true");
            ServerConfig config = ServerConfig.fromEnvironment(Map.of("CAO_PORT", "0"));
            try (PostgresOperationalStore store = Main.openStore(env)) {
                HostedEdge edge = Main.openEdge(env, config, store);
                ApiServer server = new ApiServer(config, new PostgresServiceState(store), edge);
                server.start();
                try {
                    // Loopback listener without configured prefixes trusts only loopback proxies.
                    HttpResponse<String> first = get(server, "/api/health", "X-Forwarded-For", forwarded);
                    assertEquals(503, first.statusCode());
                    assertEquals("0", first.headers().firstValue("RateLimit-Remaining").orElseThrow());
                    assertEquals("600;w=60", first.headers().firstValue("RateLimit-Policy").orElseThrow());
                    HttpResponse<String> second = get(server, "/api/readiness", "X-Forwarded-For", forwarded);
                    assertEquals(429, second.statusCode());
                    assertTrue(Integer.parseInt(second.headers().firstValue("Retry-After").orElseThrow()) >= 1);
                    assertEquals("{\"error\":\"rate limit exceeded\"}", second.body());
                    // Another client address has its own full bucket.
                    HttpResponse<String> other = get(server, "/api/health", "X-Forwarded-For", "198.51.100.78");
                    assertEquals(503, other.statusCode());
                    assertEquals("599", other.headers().firstValue("RateLimit-Remaining").orElseThrow());
                    // The edge bucket meters everything else before routing.
                    HttpResponse<String> missing = get(server, "/api/repositories");
                    assertEquals(404, missing.statusCode());
                    assertEquals("1200", missing.headers().firstValue("RateLimit-Limit").orElseThrow());

                    pg.stop();
                    HttpResponse<String> down = get(server, "/api/health", "X-Forwarded-For", "198.51.100.79");
                    assertEquals(503, down.statusCode());
                    assertEquals("{\"error\":\"request rate limiter is unavailable\"}", down.body());
                } finally {
                    server.stop(1);
                }
            }
        }
    }

    @Test
    void hostedModeFailsClosedWithoutStorageOrWithInvalidSettingsAndLocalProfileIsUnmetered()
        throws Exception {
        ServerConfig config = ServerConfig.fromEnvironment(Map.of());
        assertNull(Main.openEdge(Map.of(), config, null));
        assertNull(Main.openEdge(Map.of("CAO_HOSTED", "false"), config, null));
        assertThrows(IllegalArgumentException.class,
            () -> Main.openEdge(Map.of("CAO_HOSTED", "true"), config, null));
        assertThrows(IllegalArgumentException.class,
            () -> Main.openEdge(Map.of("CAO_HOSTED", "yes"), config, null));
        try (TestPostgres pg = TestPostgres.start()) {
            OperationalBootstrap.provision(pg.endpoint(), "hosted-dashboard");
            Map<String, String> badProxy = Map.of("CAO_POSTGRES_URL", pg.endpointUrl(),
                "CAO_HOSTED", "true", "CAO_TRUSTED_PROXY_CIDRS", "8.8.8.0/24");
            try (PostgresOperationalStore store = Main.openStore(badProxy)) {
                assertThrows(IllegalArgumentException.class,
                    () -> Main.openEdge(badProxy, config, store));
            }
        }
    }
}
