package org.cao.backend.canonical;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.HexFormat;
import java.util.Locale;
import java.util.Map;
import java.util.TreeMap;

/**
 * Content identity of a verified snapshot, byte-compatible with {@code directoryRevision} in
 * {@code server/internal/ingest/ingest.go}: SHA-256 over the type marker, every manifest entry in
 * UTF-8 key order (hash lowercased), the inventory digest and the repository-memory revision.
 */
public final class DataRevision {
    /** Revision of an absent repository-memory manifest: SHA-256 of {@code {"version":1,"campaigns":[]}}. */
    public static final String EMPTY_MEMORY = sha256Hex("{\"version\":1,\"campaigns\":[]}"
        .getBytes(StandardCharsets.UTF_8));

    private DataRevision() { }

    public static String compute(Map<String, String> manifest, byte[] inventory, String memoryRevision) {
        MessageDigest digest = sha256();
        digest.update("canonical-session-types:1\u0000".getBytes(StandardCharsets.UTF_8));
        // Go sorts by byte order; TreeMap over Strings orders by UTF-16, so compare UTF-8 bytes.
        Map<String, String> ordered = new TreeMap<>(DataRevision::byteOrder);
        ordered.putAll(manifest);
        ordered.forEach((key, hash) -> digest.update((key + "\u0000" + hash.toLowerCase(Locale.ROOT)
            + "\u0000").getBytes(StandardCharsets.UTF_8)));
        digest.update(("inventory\u0000" + sha256Hex(inventory)).getBytes(StandardCharsets.UTF_8));
        digest.update(("\u0000additional\u0000" + memoryRevision).getBytes(StandardCharsets.UTF_8));
        return "sha256:" + HexFormat.of().formatHex(digest.digest());
    }

    public static String sha256Hex(byte[] bytes) {
        return HexFormat.of().formatHex(sha256().digest(bytes));
    }

    private static int byteOrder(String a, String b) {
        byte[] x = a.getBytes(StandardCharsets.UTF_8);
        byte[] y = b.getBytes(StandardCharsets.UTF_8);
        return java.util.Arrays.compareUnsigned(x, y);
    }

    private static MessageDigest sha256() {
        try {
            return MessageDigest.getInstance("SHA-256");
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }
}
