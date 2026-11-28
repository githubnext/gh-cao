package org.cao.backend.operational;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.fasterxml.jackson.databind.PropertyNamingStrategies;
import com.fasterxml.jackson.databind.annotation.JsonNaming;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;
import java.util.regex.Pattern;

/** Observes retained evidence only; never verifies the chain, infers execution, or keeps a cursor. */
final class RebuildLifecycleScan {
    private static final Pattern REBUILD_ID = Pattern.compile("[0-9a-fA-F]{64}");
    private static final Duration CLOCK_MARGIN = Duration.ofMinutes(5);
    private static final Set<String> LIFECYCLE_EVENTS = Set.of("admin.rebuild.admitted",
        "admin.rebuild.started", "admin.rebuild.completed", "admin.rebuild.status_failed");

    private RebuildLifecycleScan() {}

    record Options(long after, int maxEvents, Duration grace) {
        Options {
            if (after < 0 || maxEvents < 1 || maxEvents > 100_000
                || grace.compareTo(Duration.ofMinutes(35)) < 0
                || grace.compareTo(Duration.ofDays(7)) > 0) {
                throw new IllegalArgumentException("invalid audit lifecycle bounds");
            }
        }
    }

    @FunctionalInterface
    interface Reader {
        List<Observation> list(long after, int limit);
    }

    record Observation(long sequence, Instant occurredAt, String event, String outcome,
                       String rebuildId, String state, String revision, String dataRevision) {}

    @JsonNaming(PropertyNamingStrategies.SnakeCaseStrategy.class)
    record Result(String status, String observedAt, long graceSeconds, long afterSequence,
                  long firstSequence, long lastSequence, int scanned, boolean tailReached,
                  boolean historyComplete, int completed, int pending, int missingTerminal,
                  List<String> issues, List<Finding> findings) {}

    @JsonNaming(PropertyNamingStrategies.SnakeCaseStrategy.class)
    @JsonInclude(JsonInclude.Include.NON_NULL)
    record Finding(String rebuildId, long firstSequence, long lastSequence, String firstSeenAt,
                   String classification, String terminalState, List<String> issues) {}

    static Result scan(Reader reader, Options options, Instant now) {
        return new Scan(options, now).read(reader);
    }

    private static final class Scan {
        private final Options options;
        private final Instant now;
        private final Map<String, Lifecycle> lifecycles = new LinkedHashMap<>();
        private final Set<String> issues = new TreeSet<>();
        private long firstSequence;
        private long cursor;
        private int scanned;

        Scan(Options options, Instant now) {
            this.options = options;
            this.now = now;
            cursor = options.after();
            if (cursor > 0) {
                issues.add("selected_suffix");
            }
        }

        Result read(Reader reader) {
            boolean tail = false;
            pages: while (true) {
                int limit = Math.min(AuditFilter.MAX_LIMIT, options.maxEvents() - scanned + 1);
                List<Observation> page;
                try {
                    page = reader.list(cursor, limit);
                } catch (OperationalStoreException e) {
                    issues.add("read_failed");
                    break;
                }
                if (page.size() > limit) {
                    issues.add("invalid_page");
                    break;
                }
                for (Observation row : page) {
                    if (row.sequence() <= cursor) {
                        issues.add("invalid_sequence");
                        break pages;
                    }
                    if (row.sequence() - cursor > 1) {
                        issues.add(scanned == 0 ? "retained_prefix" : "history_gap");
                    }
                    if (scanned == options.maxEvents()) {
                        issues.add("event_limit");
                        break pages;
                    }
                    if (scanned++ == 0) {
                        firstSequence = row.sequence();
                    }
                    cursor = row.sequence();
                    observe(row);
                }
                if (page.size() < limit) {
                    tail = true;
                    break;
                }
            }
            return summarize(tail);
        }

        private void observe(Observation row) {
            if (!LIFECYCLE_EVENTS.contains(row.event())) {
                return;
            }
            if (row.rebuildId() == null || !REBUILD_ID.matcher(row.rebuildId()).matches()) {
                issues.add("invalid_rebuild_id");
                return;
            }
            lifecycles.computeIfAbsent(row.rebuildId(), id -> new Lifecycle(row)).observe(row, now);
        }

        private Result summarize(boolean tail) {
            boolean complete = tail && !issues.contains("retained_prefix")
                && !issues.contains("selected_suffix") && !issues.contains("history_gap");
            boolean canInferMissing = tail && !issues.contains("history_gap")
                && !issues.contains("invalid_rebuild_id");
            List<Finding> findings = new ArrayList<>();
            int completed = 0;
            int pending = 0;
            int missing = 0;
            boolean uncertain = false;
            for (Map.Entry<String, Lifecycle> entry : lifecycles.entrySet()) {
                Lifecycle lifecycle = entry.getValue();
                String classification = lifecycle.classify(canInferMissing, now, options.grace());
                switch (classification) {
                    case "terminal_observed" -> completed++;
                    case "pending" -> pending++;
                    case "missing_terminal" -> missing++;
                    default -> { /* Unknown is never counted as a terminal or a pending event. */ }
                }
                if (lifecycle.admissions == 0) {
                    lifecycle.issues.add("admission_not_observed");
                }
                if (lifecycle.terminalState == null || !lifecycle.issues.isEmpty()) {
                    findings.add(lifecycle.finding(entry.getKey(), classification));
                }
                uncertain |= !lifecycle.issues.isEmpty();
            }
            String status = "ok";
            if (!complete || !issues.isEmpty()) {
                status = "incomplete";
            } else if (missing > 0 || uncertain) {
                status = "attention";
            }
            return new Result(status, now.toString(), options.grace().toSeconds(), options.after(),
                firstSequence, scanned == 0 ? 0 : cursor, scanned, tail, complete,
                completed, pending, missing, List.copyOf(issues), List.copyOf(findings));
        }
    }

    private static final class Lifecycle {
        private final long firstSequence;
        private final Instant firstSeenAt;
        private final Set<String> issues = new TreeSet<>();
        private long lastSequence;
        private int admissions;
        private int starts;
        private int completions;
        private byte[] terminalFingerprint;
        private String terminalState;

        Lifecycle(Observation first) {
            firstSequence = first.sequence();
            firstSeenAt = first.occurredAt();
        }

        void observe(Observation row, Instant now) {
            lastSequence = row.sequence();
            if (row.occurredAt() == null) {
                issues.add("invalid_timestamp");
            } else if (Duration.between(now, row.occurredAt()).compareTo(CLOCK_MARGIN) > 0) {
                issues.add("clock_uncertain");
            }
            switch (row.event()) {
                case "admin.rebuild.admitted" -> {
                    if (++admissions > 1) {
                        issues.add("duplicate_admission");
                    }
                    if (starts > 0 || completions > 0) {
                        issues.add("unexpected_order");
                    }
                }
                case "admin.rebuild.started" -> {
                    if (++starts > 1) {
                        issues.add("duplicate_start");
                    }
                    if (completions > 0) {
                        issues.add("unexpected_order");
                    }
                }
                case "admin.rebuild.completed" -> terminal(row);
                case "admin.rebuild.status_failed" -> issues.add("status_write_failed");
                default -> throw new IllegalArgumentException("unexpected lifecycle event");
            }
        }

        private void terminal(Observation row) {
            if (++completions > 1) {
                issues.add("duplicate_terminal");
            }
            boolean valid = "succeeded".equals(row.state()) && "success".equals(row.outcome())
                || ("failed".equals(row.state()) || "canceled".equals(row.state()))
                    && "failure".equals(row.outcome());
            if (!valid) {
                issues.add("invalid_terminal");
                return;
            }
            byte[] fingerprint = fingerprint(row.state(), row.revision(), row.dataRevision());
            if (terminalFingerprint == null) {
                terminalFingerprint = fingerprint;
                terminalState = row.state();
            } else if (!Arrays.equals(terminalFingerprint, fingerprint)) {
                issues.add("conflicting_terminal");
                terminalState = null;
            }
        }

        String classify(boolean canInferMissing, Instant now, Duration grace) {
            if (terminalFingerprint != null) {
                return "terminal_observed";
            }
            if (!canInferMissing || (admissions == 0 && starts == 0) || issues.contains("invalid_timestamp")
                || issues.contains("clock_uncertain")) {
                return "unknown";
            }
            return Duration.between(firstSeenAt, now).compareTo(grace) < 0
                ? "pending" : "missing_terminal";
        }

        Finding finding(String id, String classification) {
            return new Finding(id, firstSequence, lastSequence,
                firstSeenAt == null ? null : firstSeenAt.toString(), classification,
                terminalState, List.copyOf(issues));
        }
    }

    /** Keep a fixed-size comparison token, not arbitrary revision attributes, in each summary. */
    private static byte[] fingerprint(String... fields) {
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            for (String field : fields) {
                byte[] value = (field == null ? "" : field).getBytes(StandardCharsets.UTF_8);
                digest.update(ByteBuffer.allocate(Integer.BYTES).putInt(value.length).array());
                digest.update(value);
            }
            return digest.digest();
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException("SHA-256 missing from Java runtime", e);
        }
    }
}
