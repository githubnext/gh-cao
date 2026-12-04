package valueprocedure

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

type fakeHistory map[string]string

func (h fakeHistory) FirstParentBefore(_ context.Context, _ string, at time.Time) (string, error) {
	return h[formatInstant(at)], nil
}

type countingEvaluator struct {
	Evaluator
	calls int
}

func (e *countingEvaluator) Measure(_ context.Context, _ Source, sha string) (Snapshot, error) {
	e.calls++
	if sha == "dead" {
		return Snapshot{SHA: sha}, nil
	}
	value := float64(len(sha))
	return Snapshot{SHA: sha, Value: &value}, nil
}

func TestBackfillReusesReadingsAndRespectsBudget(t *testing.T) {
	inner, err := New(Definition{Version: 1, ID: "m", Name: "n", Unit: "fields", Direction: "higher_is_better", Evaluator: SchemaCoverageEvaluator,
		Config: json.RawMessage(`{"schema":"s.json","examples":["e"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 21)
	history := fakeHistory{
		formatInstant(start.AddDate(0, 0, 7)):  "aa",
		formatInstant(start.AddDate(0, 0, 14)): "aa",
		formatInstant(end):                     "dead",
	}
	evaluator := &countingEvaluator{Evaluator: inner}
	weekly, complete, err := Backfill(context.Background(), nil, history, evaluator, "tip", start, end, nil, 1)
	if err != nil || complete || len(weekly) != 2 || evaluator.calls != 1 {
		t.Fatalf("first run = %+v complete=%v calls=%d err=%v", weekly, complete, evaluator.calls, err)
	}
	weekly, complete, err = Backfill(context.Background(), nil, history, evaluator, "tip", start, end, weekly, 1)
	if err != nil || !complete || len(weekly) != 3 || evaluator.calls != 2 || weekly[2].Value != nil {
		t.Fatalf("second run = %+v complete=%v calls=%d err=%v", weekly, complete, evaluator.calls, err)
	}
}
