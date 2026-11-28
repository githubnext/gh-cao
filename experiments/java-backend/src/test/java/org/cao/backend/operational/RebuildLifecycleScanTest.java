package org.cao.backend.operational;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.stream.LongStream;
import org.junit.jupiter.api.Test;

class RebuildLifecycleScanTest {
    private static final Instant NOW = Instant.parse("2026-01-03T00:00:00Z");
    private static final Instant OLD = NOW.minus(Duration.ofHours(2));
    private static final String ID = "a".repeat(64);
    private static final String OTHER = "b".repeat(64);

    @Test
    void graceUsesFirstStoredEventAndNotLatestDuplicateOrStatusFailure() {
        var result = scan(ev(1, "admitted", ID, OLD), ev(2, "admitted", ID, NOW),
            ev(3, "status_failed", ID, NOW), ev(4, "admitted", OTHER, NOW.minusSeconds(3599)));
        assertEquals("attention", result.status());
        assertTrue(result.historyComplete());
        assertEquals(1, result.missingTerminal());
        assertEquals(1, result.pending());
        assertEquals(0, result.completed());
        assertEquals(List.of("duplicate_admission", "status_write_failed"), result.findings().getFirst().issues());
        assertEquals(OLD.toString(), result.findings().getFirst().firstSeenAt());
        assertEquals("pending", result.findings().getLast().classification());
    }

    @Test
    void allThreeTerminalOutcomesCanResolveAdmissionsWithoutAStart() {
        for (String state : List.of("succeeded", "failed", "canceled")) {
            var result = scan(ev(1, "admitted", ID, OLD), terminal(2, state,
                "succeeded".equals(state) ? "success" : "failure", "r1"));
            assertEquals("ok", result.status(), state);
            assertEquals(1, result.completed());
            assertTrue(result.findings().isEmpty());
        }
    }

    @Test
    void statusFailureAloneIsNeitherAdmissionNorTerminal() {
        var result = scan(ev(1, "status_failed", ID, OLD));
        assertEquals("attention", result.status());
        assertEquals(0, result.missingTerminal());
        assertEquals("unknown", result.findings().getFirst().classification());
        assertEquals(List.of("admission_not_observed", "status_write_failed"), result.findings().getFirst().issues());
    }

    @Test
    void conflictingRevisionNeverSelectsAWinnerEvenAfterAnotherDuplicate() {
        var result = scan(ev(1, "admitted", ID, OLD), terminal(2, "succeeded", "success", "r1"),
            terminal(3, "succeeded", "success", "r2"), terminal(4, "succeeded", "success", "r1"));
        assertEquals("attention", result.status());
        assertEquals(1, result.completed());
        assertNull(result.findings().getFirst().terminalState());
        assertEquals(List.of("conflicting_terminal", "duplicate_terminal"), result.findings().getFirst().issues());
    }

    @Test
    void wrongTerminalOutcomeAndOutOfOrderEventsAreDiagnosed() {
        var result = scan(ev(1, "started", ID, OLD), ev(2, "started", ID, OLD),
            terminal(3, "succeeded", "failure", "r1"), ev(4, "admitted", ID, OLD));
        assertEquals("attention", result.status());
        assertEquals(0, result.completed());
        assertEquals(List.of("duplicate_start", "invalid_terminal", "unexpected_order"),
            result.findings().getFirst().issues());
    }

    @Test
    void malformedIdentityAndClockUncertaintyNeverBecomeMissingTerminalClaims() {
        var invalidId = scan(ev(1, "admitted", ID, OLD), ev(2, "completed", "not-hex", NOW));
        assertEquals("incomplete", invalidId.status());
        assertEquals(List.of("invalid_rebuild_id"), invalidId.issues());
        assertEquals("unknown", invalidId.findings().getFirst().classification());
        var clocks = scan(ev(1, "admitted", ID, null), ev(2, "started", OTHER, NOW.plusSeconds(301)));
        assertEquals("attention", clocks.status());
        assertEquals(0, clocks.missingTerminal());
        assertEquals(List.of("invalid_timestamp"), clocks.findings().getFirst().issues());
        assertEquals(List.of("admission_not_observed", "clock_uncertain"), clocks.findings().getLast().issues());
    }

    @Test
    void retainedAndSelectedPrefixesAllowSuffixFindingsButInteriorGapsDoNot() {
        var suffix = RebuildLifecycleScan.scan(reader(List.of(ev(7, "admitted", ID, OLD))),
            options(4, 10), NOW);
        assertEquals("incomplete", suffix.status());
        assertTrue(suffix.tailReached());
        assertEquals(List.of("retained_prefix", "selected_suffix"), suffix.issues());
        assertEquals(1, suffix.missingTerminal());
        var gap = scan(ev(1, "admitted", ID, OLD), ev(3, "started", ID, OLD));
        assertTrue(gap.tailReached());
        assertFalse(gap.historyComplete());
        assertEquals(List.of("history_gap"), gap.issues());
        assertEquals("unknown", gap.findings().getFirst().classification());
    }

    @Test
    void exactCapChecksTailAndLookaheadDoesNotAdvanceTheReportedSequence() {
        List<RebuildLifecycleScan.Observation> rows = LongStream.rangeClosed(1, 2001)
            .mapToObj(seq -> seq == 1 ? ev(seq, "admitted", ID, OLD)
                : new RebuildLifecycleScan.Observation(seq, OLD, "unrelated", "success", null, null, null, null))
            .toList();
        List<Integer> limits = new ArrayList<>();
        var capped = RebuildLifecycleScan.scan((after, limit) -> {
            limits.add(limit);
            return reader(rows).list(after, limit);
        }, options(0, 2000), NOW);
        assertEquals(List.of(1000, 1000, 1), limits);
        assertEquals(2000, capped.scanned());
        assertEquals(2000, capped.lastSequence());
        assertFalse(capped.tailReached());
        assertEquals("unknown", capped.findings().getFirst().classification());
        assertEquals(List.of("event_limit"), capped.issues());
        var exact = RebuildLifecycleScan.scan(reader(rows.subList(0, 2000)), options(0, 2000), NOW);
        assertTrue(exact.tailReached());
        assertEquals(1, exact.missingTerminal());
    }

    @Test
    void invalidPagesAndReadFailureDoNotInferMissingTerminal() {
        var oversized = RebuildLifecycleScan.scan((after, limit) -> List.of(
            ev(1, "admitted", ID, OLD), ev(2, "started", ID, OLD), terminal(3, "failed", "failure", "")),
            options(0, 1), NOW);
        assertEquals(List.of("invalid_page"), oversized.issues());
        var unordered = RebuildLifecycleScan.scan((after, limit) -> List.of(
            ev(1, "admitted", ID, OLD), ev(1, "started", ID, OLD)), options(0, 2), NOW);
        assertEquals(List.of("invalid_sequence"), unordered.issues());
        assertEquals(0, unordered.missingTerminal());
        var failed = RebuildLifecycleScan.scan((after, limit) -> {
            throw new OperationalStoreException("internal detail");
        }, options(0, 1000), NOW);
        assertEquals("incomplete", failed.status());
        assertEquals(List.of("read_failed"), failed.issues());
        assertFalse(failed.tailReached());
    }

    private static RebuildLifecycleScan.Result scan(RebuildLifecycleScan.Observation... rows) {
        return RebuildLifecycleScan.scan(reader(List.of(rows)), options(0, 1000), NOW);
    }

    private static RebuildLifecycleScan.Options options(long after, int cap) {
        return new RebuildLifecycleScan.Options(after, cap, Duration.ofHours(1));
    }

    private static RebuildLifecycleScan.Reader reader(List<RebuildLifecycleScan.Observation> rows) {
        return (after, limit) -> rows.stream().filter(row -> row.sequence() > after).limit(limit).toList();
    }

    private static RebuildLifecycleScan.Observation ev(long seq, String event, String id, Instant time) {
        return new RebuildLifecycleScan.Observation(seq, time, "admin.rebuild." + event,
            "success", id, null, null, null);
    }

    private static RebuildLifecycleScan.Observation terminal(long seq, String state, String outcome,
                                                              String revision) {
        return new RebuildLifecycleScan.Observation(seq, NOW, "admin.rebuild.completed", outcome,
            ID, state, revision, null);
    }
}
