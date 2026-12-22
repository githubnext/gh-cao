package org.cao.backend.http;

import com.sun.net.httpserver.HttpExchange;
import java.net.InetAddress;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.util.HashMap;
import java.util.HexFormat;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import org.cao.backend.ratelimit.LimitResult;
import org.cao.backend.ratelimit.LimiterCancelledException;
import org.cao.backend.ratelimit.LimiterInputException;
import org.cao.backend.ratelimit.LimiterUnavailableException;
import org.cao.backend.ratelimit.RateLimitPolicy;
import org.cao.backend.ratelimit.RequestLimiter;

/**
 * Hosted inbound request admission before any handler runs (specs/server-rate-limiting.md §2, §4,
 * §5). The subject is always the resolved client address, hashed into the bucket name so no address
 * is stored or logged. Without a hosted edge (the loopback local profile) nothing is metered.
 */
public final class HostedEdge {
    /** Bound below the server request timeout so a stuck store cannot hold a request open. */
    public static final Duration DEADLINE = Duration.ofSeconds(2);

    /** Why a request was or was not admitted. */
    public enum Decision { ALLOWED, DENIED, UNAVAILABLE, CANCELLED }

    /** Admission outcome with the response headers every metered response carries. */
    public record Admission(Decision decision, Map<String, String> headers) { }

    private final RequestLimiter limiter;
    private final TrustedProxyPolicy proxies;

    public HostedEdge(RequestLimiter limiter, TrustedProxyPolicy proxies) {
        this.limiter = limiter;
        this.proxies = proxies;
    }

    /** Charges one token against {@code policy} for the request's client address. */
    public Admission admit(HttpExchange exchange, RateLimitPolicy policy) {
        String name = policy.name() + ":" + sha256Hex("client:" + clientAddress(exchange));
        Map<String, String> headers = new HashMap<>();
        LimitResult result;
        try {
            result = limiter.take(name, policy.capacity(), policy.window(), 1, DEADLINE);
        } catch (LimiterCancelledException e) {
            return new Admission(Decision.CANCELLED, headers);
        } catch (LimiterUnavailableException | LimiterInputException e) {
            return new Admission(Decision.UNAVAILABLE, headers);
        }
        headers.put("RateLimit-Limit", Long.toString(policy.capacity()));
        headers.put("RateLimit-Remaining", Long.toString(result.remaining()));
        headers.put("RateLimit-Reset", Long.toString(seconds(result.resetAfter())));
        headers.put("RateLimit-Policy", policy.policyHeader());
        if (result.allowed()) {
            return new Admission(Decision.ALLOWED, headers);
        }
        headers.put("Retry-After", Long.toString(seconds(result.retryAfter())));
        return new Admission(Decision.DENIED, headers);
    }

    /** Whole seconds rounded up, never below one, as the Go server reports cooldowns. */
    static long seconds(Duration duration) {
        long millis = duration.toMillis();
        return Math.max(1, (millis + 999) / 1000);
    }

    private String clientAddress(HttpExchange exchange) {
        InetAddress peer = exchange.getRemoteAddress().getAddress();
        String text = peer.getHostAddress();
        int zone = text.indexOf('%');
        Map<String, List<String>> headers = new HashMap<>();
        exchange.getRequestHeaders().forEach((k, v) -> headers.put(k.toLowerCase(Locale.ROOT), v));
        return proxies.clientAddress(zone >= 0 ? text.substring(0, zone) : text, headers);
    }

    private static String sha256Hex(String subject) {
        try {
            return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256")
                .digest(subject.getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
