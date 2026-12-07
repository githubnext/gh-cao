package sessionarchive

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDuckDBProtectedRequestAccountingIntegration(t *testing.T) {
	const (
		name  = "protected-request-accounting-evidence"
		logs  = "sandbox/firewall/logs/api-proxy-logs/token-usage.jsonl"
		audit = "sandbox/firewall/audit/api-proxy-logs/token-usage.jsonl"
	)
	query, err := os.ReadFile("testdata/grader-components/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var definition Definition
	if err := json.Unmarshal(query, &definition); err != nil {
		t.Fatal(err)
	}
	request, err := json.Marshal(map[string]any{"kind": "session-query", "repository": strings.Repeat("o", 39) + "/" + strings.Repeat("r", 100),
		"language-version": "0.2.0", "query": json.RawMessage(query)})
	if err != nil || len(request) > MaxRequestBytes {
		t.Fatalf("invalid session-query envelope: %d bytes, %v", len(request), err)
	}
	policy, err := os.ReadFile("testdata/evidence-policy.json")
	if err != nil {
		t.Fatal(err)
	}
	event := func(kind, component, phase, path, data string) string {
		return `{"type":"` + kind + `","provenance":{"component":"` + component + `","phase":"` + phase + `","path":"` + path + `"},"data":` + data + "}\n"
	}
	usage := func(path, id, input, output string) string {
		return event("firewall.token_usage", "firewall", "agent", path,
			`{"requestId":`+id+`,"usage":{"inputTokens":`+input+`,"outputTokens":`+output+`}}`)
	}
	const data = `{"requestId":"shared","usage":{"inputTokens":1,"outputTokens":2}}`
	outside := event("firewall.token_usage", "agent", "agent", logs, data) +
		event("firewall.token_usage", "firewall", "detection", logs, data) +
		event("firewall.token_usage", "firewall", "agent", "other/token-usage.jsonl", data) +
		event("usage.report", "agent", "agent", logs, data)
	// All inputs are synthetic. Independently project identities only for cases
	// explicitly opting in; the unchanged replay policy excludes firewall requestId.
	type counts struct {
		rows, unexpected, ungroupable, excludedIDs, redactedIDs int
		groups, duplicate, complete, incomplete, conflict, held int
	}
	type scenario struct {
		name, raw string
		fields    []string
		want      counts
		reason    string
	}
	cases := []scenario{
		{"matching-and-partial", outside + usage(logs, `"shared"`, `0`, `0`) + usage(audit, `"shared"`, `0`, `0`) +
			usage(logs, `"partial"`, `null`, `7`) + usage(audit, `"partial"`, `-1`, `7`) +
			event("usage.report", "firewall", "agent", audit, data),
			[]string{"requestId", "usage"}, counts{rows: 4, unexpected: 1, groups: 2, duplicate: 2, complete: 1, incomplete: 1}, "projected-fields-only"},
		{"input-output-and-null-conflicts", usage(logs, `"shared"`, `8`, `2`) + usage(logs, `"shared"`, `9`, `2`) +
			usage(logs, `"output"`, `7`, `0`) + usage(logs, `"output"`, `7`, `null`) + usage(logs, `"output"`, `7`, `0`) +
			usage(logs, `"max"`, `9007199254740991`, `1`) + usage(audit, `"max"`, `9007199254740991`, `2`),
			[]string{"requestId", "usage"}, counts{rows: 7, groups: 3, duplicate: 4, conflict: 3}, "projected-fields-only"},
		{"id-hygiene-and-hidden-count", usage(logs, `""`, `1`, `2`) + usage(logs, `" spaced"`, `1`, `2`) +
			usage(logs, `"tail\u00a0"`, `1`, `2`) + usage(logs, `42`, `1`, `2`) + usage(logs, `null`, `1`, `2`) +
			event("firewall.token_usage", "firewall", "agent", logs, `{}`) + usage(logs, `"secret-text"`, `1`, `2`) +
			usage(logs, `"hidden"`, `1`, `2`) + usage(audit, `"hidden"`, `"secret-text"`, `2`),
			[]string{"requestId", "usage"}, counts{rows: 9, ungroupable: 7, redactedIDs: 1, groups: 1, duplicate: 1, held: 1}, "projected-fields-only"},
		{"closed-id-policy", usage(logs, `"shared"`, `0`, `0`) + usage(logs, `"second"`, `1`, `2`),
			nil, counts{rows: 2, ungroupable: 2, excludedIDs: 2}, "no-groupable-id"},
		{"closed-usage-policy", usage(logs, `"shared"`, `1`, `2`),
			[]string{"requestId"}, counts{rows: 1, groups: 1, held: 1}, "projected-fields-only"},
		{"no-matching-source", outside, nil, counts{}, "no-observed-protected-usage"},
	}
	// The same original events are graded by verify-session-request-accounting.mjs.
	// Its upstream expected value can differ even when every projected count agrees.
	oracle, err := os.ReadFile("testdata/request-accounting-oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name      string
			Events    []json.RawMessage
			Component struct{ Rows, Groups, Duplicate, Complete, Incomplete, Conflict int }
		}
	}
	if err := json.Unmarshal(oracle, &fixture); err != nil {
		t.Fatal(err)
	}
	cases = slices.Grow(cases, len(fixture.Cases))
	for _, reference := range fixture.Cases {
		var raw strings.Builder
		for _, item := range reference.Events {
			raw.Write(item)
			raw.WriteByte('\n')
		}
		n := reference.Component
		cases = append(cases, scenario{reference.Name, raw.String(), []string{"requestId", "usage"},
			counts{rows: n.Rows, groups: n.Groups, duplicate: n.Duplicate, complete: n.Complete, incomplete: n.Incomplete, conflict: n.Conflict}, "projected-fields-only"})
	}
	c := testConfig(t)
	archive := openTestArchive(t, c, nil)
	projected := make([]Projection, len(cases))
	now := time.Now().UTC()
	for i, tc := range cases {
		if err := decode(policy, &c.Policy); err != nil {
			t.Fatal(err)
		}
		if tc.fields != nil {
			c.Policy.Events["firewall.token_usage"] = tc.fields
		}
		raw := "{\"type\":\"session.format\",\"provenance\":{},\"data\":{\"version\":1}}\n" + tc.raw
		p, err := Project(c.traceConfig(), c.Namespace, "octo/api", "123", now.Format(time.DateOnly), int64(i+1), []byte(raw), now)
		if err != nil {
			t.Fatal(err)
		}
		if err := archive.Admit(t.Context(), p); err != nil {
			t.Fatal(err)
		}
		projected[i] = p
	}
	if err := archive.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	result, err := pinTestArchive(t, archive).Analytical(t.Context(), definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != len(cases) || result.Metadata.Limited || result.Metadata.QueryDigest == "" ||
		result.Metadata.UpstreamCoverage != "unknown" || result.Metadata.TracesWithGaps != len(cases) {
		t.Fatalf("lost exact attempt binding, query digest or unfiltered coverage: rows=%d metadata=%+v", len(result.Rows), result.Metadata)
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, n := projected[i], tc.want
			availability := "observed"
			if n.groups == 0 {
				availability = "unavailable"
			}
			want := map[string]any{
				"Namespace": p.Namespace, "Repository": p.Repository, "RunId": p.RunID, "RunAttempt": i + 1,
				"TraceId": p.ID, "ProjectionId": p.Version, "PolicyDigest": p.PolicyDigest, "EvidenceVersion": p.Events[0].EvidenceVersion,
				"protectedUsageRows": n.rows, "unexpectedTypeRows": n.unexpected, "ungroupableRows": n.ungroupable,
				"excludedIdRows": n.excludedIDs, "redactedIdRows": n.redactedIDs, "projectedIdGroups": n.groups,
				"duplicateRows": n.duplicate, "completeGroups": n.complete, "incompleteGroups": n.incomplete,
				"conflictingGroups": n.conflict, "withheldGroups": n.held, "availability": availability, "reason": tc.reason,
			}
			row := result.Rows[i]
			if len(row) != len(want) {
				t.Fatal("component must return only bound diagnostics, never request keys, token values or a score")
			}
			for field, expected := range want {
				if count, ok := expected.(int); ok {
					number, numeric := row[field].(json.Number)
					value, err := number.Float64()
					if !numeric || err != nil || value != float64(count) {
						t.Errorf("%s: got %v want %d", field, row[field], count)
					}
				} else if row[field] != expected {
					t.Errorf("%s: got %v want %v", field, row[field], expected)
				}
			}
		})
	}
}
