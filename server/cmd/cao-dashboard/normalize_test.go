package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNormalizeLocalProjectsCanonicalCollections(t *testing.T) {
	input, err := os.ReadFile("../../internal/collectnative/testdata/local-hydrate/unified-session.json")
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := normalizeLocal(t.Context(), bytes.NewReader(input), &output, time.Now()); err != nil {
		t.Fatal(err)
	}
	var collections map[string][]map[string]any
	if err := json.Unmarshal(output.Bytes(), &collections); err != nil {
		t.Fatal(err)
	}
	for collection, count := range map[string]int{"repositories": 1, "workflows": 1, "runs": 1, "domains": 2, "tools": 3, "skills": 1, "issues": 1, "outputLifecycles": 1} {
		if len(collections[collection]) != count {
			t.Errorf("%s = %d rows, want %d", collection, len(collections[collection]), count)
		}
	}
}

func TestNormalizeLocalRejectsInvalidSelections(t *testing.T) {
	for name, input := range map[string]string{
		"malformed":      "{",
		"schema":         `{"jsonl":"{\"schema_version\":4,\"kind\":\"run\",\"run\":{}}"}`,
		"orphan session": `{"jsonl":"","artifacts":[{"run":{"githubRunId":"1"},"files":[]}]}`,
		"oversized":      strings.Repeat(" ", maxNormalizeInputBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			if err := normalizeLocal(t.Context(), strings.NewReader(input), &bytes.Buffer{}, time.Now()); err == nil {
				t.Fatal("normalizeLocal accepted an invalid selection")
			}
		})
	}
}
