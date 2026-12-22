package org.cao.backend.ratelimit;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Duration;
import java.time.Instant;
import org.junit.jupiter.api.Test;

/** Vectors mirror server/internal/operational/postgres/limiter_test.go. */
class TokenBucketTest {
    private static final Instant START = Instant.parse("2026-01-01T00:00:00Z");
    private static final Duration SECOND = Duration.ofSeconds(1);

    @Test
    void spendsOneTokenAndRefillsWithoutExceedingCapacity() {
        TokenBucket.Outcome first = TokenBucket.advance(new TokenBucket.State(4, START), START, 4, 1,
            SECOND);
        assertTrue(first.result().allowed());
        assertEquals(3, first.result().remaining());
        assertEquals(Duration.ZERO, first.result().retryAfter());
        assertEquals(Duration.ofMillis(250), first.result().resetAfter());

        Instant later = START.plusMillis(500);
        TokenBucket.Outcome second = TokenBucket.advance(first.state(), later, 4, 1, SECOND);
        assertTrue(second.result().allowed());
        assertEquals(3, second.result().remaining());
        assertEquals(later, second.state().at());
    }

    @Test
    void singleTokenDenialPreservesFractionsAndMultiTokenDenialDrains() {
        TokenBucket.Outcome single = TokenBucket.advance(new TokenBucket.State(0, START), START, 2,
            1, SECOND);
        assertFalse(single.result().allowed());
        assertEquals(Duration.ofMillis(500), single.result().retryAfter());
        assertEquals(0, single.state().tokens());

        TokenBucket.Outcome fractional = TokenBucket.advance(new TokenBucket.State(0.5, START),
            START, 2, 1, SECOND);
        assertFalse(fractional.result().allowed());
        assertEquals(0.5, fractional.state().tokens());

        TokenBucket.Outcome multi = TokenBucket.advance(new TokenBucket.State(1, START), START, 4,
            2, SECOND);
        assertFalse(multi.result().allowed());
        assertEquals(0, multi.state().tokens());
        assertEquals(0, multi.result().remaining());
        assertEquals(Duration.ofMillis(500), multi.result().retryAfter());
    }

    @Test
    void backwardClockCreatesNoTokensAndNeverMovesTimeBack() {
        Instant at = START.plusSeconds(10);
        TokenBucket.Outcome outcome = TokenBucket.advance(new TokenBucket.State(1, at),
            at.minus(Duration.ofHours(1)), 2, 1, SECOND);
        assertTrue(outcome.result().allowed());
        assertEquals(0, outcome.result().remaining());
        assertEquals(at, outcome.state().at());
    }

    @Test
    void rejectsEveryInvalidArgumentBeforeAnyStateIsTouched() {
        Duration minute = Duration.ofMinutes(1);
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("", 1, 1, minute));
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("  ", 1, 1, minute));
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("a\0b", 1, 1, minute));
        assertThrows(LimiterInputException.class,
            () -> TokenBucket.validate("x".repeat(1025), 1, 1, minute));
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("a", 0, 1, minute));
        assertThrows(LimiterInputException.class,
            () -> TokenBucket.validate("a", (1L << 40) + 1, 1, minute));
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("a", 5, 0, minute));
        assertThrows(LimiterInputException.class, () -> TokenBucket.validate("a", 5, 6, minute));
        assertThrows(LimiterInputException.class,
            () -> TokenBucket.validate("a", 5, 1, Duration.ofNanos(999_999)));
        assertThrows(LimiterInputException.class,
            () -> TokenBucket.validate("a", 5, 1, Duration.ofNanos(Long.MAX_VALUE)));
        TokenBucket.validate("x".repeat(1024), 1L << 40, 1L << 40, Duration.ofMillis(1));
    }

    @Test
    void queryCostIsTheGreatestFactorCappedAtCapacity() {
        long cap = 30;
        assertEquals(1, QueryCost.of(0, 0, 0, 0, cap));
        assertEquals(2, QueryCost.of(1001, 0, 0, 0, cap));
        assertEquals(1, QueryCost.of(1000, 250_000, 100_000, 16L << 20, cap));
        assertEquals(2, QueryCost.of(0, 250_001, 0, 0, cap));
        assertEquals(3, QueryCost.of(0, 0, 200_001, 0, cap));
        assertEquals(4, QueryCost.of(0, 0, 0, (3L << 24) + 1, cap));
        assertEquals(4, QueryCost.of(2000, 1_000_000, 100_000, 1, cap));
        assertEquals(30, QueryCost.of(500_000, 0, 0, 0, cap));
    }

    @Test
    void policyHeaderIsCapacityAndWindowSeconds() {
        assertEquals("1200;w=60", RateLimitPolicy.EDGE.policyHeader());
        assertEquals("600;w=60", RateLimitPolicy.PUBLIC.policyHeader());
    }
}
