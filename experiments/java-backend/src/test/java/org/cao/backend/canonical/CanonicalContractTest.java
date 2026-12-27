package org.cao.backend.canonical;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.junit.jupiter.api.Test;

/**
 * The pinned field list must equal the models in {@code server/spec/storage.tsp} at the checkout. The
 * TypeSpec is read-only evidence: when it changes, this test fails instead of silently diverging.
 */
class CanonicalContractTest {
    private static final Path TSP = Path.of("..", "..", "server", "spec", "storage.tsp");

    private static List<String> fromTypeSpec(String model) throws IOException {
        String source = Files.readString(TSP);
        Matcher start = Pattern.compile("(?m)^model " + model + " \\{").matcher(source);
        assertTrue(start.find(), model + " is not declared");
        String body = source.substring(start.end(), source.indexOf("\n}", start.end()));
        List<String> fields = new ArrayList<>();
        String parent = "-";
        for (String raw : body.split("\n")) {
            String line = raw.strip();
            Matcher p = Pattern.compile("@parent\\(\"(\\w+)\"").matcher(line);
            if (p.find()) {
                parent = p.group(1);
                continue;
            }
            Matcher f = Pattern.compile("^(\\w+)(\\?)?: ([\\w.]+);").matcher(line);
            if (f.find()) {
                String kind = switch (f.group(3)) {
                    case "string" -> "STRING";
                    case "utcDateTime" -> "TIMESTAMP";
                    case "boolean" -> "BOOLEAN";
                    case "int64" -> "BIGINT";
                    case "decimal" -> "NUMERIC";
                    case "Values.Link" -> "LINK";
                    default -> throw new AssertionError("unmapped type " + f.group(3));
                };
                fields.add(f.group(1) + ":" + kind + ":" + (f.group(2) == null) + ":" + parent);
                parent = "-";
            }
        }
        return fields;
    }

    @Test
    void pinnedFieldsEqualTheTypeSpecModels() throws IOException {
        for (String name : List.of("campaigns", "repositories", "workflows", "runs")) {
            List<String> expected = fromTypeSpec(name);
            List<String> actual = CanonicalContract.get().collection(name).orElseThrow().fields().stream()
                .map(f -> f.name() + ":" + f.kind() + ":" + f.required() + ":"
                    + (f.parent() == null ? "-" : f.parent()))
                .toList();
            assertEquals(expected, actual, name);
        }
    }

    @Test
    void relationshipsAreTheTypeSpecParents() {
        CanonicalContract contract = CanonicalContract.get();
        assertEquals("repositories", contract.collection("workflows").orElseThrow()
            .field("repositoryId").orElseThrow().parent());
        assertEquals("workflows", contract.collection("runs").orElseThrow()
            .field("workflowId").orElseThrow().parent());
        assertEquals("campaigns", contract.collection("workflows").orElseThrow()
            .field("campaignId").orElseThrow().parent());
        assertFalse(contract.collection("workflows").orElseThrow().field("campaignId").orElseThrow()
            .required());
        assertEquals(Optional.empty(), contract.collection("runs").orElseThrow().field("noSuchField"));
        assertEquals(List.of("campaigns", "repositories", "workflows", "runs"),
            contract.collections().stream().map(CanonicalContract.Collection::name).toList());
    }

    @Test
    void linkFieldsFlattenIntoStorageColumns() {
        List<String> columns = CanonicalContract.get().collection("repositories").orElseThrow().columns()
            .stream().map(CanonicalContract.Column::name).toList();
        assertTrue(columns.containsAll(List.of("repository_link_object", "repository_link_relation",
            "repository_link_href", "repository_link_label")));
        assertTrue(CanonicalContract.get().digest().matches("[0-9a-f]{64}"));
    }

    @Test
    void generatedDdlNamesOnlyContractIdentifiers() {
        for (String statement : CanonicalBootstrap.ddl(CanonicalContract.get())) {
            assertFalse(statement.contains("'; "), statement);
        }
        assertTrue(CanonicalBootstrap.ddl(CanonicalContract.get()).stream()
            .anyMatch(s -> s.contains("DEFERRABLE INITIALLY DEFERRED")));
    }
}
