package org.cao.backend.http;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import org.cao.backend.ratelimit.LimitResult;
import org.cao.backend.ratelimit.LimiterCancelledException;
import org.cao.backend.ratelimit.LimiterUnavailableException;
import org.cao.backend.ratelimit.RequestLimiter;
import org.junit.jupiter.api.Test;

/** Hosted edge and public-probe admission over real loopback sockets with a recording limiter. */
class HostedEdgeTest {
    private static final HttpClient CLIENT = HttpClient.newHttpClient();
    private static final TrustedProxyPolicy LOOPBACK = TrustedProxyPolicy.parse("127.0.0.0/8,::1/128");

    private static final ServiceState READY = new ServiceState() {
        @Override
        public Operational operational() {
            return new Operational(true, true);
        }

        @Override
        public Data data() {
            return new Data(true, false, Optional.empty());
        }
    };

    /** In-memory call recorder; contract-level only, never evidence of database behavior. */
    private static final class Recorder implements RequestLimiter {
        final List<String> names = new ArrayList<>();
        final List<Long> capacities = new ArrayList<>();
        final Map<String, Long> used = new HashMap<>();
        RuntimeException failure;
        long preUsed;

        @Override
        public synchronized LimitResult take(String name, long capacity, Duration period, long cost,
            Duration deadline) {
            names.add(name);
            capacities.add(capacity);
            assertTrue(deadline.compareTo(Duration.ofSeconds(5)) < 0);
            if (failure != null) {
                throw failure;
            }
            long n = used.merge(name, cost, Long::sum) + preUsed;
            boolean allowed = n <= capacity;
            return new LimitResult(allowed, Math.max(0, capacity - n),
                allowed ? Duration.ZERO : Duration.ofMillis(1500), Duration.ofMillis(61_500));
        }
    }

    private static ApiServer start(RequestLimiter limiter, TrustedProxyPolicy proxies) throws Exception {
        ApiServer server = new ApiServer(new ServerConfig("127.0.0.1", 0, 1), READY,
            new HostedEdge(limiter, proxies));
        server.start();
        return server;
    }

    private static HttpResponse<String> call(ApiServer s, String method, String path,
        String... headers) throws Exception {
        HttpRequest.Builder b = HttpRequest.newBuilder(
            URI.create("http://127.0.0.1:" + s.port() + path))
            .method(method, HttpRequest.BodyPublishers.noBody());
        for (int i = 0; i < headers.length; i += 2) {
            b.header(headers[i], headers[i + 1]);
        }
        return CLIENT.send(b.build(), HttpResponse.BodyHandlers.ofString());
    }

    @Test
    void probesUsePublicBucketWithAllHeadersAndSharedKeyAcrossPathsAndHead() throws Exception {
        Recorder limiter = new Recorder();
        ApiServer s = start(limiter, TrustedProxyPolicy.none());
        try {
            HttpResponse<String> health = call(s, "GET", "/api/health");
            assertEquals(200, health.statusCode());
            assertEquals("600", health.headers().firstValue("RateLimit-Limit").orElseThrow());
            assertEquals("599", health.headers().firstValue("RateLimit-Remaining").orElseThrow());
            assertEquals("62", health.headers().firstValue("RateLimit-Reset").orElseThrow());
            assertEquals("600;w=60", health.headers().firstValue("RateLimit-Policy").orElseThrow());
            HttpResponse<String> head = call(s, "HEAD", "/api/v1/health");
            assertEquals(200, head.statusCode());
            assertEquals("", head.body());
            assertEquals(200, call(s, "GET", "/api/readiness").statusCode());
            assertEquals(3, limiter.names.size());
            assertEquals(1, limiter.names.stream().distinct().count());
            assertTrue(limiter.names.get(0).matches("public:[0-9a-f]{64}"));
            assertFalse(limiter.names.get(0).contains("127.0.0.1"));
        } finally {
            s.stop(0);
        }
    }

    @Test
    void nonPublicRequestsCrossTheEdgeBucketBeforeAnyHandlerIncludingUnknownAndWrongMethod()
        throws Exception {
        Recorder limiter = new Recorder();
        ApiServer s = start(limiter, TrustedProxyPolicy.none());
        try {
            assertEquals(404, call(s, "GET", "/api/repositories").statusCode());
            HttpResponse<String> post = call(s, "POST", "/api/repositories");
            assertEquals(404, post.statusCode());
            assertEquals("1200", post.headers().firstValue("RateLimit-Limit").orElseThrow());
            assertEquals("1200;w=60", post.headers().firstValue("RateLimit-Policy").orElseThrow());
            assertTrue(limiter.names.get(0).startsWith("edge:"));
            // A non-GET/HEAD probe request is not a public-probe request and is not metered here.
            assertEquals(405, call(s, "POST", "/api/health").statusCode());
            assertEquals(2, limiter.names.size());
            assertTrue(limiter.names.stream().allMatch(n -> n.startsWith("edge:")));
        } finally {
            s.stop(0);
        }
    }

    @Test
    void exhaustedBucketReturns429WithRetryAfterAndNeverInvokesTheHandler() throws Exception {
        Recorder limiter = new Recorder();
        limiter.preUsed = 599;
        ApiServer s = start(limiter, TrustedProxyPolicy.none());
        try {
            HttpResponse<String> last = call(s, "GET", "/api/health");
            assertEquals(200, last.statusCode());
            assertEquals("0", last.headers().firstValue("RateLimit-Remaining").orElseThrow());
            HttpResponse<String> response = call(s, "GET", "/api/health");
            assertEquals(429, response.statusCode());
            assertEquals("2", response.headers().firstValue("Retry-After").orElseThrow());
            assertEquals("0", response.headers().firstValue("RateLimit-Remaining").orElseThrow());
            assertEquals("{\"error\":\"rate limit exceeded\"}", response.body());
            assertEquals(2, limiter.names.size());
        } finally {
            s.stop(0);
        }
    }

    @Test
    void limiterOutageFailsClosedWith503AndNoHandlerBody() throws Exception {
        Recorder limiter = new Recorder();
        limiter.failure = new LimiterUnavailableException("backend 10.1.1.1 password=secret");
        ApiServer s = start(limiter, TrustedProxyPolicy.none());
        try {
            HttpResponse<String> response = call(s, "GET", "/api/health");
            assertEquals(503, response.statusCode());
            assertEquals("{\"error\":\"request rate limiter is unavailable\"}", response.body());
            assertFalse(response.body().contains("secret"));
            assertTrue(response.headers().firstValue("RateLimit-Limit").isEmpty());
        } finally {
            s.stop(0);
        }
    }

    @Test
    void limiterFailureOnACancelledRequestAnswers499WithoutABody() throws Exception {
        Recorder limiter = new Recorder();
        limiter.failure = new LimiterCancelledException("cancelled");
        ApiServer s = start(limiter, TrustedProxyPolicy.none());
        try {
            HttpResponse<String> response = call(s, "GET", "/api/readiness");
            assertEquals(499, response.statusCode());
            assertEquals("", response.body());
        } finally {
            s.stop(0);
        }
    }

    @Test
    void forwardedAddressIsHonoredOnlyAcrossATrustedBoundary() throws Exception {
        Recorder trusted = new Recorder();
        ApiServer t = start(trusted, LOOPBACK);
        Recorder direct = new Recorder();
        ApiServer d = start(direct, TrustedProxyPolicy.none());
        try {
            call(t, "GET", "/api/health", "X-Forwarded-For", "192.0.2.1, 198.51.100.7");
            call(t, "GET", "/api/health", "X-Forwarded-For", "203.0.113.4, 198.51.100.7");
            call(t, "GET", "/api/health", "X-Forwarded-For", "198.51.100.8");
            assertEquals(trusted.names.get(0), trusted.names.get(1));
            assertFalse(trusted.names.get(0).equals(trusted.names.get(2)));
            call(d, "GET", "/api/health", "X-Forwarded-For", "198.51.100.7");
            call(d, "GET", "/api/health", "X-Forwarded-For", "198.51.100.8");
            assertEquals(direct.names.get(0), direct.names.get(1));
            assertFalse(direct.names.get(0).equals(trusted.names.get(0)));
        } finally {
            t.stop(0);
            d.stop(0);
        }
    }

    @Test
    void localProfileWithoutAnEdgeLeavesProbesUnmetered() throws Exception {
        ApiServer s = new ApiServer(new ServerConfig("127.0.0.1", 0, 1), READY);
        s.start();
        try {
            HttpResponse<String> response = call(s, "GET", "/api/health");
            assertEquals(200, response.statusCode());
            assertTrue(response.headers().firstValue("RateLimit-Limit").isEmpty());
        } finally {
            s.stop(0);
        }
    }

    @Test
    void secondsRoundUpAndNeverBelowOne() {
        assertEquals(1, HostedEdge.seconds(Duration.ZERO));
        assertEquals(1, HostedEdge.seconds(Duration.ofMillis(1)));
        assertEquals(1, HostedEdge.seconds(Duration.ofMillis(1000)));
        assertEquals(2, HostedEdge.seconds(Duration.ofMillis(1001)));
    }
}
