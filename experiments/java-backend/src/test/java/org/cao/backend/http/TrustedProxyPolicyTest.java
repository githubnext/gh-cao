package org.cao.backend.http;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** specs/server-rate-limiting.md §4 and conformance tests 6-7. */
class TrustedProxyPolicyTest {
    private static final TrustedProxyPolicy POLICY = TrustedProxyPolicy.parse("10.0.0.0/8, ::1/128");

    private static Map<String, List<String>> headers(String name, String... fields) {
        return Map.of(name, List.of(fields));
    }

    @Test
    void acceptsOnlyPrefixesInsideTheAllowedRanges() {
        TrustedProxyPolicy.parse("10.1.2.0/24,172.16.0.0/12,192.168.1.1/32,127.0.0.0/8,::1/128,"
            + "fc00::/7,fd12::/16,100.100.0.0/17,100.100.128.0/19,100.100.160.0/19,100.100.192.0/19");
        for (String bad : new String[] {"0.0.0.0/0", "10.0.0.0/7", "172.0.0.0/8", "8.8.8.8/32",
            "100.100.0.0/16", "::/0", "fe80::/10", "10.0.0.0", "10.0.0.0/33", "10.0.0.0/08",
            "example.com/8", "10.0.0.0/8/8"}) {
            assertThrows(IllegalArgumentException.class, () -> TrustedProxyPolicy.parse(bad), bad);
        }
        assertFalse(TrustedProxyPolicy.parse("").configured());
        assertFalse(TrustedProxyPolicy.parse(null).configured());
    }

    @Test
    void untrustedPeerIgnoresEveryForwardingHeader() {
        assertEquals("203.0.113.9", POLICY.clientAddress("203.0.113.9",
            headers("x-forwarded-for", "198.51.100.1")));
        assertEquals("203.0.113.9", TrustedProxyPolicy.none().clientAddress("203.0.113.9",
            headers("x-forwarded-for", "198.51.100.1")));
        assertFalse(TrustedProxyPolicy.none().trusts("127.0.0.1"));
    }

    @Test
    void trustedPeerUsesOnlyTheFinalNonEmptyValueOfTheFinalField() {
        assertEquals("198.51.100.7", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "192.0.2.1, 198.51.100.7")));
        assertEquals("198.51.100.7", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "192.0.2.1", "203.0.113.1, 198.51.100.7, ,")));
        assertEquals("198.51.100.7", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "198.51.100.7:4711")));
        assertEquals("2001:db8::1", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "[2001:DB8:0:0:0:0:0:1]:4711")));
        assertEquals("2001:db8::1", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "2001:db8::1")));
        assertEquals("203.0.113.8", POLICY.clientAddress("::ffff:10.0.0.5",
            headers("x-forwarded-for", "::ffff:203.0.113.8")));
    }

    @Test
    void malformedOrObfuscatedFinalValueFallsBackToThePeerNotAnEarlierValue() {
        for (String bad : new String[] {"unknown", "_hidden", "999.1.1.1", "1.2.3", "[::1", "1.2.3.4:x",
            "1:2:3", "01.2.3.4"}) {
            assertEquals("10.0.0.5", POLICY.clientAddress("10.0.0.5",
                headers("x-forwarded-for", "192.0.2.1, " + bad)), bad);
        }
        assertEquals("10.0.0.5", POLICY.clientAddress("10.0.0.5",
            headers("x-forwarded-for", "192.0.2.1", "")));
    }

    @Test
    void forwardedHeaderIsUsedOnlyWhenXForwardedForIsAbsentAndXForwardedForTakesPrecedence() {
        assertEquals("198.51.100.7", POLICY.clientAddress("10.0.0.5",
            headers("forwarded", "for=192.0.2.60;proto=http, for=198.51.100.7;by=10.0.0.5")));
        assertEquals("2001:db8:cafe::17", POLICY.clientAddress("10.0.0.5",
            headers("forwarded", "For=\"[2001:db8:cafe::17]:4711\"")));
        assertEquals("10.0.0.5", POLICY.clientAddress("10.0.0.5",
            headers("forwarded", "for=_obfuscated")));
        assertEquals("10.0.0.5", POLICY.clientAddress("10.0.0.5",
            headers("forwarded", "for=unknown")));
        Map<String, List<String>> both = Map.of("x-forwarded-for", List.of("198.51.100.1"),
            "forwarded", List.of("for=198.51.100.2"));
        assertEquals("198.51.100.1", POLICY.clientAddress("10.0.0.5", both));
        Map<String, List<String>> badXff = Map.of("x-forwarded-for", List.of("junk"),
            "forwarded", List.of("for=198.51.100.2"));
        assertEquals("10.0.0.5", POLICY.clientAddress("10.0.0.5", badXff));
    }

    @Test
    void trustFollowsPrefixMembershipIncludingMappedIpv4() {
        assertTrue(POLICY.trusts("10.255.255.255"));
        assertTrue(POLICY.trusts("::ffff:10.0.0.1"));
        assertTrue(POLICY.trusts("::1"));
        assertFalse(POLICY.trusts("11.0.0.1"));
        assertFalse(POLICY.trusts("example.com"));
    }
}
