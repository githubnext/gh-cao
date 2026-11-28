package org.cao.backend.operational;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.io.PrintStream;
import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.HashSet;
import java.util.Set;
import java.util.function.Function;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** One-shot equivalent of {@code audit lifecycles} for the experimental Java backend. */
public final class AuditLifecyclesMain {
    private static final ObjectMapper JSON = new ObjectMapper();
    private static final Pattern DURATION_PART = Pattern.compile("([0-9]+)(h|m|s)");
    private static final String USAGE = "AuditLifecyclesMain [--after SEQUENCE] [--max-events COUNT] "
        + "[--grace 1h] [--timeout 2m]";

    private AuditLifecyclesMain() {}

    public static void main(String[] args) {
        System.exit(run(args, System::getenv, Clock.systemUTC(), System.out, System.err));
    }

    static int run(String[] args, Function<String, String> env, Clock clock,
                   PrintStream stdout, PrintStream stderr) {
        if (args.length == 1 && "--help".equals(args[0])) {
            stdout.println(USAGE);
            return 0;
        }
        Settings settings;
        try {
            settings = settings(args);
        } catch (IllegalArgumentException | ArithmeticException e) {
            stderr.println("Invalid audit lifecycle options. " + USAGE);
            return 2;
        }
        Instant observed = clock.instant();
        String namespace = namespace(env);
        try (PostgresAuditReader reader = PostgresAuditReader.open(PostgresEndpoint.parse(
            env.apply("CAO_AUDIT_READER_POSTGRES_URL")), namespace, settings.timeout())) {
            RebuildLifecycleScan.Result result = RebuildLifecycleScan.scan(reader, settings.scan(), observed);
            stdout.println(JSON.writeValueAsString(result));
            if (stdout.checkError()) {
                stderr.println("Could not write audit lifecycle observation.");
                return 1;
            }
            return "ok".equals(result.status()) ? 0 : 1;
        } catch (OperationalStoreException | IllegalArgumentException e) {
            stderr.println("Could not open the configured read-only audit evidence store.");
            return 1;
        } catch (JsonProcessingException e) {
            stderr.println("Could not encode audit lifecycle observation.");
            return 1;
        }
    }

    private static String namespace(Function<String, String> env) {
        for (String key : new String[]{"CAO_OPERATIONAL_NAMESPACE", "CAO_DATABASE_NAMESPACE"}) {
            String value = env.apply(key);
            if (value != null && !value.isBlank()) {
                return value.strip();
            }
        }
        return "hosted-dashboard";
    }

    private record Settings(RebuildLifecycleScan.Options scan, Duration timeout) {}

    private static Settings settings(String[] args) {
        long after = 0;
        int maxEvents = 10_000;
        Duration grace = Duration.ofHours(1);
        Duration timeout = Duration.ofMinutes(2);
        Set<String> seen = new HashSet<>();
        for (int i = 0; i < args.length; i++) {
            String flag = args[i];
            if (!seen.add(flag) || ++i == args.length) {
                throw new IllegalArgumentException("duplicate or missing option value");
            }
            String value = args[i];
            switch (flag) {
                case "--after" -> after = Long.parseLong(value);
                case "--max-events" -> maxEvents = Integer.parseInt(value);
                case "--grace" -> grace = duration(value);
                case "--timeout" -> timeout = duration(value);
                default -> throw new IllegalArgumentException("unknown option");
            }
        }
        if (timeout.compareTo(Duration.ofSeconds(1)) < 0 || timeout.compareTo(Duration.ofMinutes(30)) > 0) {
            throw new IllegalArgumentException("invalid audit lifecycle timeout");
        }
        return new Settings(new RebuildLifecycleScan.Options(after, maxEvents, grace), timeout);
    }

    private static Duration duration(String input) {
        Matcher pieces = DURATION_PART.matcher(input);
        Duration result = Duration.ZERO;
        int position = 0;
        while (pieces.find() && pieces.start() == position) {
            long amount = Long.parseLong(pieces.group(1));
            result = result.plus(switch (pieces.group(2)) {
                case "h" -> Duration.ofHours(amount);
                case "m" -> Duration.ofMinutes(amount);
                default -> Duration.ofSeconds(amount);
            });
            position = pieces.end();
        }
        if (position == 0 || position != input.length()) {
            throw new IllegalArgumentException("invalid duration");
        }
        return result;
    }
}
