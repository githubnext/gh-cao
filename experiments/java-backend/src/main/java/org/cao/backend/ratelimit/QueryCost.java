package org.cao.backend.ratelimit;

/**
 * Query cost from specs/server-rate-limiting.md §3.1: the greatest of one, execution seconds,
 * row operations in units of 250,000, peak working rows in units of 100,000 and estimated peak
 * working bytes in units of 16 MiB, capped at the bucket capacity. Inputs are aggregate counts only.
 */
public final class QueryCost {
    private static final long OPERATION_UNIT = 250_000;
    private static final long ROW_UNIT = 100_000;
    private static final long BYTE_UNIT = 16L << 20;

    private QueryCost() { }

    public static long of(long durationMillis, long operations, long peakWorkingRows,
        long peakWorkingBytes, long capacity) {
        long cost = Math.max(1, Math.max(ceil(durationMillis, 1000),
            Math.max(ceil(operations, OPERATION_UNIT), Math.max(ceil(peakWorkingRows, ROW_UNIT),
                ceil(peakWorkingBytes, BYTE_UNIT)))));
        return Math.min(cost, capacity);
    }

    private static long ceil(long value, long unit) {
        return value <= 0 ? 0 : (value + unit - 1) / unit;
    }
}
