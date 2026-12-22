package org.cao.backend.http;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Trusted proxy boundary and client address resolution from specs/server-rate-limiting.md §4.
 * Forwarding headers are read only for a direct peer inside a configured prefix; a directly
 * exposed listener ignores them. Only the final non-empty value of the final header field counts.
 */
public final class TrustedProxyPolicy {
    /** Environment variable holding the comma-separated trusted proxy CIDRs. */
    public static final String CIDRS = "CAO_TRUSTED_PROXY_CIDRS";

    private static final List<IpAddress.Prefix> ALLOWED_RANGES = List.of(
        range("10.0.0.0/8"), range("172.16.0.0/12"), range("192.168.0.0/16"),
        range("127.0.0.0/8"), range("::1/128"), range("fc00::/7"),
        range("100.100.0.0/17"), range("100.100.128.0/19"), range("100.100.160.0/19"),
        range("100.100.192.0/19"));

    private final List<IpAddress.Prefix> prefixes;

    private TrustedProxyPolicy(List<IpAddress.Prefix> prefixes) {
        this.prefixes = prefixes;
    }

    /** No trusted proxies: forwarding headers are always ignored. */
    public static TrustedProxyPolicy none() {
        return new TrustedProxyPolicy(List.of());
    }

    /**
     * Parses a comma-separated CIDR list. Every prefix must lie wholly inside a private, loopback,
     * unique-local or Azure Container Apps reserved range; anything else rejects the configuration.
     */
    public static TrustedProxyPolicy parse(String value) {
        List<IpAddress.Prefix> parsed = new ArrayList<>();
        if (value != null) {
            for (String item : value.split(",")) {
                String trimmed = item.trim();
                if (trimmed.isEmpty()) {
                    continue;
                }
                IpAddress.Prefix prefix = IpAddress.parsePrefix(trimmed);
                if (prefix == null || ALLOWED_RANGES.stream().noneMatch(r -> r.covers(prefix))) {
                    throw new IllegalArgumentException(CIDRS
                        + " must contain only private, loopback, or Azure Container Apps reserved"
                        + " CIDR prefixes");
                }
                parsed.add(prefix);
            }
        }
        return new TrustedProxyPolicy(List.copyOf(parsed));
    }

    public boolean configured() {
        return !prefixes.isEmpty();
    }

    /** Whether the direct TCP peer is inside a configured prefix. */
    public boolean trusts(String peerAddress) {
        IpAddress peer = IpAddress.parse(peerAddress);
        return peer != null && prefixes.stream().anyMatch(p -> p.contains(peer));
    }

    /**
     * The client address used for quota subjects. {@code headers} maps lower-case header names to
     * every received field in order. Malformed, obfuscated or absent final values fall back to the
     * peer, never to an earlier value; an untrusted peer's headers are ignored entirely.
     */
    public String clientAddress(String peerAddress, Map<String, List<String>> headers) {
        String direct = canonical(peerAddress);
        if (!trusts(peerAddress)) {
            return direct;
        }
        String forwardedFor = finalValue(headers.get("x-forwarded-for"));
        if (!forwardedFor.isEmpty()) {
            IpAddress parsed = forwardedAddress(forwardedFor);
            return parsed == null ? direct : parsed.toString();
        }
        String forwarded = finalValue(headers.get("forwarded"));
        IpAddress parsed = forwarded.isEmpty() ? null : forwardedParameter(forwarded);
        return parsed == null ? direct : parsed.toString();
    }

    private static String canonical(String peerAddress) {
        IpAddress peer = IpAddress.parse(peerAddress);
        return peer == null ? "unknown" : peer.toString();
    }

    /** Final non-empty comma-separated element of the final header field. */
    private static String finalValue(List<String> fields) {
        if (fields == null) {
            return "";
        }
        for (int f = fields.size() - 1; f >= 0; f--) {
            String[] parts = fields.get(f).split(",", -1);
            for (int i = parts.length - 1; i >= 0; i--) {
                if (!parts[i].isBlank()) {
                    return parts[i].trim();
                }
            }
            return "";
        }
        return "";
    }

    /** An address, optionally with a port: {@code 1.2.3.4}, {@code 1.2.3.4:80}, {@code [::1]:80}. */
    static IpAddress forwardedAddress(String text) {
        String value = text.trim();
        if (value.startsWith("[")) {
            int close = value.indexOf(']');
            if (close < 0) {
                return null;
            }
            String rest = value.substring(close + 1);
            if (!rest.isEmpty() && !rest.matches(":[0-9]{1,5}")) {
                return null;
            }
            return IpAddress.parse(value.substring(1, close));
        }
        IpAddress direct = IpAddress.parse(value);
        if (direct != null) {
            return direct;
        }
        int colon = value.lastIndexOf(':');
        if (colon > 0 && value.indexOf(':') == colon && value.substring(colon + 1).matches("[0-9]{1,5}")) {
            return IpAddress.parse(value.substring(0, colon));
        }
        return null;
    }

    /** The {@code for=} parameter of the final RFC 7239 element, quoted IPv6 with optional port. */
    static IpAddress forwardedParameter(String element) {
        for (String parameter : element.split(";")) {
            int eq = parameter.indexOf('=');
            if (eq > 0 && "for".equalsIgnoreCase(parameter.substring(0, eq).trim())) {
                String candidate = parameter.substring(eq + 1).trim();
                if (candidate.length() >= 2 && candidate.startsWith("\"") && candidate.endsWith("\"")) {
                    candidate = candidate.substring(1, candidate.length() - 1);
                }
                return forwardedAddress(candidate);
            }
        }
        return null;
    }

    private static IpAddress.Prefix range(String cidr) {
        return IpAddress.parsePrefix(cidr);
    }
}
