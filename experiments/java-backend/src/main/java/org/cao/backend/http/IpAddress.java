package org.cao.backend.http;

import java.util.Arrays;

/**
 * Strict IP literal and CIDR handling with no name resolution. IPv4-mapped IPv6 addresses are
 * unmapped to IPv4 for peer and forwarded addresses; configured prefixes are never unmapped.
 */
final class IpAddress {
    private final byte[] bytes;

    private IpAddress(byte[] bytes) {
        this.bytes = bytes;
    }

    /** A CIDR prefix whose host bits are masked off. */
    record Prefix(IpAddress network, int bits) {
        boolean contains(IpAddress address) {
            return address.bytes.length == network.bytes.length
                && sharesPrefix(network.bytes, address.bytes, bits);
        }

        /** True when every address in {@code inner} lies inside this prefix. */
        boolean covers(Prefix inner) {
            return inner.bits >= bits && contains(inner.network);
        }
    }

    /** Parses an IPv4 or IPv6 literal; null for anything else (names, zones, legacy forms). */
    static IpAddress parse(String text) {
        byte[] raw = parseRaw(text);
        if (raw == null) {
            return null;
        }
        if (raw.length == 16 && isV4Mapped(raw)) {
            return new IpAddress(Arrays.copyOfRange(raw, 12, 16));
        }
        return new IpAddress(raw);
    }

    /** Parses {@code address/bits}; null when malformed. The result is masked to its prefix length. */
    static Prefix parsePrefix(String text) {
        int slash = text.indexOf('/');
        if (slash <= 0 || slash != text.lastIndexOf('/')) {
            return null;
        }
        byte[] raw = parseRaw(text.substring(0, slash));
        String length = text.substring(slash + 1);
        if (raw == null || !length.matches("[0-9]{1,3}") || (length.length() > 1
            && length.charAt(0) == '0')) {
            return null;
        }
        int bits = Integer.parseInt(length);
        if (bits > raw.length * 8) {
            return null;
        }
        byte[] masked = new byte[raw.length];
        for (int i = 0; i < raw.length; i++) {
            int keep = Math.max(0, Math.min(8, bits - i * 8));
            masked[i] = (byte) (raw[i] & mask(keep));
        }
        return new Prefix(new IpAddress(masked), bits);
    }

    private static boolean sharesPrefix(byte[] a, byte[] b, int bits) {
        for (int i = 0; i < a.length; i++) {
            int keep = Math.max(0, Math.min(8, bits - i * 8));
            if (keep == 0) {
                return true;
            }
            if (((a[i] ^ b[i]) & mask(keep)) != 0) {
                return false;
            }
        }
        return true;
    }

    private static int mask(int keepBits) {
        return (0xFF00 >> keepBits) & 0xFF;
    }

    private static boolean isV4Mapped(byte[] raw) {
        for (int i = 0; i < 10; i++) {
            if (raw[i] != 0) {
                return false;
            }
        }
        return raw[10] == (byte) 0xFF && raw[11] == (byte) 0xFF;
    }

    private static byte[] parseRaw(String text) {
        if (text == null || text.isEmpty()) {
            return null;
        }
        return text.indexOf(':') >= 0 ? parseV6(text) : parseV4(text);
    }

    private static byte[] parseV4(String text) {
        String[] parts = text.split("\\.", -1);
        if (parts.length != 4) {
            return null;
        }
        byte[] out = new byte[4];
        for (int i = 0; i < 4; i++) {
            String p = parts[i];
            if (!p.matches("[0-9]{1,3}") || (p.length() > 1 && p.charAt(0) == '0')
                || Integer.parseInt(p) > 255) {
                return null;
            }
            out[i] = (byte) Integer.parseInt(p);
        }
        return out;
    }

    private static byte[] parseV6(String text) {
        int gap = text.indexOf("::");
        if (gap >= 0 && text.indexOf("::", gap + 1) >= 0) {
            return null;
        }
        String head = gap >= 0 ? text.substring(0, gap) : text;
        String tail = gap >= 0 ? text.substring(gap + 2) : "";
        int[] first = groups(head, gap >= 0);
        int[] second = gap >= 0 ? groups(tail, true) : new int[0];
        if (first == null || second == null) {
            return null;
        }
        int total = first.length + second.length;
        if (gap >= 0 ? total > 7 : total != 8) {
            return null;
        }
        int[] all = new int[8];
        System.arraycopy(first, 0, all, 0, first.length);
        System.arraycopy(second, 0, all, 8 - second.length, second.length);
        byte[] out = new byte[16];
        for (int i = 0; i < 8; i++) {
            out[i * 2] = (byte) (all[i] >> 8);
            out[i * 2 + 1] = (byte) all[i];
        }
        return out;
    }

    /** Colon-separated groups; an embedded dotted IPv4 is allowed only last and counts as two. */
    private static int[] groups(String text, boolean allowEmpty) {
        if (text.isEmpty()) {
            return allowEmpty ? new int[0] : null;
        }
        String[] parts = text.split(":", -1);
        int[] out = new int[parts.length + (parts[parts.length - 1].indexOf('.') >= 0 ? 1 : 0)];
        int n = 0;
        for (int i = 0; i < parts.length; i++) {
            String p = parts[i];
            if (i == parts.length - 1 && p.indexOf('.') >= 0) {
                byte[] v4 = parseV4(p);
                if (v4 == null) {
                    return null;
                }
                out[n++] = ((v4[0] & 0xFF) << 8) | (v4[1] & 0xFF);
                out[n++] = ((v4[2] & 0xFF) << 8) | (v4[3] & 0xFF);
            } else if (p.matches("[0-9a-fA-F]{1,4}")) {
                out[n++] = Integer.parseInt(p, 16);
            } else {
                return null;
            }
        }
        return out;
    }

    /** Canonical text: dotted IPv4, or compressed lower-case IPv6 (longest zero run, first wins). */
    @Override
    public String toString() {
        if (bytes.length == 4) {
            return (bytes[0] & 0xFF) + "." + (bytes[1] & 0xFF) + "." + (bytes[2] & 0xFF) + "."
                + (bytes[3] & 0xFF);
        }
        int[] g = new int[8];
        for (int i = 0; i < 8; i++) {
            g[i] = ((bytes[i * 2] & 0xFF) << 8) | (bytes[i * 2 + 1] & 0xFF);
        }
        int bestStart = -1;
        int bestLength = 0;
        for (int i = 0; i < 8; i++) {
            int j = i;
            while (j < 8 && g[j] == 0) {
                j++;
            }
            if (j - i > bestLength) {
                bestStart = i;
                bestLength = j - i;
            }
            i = Math.max(i, j);
        }
        if (bestLength < 2) {
            bestStart = -1;
        }
        StringBuilder out = new StringBuilder();
        for (int i = 0; i < 8; i++) {
            if (i == bestStart) {
                out.append("::");
                i += bestLength - 1;
                continue;
            }
            if (out.length() > 0 && out.charAt(out.length() - 1) != ':') {
                out.append(':');
            }
            out.append(Integer.toHexString(g[i]));
        }
        return out.toString();
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof IpAddress a && Arrays.equals(bytes, a.bytes);
    }

    @Override
    public int hashCode() {
        return Arrays.hashCode(bytes);
    }
}
