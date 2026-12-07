package sessionarchive

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDuckDBObservedCompactionIntegration(t *testing.T) {
	type expected struct {
		Count, FailureRate, Latency   *float64
		SampleSize, LatencySampleSize int
	}
	type scenario struct {
		Name     string
		Events   []json.RawMessage
		Expected expected
	}
	var oracle struct {
		UpstreamRevision string
		Cases            []scenario
	}
	original, err := os.ReadFile("testdata/observed-compaction-oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := decode(original, &oracle); err != nil || oracle.UpstreamRevision != "b96bac1558ac1d844089e5ee613264756e8f06e8" || len(oracle.Cases) == 0 {
		t.Fatal("missing pinned upstream oracle", err)
	}
	c := testConfig(t)
	endFields := []string{"agentId", "conversationId", "compactionId", "status", "durationMs"}
	c.Policy.Events["session.compaction_end"] = endFields
	c.Policy.Events["session.compaction_start"] = []string{"agentId", "conversationId", "compactionId"}
	c.Policy.Events["session.collection_warning"] = []string{"path"}
	c.Policy.Events["context.coverage"] = []string{"compaction"}
	c.Policy.Events["session.collection"] = []string{"sources"}
	archive := openTestArchive(t, c, nil)
	empty := pinTestArchive(t, archive)
	cases := oracle.Cases
	// These are archive qualifications, separate from the upstream oracle.
	end := func(extra string) json.RawMessage {
		return json.RawMessage(`{"type":"session.compaction_end","provenance":{"phase":"agent","component":"agent"},"data":{"agentId":"a","conversationId":"c","compactionId":"r","status":"success"` + extra + `}}`)
	}
	withheld := func(name string, events ...json.RawMessage) {
		cases = append(cases, scenario{Name: name, Events: events})
	}
	withheld("excluded-unknown-duplicate-field", end(`,"extra":"a"`), end(`,"extra":"b"`), oracle.Cases[0].Events[0])
	withheld("unkeyed-end-with-unattributed-omission", end(`,"extra":0`),
		json.RawMessage(`{"type":"session.compaction_end","provenance":{"phase":"agent","component":"agent"},"data":{"agentId":"a","status":"failed"}}`))
	withheld("redacted-identity", end(""), json.RawMessage(`{"type":"session.compaction_end","provenance":{"phase":"agent","component":"agent"},"data":{"agentId":"Bearer private","conversationId":"c","compactionId":"r","status":"success"}}`))
	withheld("decimal-duplicate-equality-unattested", end(`,"durationMs":1.0`), end(`,"durationMs":1`))
	withheld("unpaired-surrogate-projection", end(""), end(`,"durationMs":"\ud800"`))
	// A single observation does not need full-data equality proof. Unrelated
	// omitted data is not evidence that its approved and valid keys were lost.
	one, zero := 1.0, 0.0
	cases = append(cases, scenario{"unique-with-excluded-sibling", []json.RawMessage{end(`,"extra":1`)}, expected{Count: &one, FailureRate: &zero, SampleSize: 1}})
	cases = append(cases, scenario{"invalid-receipts-do-not-poison-survivor", []json.RawMessage{
		end(""), bytes.Replace(end(""), []byte(`"conversationId":"c"`), []byte(`"conversationId":"(tRuNcAtEd)"`), 1),
		bytes.Replace(end(""), []byte(`"compactionId":"r"`), []byte(`"compactionId":"r\u00a0"`), 1),
		bytes.Replace(end(""), []byte(`"agentId":"a"`), []byte(`"agentId":42`), 1),
	}, expected{Count: &one, FailureRate: &zero, SampleSize: 1}})
	withheld("unrelated-warning-conservatively-withheld", end(`,"durationMs":5`), json.RawMessage(`{"type":"session.collection_warning","provenance":{},"data":{"path":"unrelated.txt"}}`))
	// Withholding an observed zero duration does not erase the classified attempt.
	cases = append(cases, scenario{"excluded-duration", []json.RawMessage{end(`,"durationMs":0`)}, expected{Count: &one, FailureRate: &zero, SampleSize: 1}})
	projections := make([]Projection, len(cases))
	now := time.Now().UTC()
	gaps := 0
	for i, tc := range cases {
		if tc.Name == "excluded-duration" {
			c.Policy.Events["session.compaction_end"] = endFields[:len(endFields)-1]
		}
		var raw bytes.Buffer
		for _, event := range tc.Events {
			raw.Write(event)
			raw.WriteByte('\n')
		}
		p, err := Project(c.traceConfig(), c.Namespace, "octo/api", "123", now.Format(time.DateOnly), int64(i+1), raw.Bytes(), now)
		if err != nil {
			t.Fatal(err)
		}
		if err := archive.Admit(t.Context(), p); err != nil {
			t.Fatal(err)
		}
		projections[i] = p
		if len(p.Gaps) > 0 {
			gaps++
		}
	}
	if err := archive.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	snapshot := pinTestArchive(t, archive)
	for _, id := range []string{"compaction-count", "compaction-failure-rate", "compaction-latency"} {
		t.Run(id, func(t *testing.T) {
			// #nosec G304 -- Fixed reviewed definitions; no caller-selected path.
			raw, err := os.ReadFile("testdata/observed-graders/" + id + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var d Definition
			if err := json.Unmarshal(raw, &d); err != nil {
				t.Fatal(err)
			}
			wrapped, err := json.Marshal(map[string]any{"kind": "session-query", "repository": strings.Repeat("o", 39) + "/" + strings.Repeat("r", 100),
				"language-version": "0.2.0", "query": json.RawMessage(raw)})
			if err != nil || len(wrapped) > MaxRequestBytes {
				t.Fatal("definition does not fit the request budget", err)
			}
			plan, err := d.Plan()
			if err != nil || !errors.Is(plan.Require(AnalyticalCapabilities(4096)), ErrQuery) {
				t.Fatal("definition must be local only", err)
			}
			if result, err := empty.Analytical(t.Context(), d); err != nil || len(result.Rows) != 0 {
				t.Fatal("empty pinned generation fabricated observations", err)
			}
			result, err := snapshot.Analytical(t.Context(), d)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Rows) != len(cases) || result.Metadata.Limited || result.Metadata.UpstreamCoverage != "unknown" ||
				result.Metadata.QueryDigest == "" || result.Metadata.TracesWithGaps != gaps {
				t.Fatalf("lost trace scope or coverage: %d rows, %+v", len(result.Rows), result.Metadata)
			}
			for i, tc := range cases {
				p := projections[i]
				v, size, interpretation := tc.Expected.Count, tc.Expected.SampleSize, "lower-bound"
				switch id {
				case "compaction-failure-rate":
					v, interpretation = tc.Expected.FailureRate, "sample-statistic"
				case "compaction-latency":
					v, size = tc.Expected.Latency, tc.Expected.LatencySampleSize
				}
				row := result.Rows[i]
				if _, exists := row["value"]; !exists {
					t.Fatalf("%s: missing nullable value", tc.Name)
				}
				availability := "unavailable"
				if v != nil {
					availability = "observed"
					got, ok := row["value"].(json.Number)
					n, err := got.Float64()
					if !ok || err != nil || n != *v {
						t.Errorf("%s: value=%v want %v", tc.Name, got, *v)
					}
				} else if row["value"] != nil {
					t.Errorf("%s: expected unavailable value, got %v", tc.Name, row["value"])
				}
				want := map[string]any{"Namespace": p.Namespace, "Repository": p.Repository, "RunId": p.RunID, "RunAttempt": json.Number(strconv.Itoa(i + 1)),
					"TraceId": p.ID, "ProjectionId": p.Version, "PolicyDigest": p.PolicyDigest, "EvidenceVersion": p.Events[0].EvidenceVersion,
					"availability": availability, "mode": "observed", "interpretation": interpretation, "value": row["value"]}
				sample, ok := row["sampleSize"].(json.Number)
				n, err := sample.Float64()
				if !ok || err != nil || n != float64(size) {
					t.Errorf("%s: sampleSize=%v want %d", tc.Name, sample, size)
				}
				want["sampleSize"] = sample
				if !reflect.DeepEqual(row, want) {
					t.Errorf("%s: unexpected output fields, binding or availability: %v", tc.Name, row)
				}
			}
		})
	}
}
