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
