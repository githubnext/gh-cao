package localprojection

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/model"
)

func TestHydrateProjectsLocalEvidence(t *testing.T) {
	content, err := os.ReadFile("../internal/collectnative/testdata/local-hydrate/unified-session.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		JSONL     string `json:"jsonl"`
		Artifacts []struct {
			Run struct {
				ID      string `json:"githubRunId"`
				Attempt int    `json:"attempt"`
			} `json:"run"`
			Files []File `json:"files"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(content, &fixture); err != nil {
		t.Fatal(err)
	}
	input := Input{JSONL: fixture.JSONL}
	for _, artifact := range fixture.Artifacts {
		input.Artifacts = append(input.Artifacts, Artifact{
			RunID: artifact.Run.ID, Attempt: artifact.Run.Attempt, Files: artifact.Files,
		})
	}
	published := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	collections, err := Hydrate(t.Context(), input, published)
	if err != nil {
		t.Fatal(err)
	}
	for collection, count := range map[string]int{"repositories": 1, "workflows": 1, "runs": 1, "domains": 2, "tools": 3, "skills": 1, "issues": 1, "outputLifecycles": 1} {
		if len(collections[collection]) != count {
			t.Fatalf("%s = %d rows, want %d", collection, len(collections[collection]), count)
		}
	}
	if _, ok := collections["runs"][0]["aicTotal"].(float64); !ok {
		t.Fatalf("run usage was not returned as a JSON number: %T", collections["runs"][0]["aicTotal"])
	}
	var nativeInput collectnative.LocalInput
	if err := json.Unmarshal(content, &nativeInput); err != nil {
		t.Fatal(err)
	}
	native, err := collectnative.HydrateLocal(t.Context(), nativeInput, published,
		collectnative.Limits{Bytes: maxInputBytes, LineBytes: maxInputBytes})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(native)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]map[string]any
	if err := json.Unmarshal(encoded, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(collections, want) {
		t.Fatal("package projection differs from the native canonical output")
	}
	input.Artifacts[0].Attempt++
	if _, err := Hydrate(t.Context(), input, published); err == nil || !strings.Contains(err.Error(), "run attempt") {
		t.Fatalf("mismatched artifact attempt was accepted: %v", err)
	}
}

func TestHydrateRejectsInvalidOrCanceledInput(t *testing.T) {
	for name, input := range map[string]Input{
		"schema":    {JSONL: `{"schema_version":4,"kind":"run","run":{}}`},
		"orphan":    {Artifacts: []Artifact{{RunID: "1"}}},
		"oversized": {JSONL: strings.Repeat("x", maxInputBytes+1)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Hydrate(t.Context(), input, time.Now()); err == nil {
				t.Fatal("invalid selection was accepted")
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Hydrate(ctx, Input{}, time.Now()); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled selection returned %v", err)
	}
}

func TestJSONRowsPreservesValuesAndExactOutputBound(t *testing.T) {
	collections := map[string][]model.Row{
		"runs":  {{"count": json.Number("3"), "nested": map[string]any{"value": 1.5}}},
		"nil":   nil,
		"empty": {},
	}
	encoded, err := json.Marshal(collections)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jsonRows(t.Context(), collections, len(encoded)-1); err == nil {
		t.Fatal("output larger than the encoded byte limit was accepted")
	}
	got, err := jsonRows(t.Context(), collections, len(encoded))
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]map[string]any
	if err := json.Unmarshal(encoded, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON values differ: got %v, want %v", got, want)
	}
}

func TestHydratorMatchesSingleBatchAcrossInterleavedChunks(t *testing.T) {
	published := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	run1 := `{"schema_version":5,"kind":"run","run":{"repository":"octo/api","organization":"octo","run_id":"101","run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-10T01:00:00Z","updated_at":"2026-12-10T01:05:00Z","experiments":{"assignments":{"rollout":"control"}},"graders":{"results":[{"id":"latency","name":"Latency","unit":"ms","value":10,"status":"passed","timestamp":"2026-12-10T01:05:00Z"}]},"evals":[{"id":"quality","answer":"YES","runId":"101","runAttempt":"1","timestamp":"2026-12-10T01:05:00Z"}]}}`
	run2 := `{"schema_version":5,"kind":"run","run":{"repository":"octo/api","organization":"octo","run_id":"102","run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-10T02:00:00Z","updated_at":"2026-12-10T02:05:00Z","experiments":{"assignments":{"rollout":"treatment"}},"graders":{"results":[{"id":"latency","name":"Latency","unit":"s","value":20,"status":"passed","timestamp":"2026-12-10T02:05:00Z"}]},"evals":[{"id":"quality","answer":"NO","runId":"102","runAttempt":"1","timestamp":"2026-12-10T02:05:00Z"}]}}`
	run3 := `{"schema_version":5,"kind":"run","run":{"repository":"octo/api","organization":"octo","run_id":"103","run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-10T03:00:00Z","updated_at":"2026-12-10T03:05:00Z","experiments":{"assignments":{"rollout":"treatment"}},"graders":{"results":[{"id":"latency","name":"Latency","value":30,"status":"passed","timestamp":"2026-12-10T03:05:00Z"}]},"evals":[{"id":"quality","answer":"YES","runId":"103","runAttempt":"1","timestamp":"2026-12-10T03:05:00Z"}]}}`
	item1 := `{"schema_version":5,"kind":"safe_output_item","safe_output":{"run_id":"101","type":"create_issue","status":"success","repo":"octo/api","provider":"github","url":"https://github.com/octo/api/issues/7","number":7,"timestamp":"2026-12-10T01:05:00Z"}}`
	item3 := `{"schema_version":5,"kind":"safe_output_item","safe_output":{"run_id":"103","type":"create_issue","status":"success","repo":"octo/api","provider":"github","url":"https://github.com/octo/api/issues/7","number":7,"timestamp":"2026-12-10T03:05:00Z"}}`

	single, err := Hydrate(t.Context(), Input{JSONL: strings.Join([]string{run1, run2, run3, item1, item3}, "\n") + "\n"}, published)
	if err != nil {
		t.Fatal(err)
	}

	// Split the three runs into separate chunks while preserving repository-wide
	// run order and safe-output payload line references.
	item1Ref := strings.Replace(item1, `"run_id":"101"`, `"run_id":"101","sessionPayloadRef":"gh-aw-logs-shards#L4"`, 1)
	item3Ref := strings.Replace(item3, `"run_id":"103"`, `"run_id":"103","sessionPayloadRef":"gh-aw-logs-shards#L5"`, 1)
	hydrator := NewHydrator(published)
	for _, chunk := range []Input{
		{JSONL: run1 + "\n" + item1Ref + "\n", LineOffset: 0},
		{JSONL: run2 + "\n", LineOffset: 1},
		{JSONL: run3 + "\n" + item3Ref + "\n", LineOffset: 2},
	} {
		if err := hydrator.Add(t.Context(), chunk); err != nil {
			t.Fatal(err)
		}
	}
	chunked, err := hydrator.Finish(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(chunked, single) {
		t.Fatalf("chunked hydration diverged from single-batch hydration:\nchunked=%+v\nsingle=%+v", chunked, single)
	}
	if got := chunked["graders"][0]["unit"]; got != "s" {
		t.Fatalf("expected middle observation unit \"s\" to survive omitted newest unit, got %#v", got)
	}

	dup := NewHydrator(published)
	if err := dup.Add(t.Context(), Input{JSONL: run1 + "\n"}); err != nil {
		t.Fatal(err)
	}
	if err := dup.Add(t.Context(), Input{JSONL: run1 + "\n", LineOffset: 1}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate run across chunks was accepted: %v", err)
	}
	if err := NewHydrator(published).Add(t.Context(), Input{JSONL: run1 + "\n", LineOffset: -1}); err == nil {
		t.Fatal("negative line offset was accepted")
	}
}

func TestHydratorEnforcesCumulativeProjectedMemoryAndRowCaps(t *testing.T) {
	published := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	run1 := `{"schema_version":5,"kind":"run","run":{"repository":"octo/api","organization":"octo","run_id":"101","run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-10T01:00:00Z","updated_at":"2026-12-10T01:05:00Z"}}`
	run2 := `{"schema_version":5,"kind":"run","run":{"repository":"octo/api","organization":"octo","run_id":"102","run_attempt":"1","workflow_path":".github/workflows/check.lock.yml","workflow_name":"Check","status":"completed","conclusion":"success","created_at":"2026-12-10T02:00:00Z","updated_at":"2026-12-10T02:05:00Z"}}`

	baseline := NewHydrator(published)
	if err := baseline.Add(t.Context(), Input{JSONL: run1 + "\n"}); err != nil {
		t.Fatal(err)
	}
	oneRunRows := baseline.projectedRows
	oneRunBytes := baseline.projectedBytes
	if oneRunRows == 0 || oneRunBytes == 0 {
		t.Fatalf("expected non-zero projected accounting after first chunk: rows=%d bytes=%d", oneRunRows, oneRunBytes)
	}

	t.Run("byte-cap-rejects-before-retaining", func(t *testing.T) {
		h := NewHydrator(published)
		h.maxProjectedBytes = oneRunBytes + oneRunBytes/2
		if err := h.Add(t.Context(), Input{JSONL: run1 + "\n", LineOffset: 0}); err != nil {
			t.Fatalf("first chunk within byte cap failed: %v", err)
		}
		err := h.Add(t.Context(), Input{JSONL: run2 + "\n", LineOffset: 1})
		if err == nil || !strings.Contains(err.Error(), "projected rows exceed their bound") {
			t.Fatalf("expected cumulative projected byte cap error, got %v", err)
		}
		if h.runs != 1 || h.projectedRows != oneRunRows || h.projectedBytes != oneRunBytes || h.seenRuns["github:run:octo/api:102"] {
			t.Fatalf("rejected chunk mutated hydrator state: runs=%d rows=%d bytes=%d", h.runs, h.projectedRows, h.projectedBytes)
		}
	})

	t.Run("row-cap-rejects-before-retaining", func(t *testing.T) {
		h := NewHydrator(published)
		h.maxProjectedRows = oneRunRows + 1
		if err := h.Add(t.Context(), Input{JSONL: run1 + "\n", LineOffset: 0}); err != nil {
			t.Fatalf("first chunk within row cap failed: %v", err)
		}
		err := h.Add(t.Context(), Input{JSONL: run2 + "\n", LineOffset: 1})
		if err == nil || !strings.Contains(err.Error(), "projected rows exceed their bound") {
			t.Fatalf("expected cumulative projected row cap error, got %v", err)
		}
		if h.runs != 1 || h.projectedRows != oneRunRows || h.projectedBytes != oneRunBytes || h.seenRuns["github:run:octo/api:102"] {
			t.Fatalf("rejected chunk mutated hydrator state: runs=%d rows=%d bytes=%d", h.runs, h.projectedRows, h.projectedBytes)
		}
	})
}
