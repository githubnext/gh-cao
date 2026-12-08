package enterprise

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const testNow = 1_789_734_896_000 // 2026-09-18T12:34:56Z

func drain(t *testing.T, options ActivityOptions) (Plan, []Batch) {
	t.Helper()
	activity, err := NewActivity(testNow, options)
	if err != nil {
		t.Fatal(err)
	}
	var batches []Batch
	for {
		batch, err := activity.Next()
		if err != nil {
			t.Fatal(err)
		}
		if batch == nil {
			return activity.Plan(), batches
		}
		batches = append(batches, *batch)
	}
}

func TestDefaultFleetSchedulesEveryRepositoryAndBlockedDomain(t *testing.T) {
	plan, batches := drain(t, ActivityOptions{})
	if plan != (Plan{Repositories: Repositories, Covered: Repositories, Runs: Runs}) {
		t.Fatalf("plan = %+v", plan)
	}
	runs, blocked, repositories := 0, map[string]bool{}, map[string]bool{}
	for _, batch := range batches {
		if batch.Runs > 100 || len(batch.Records) > 100 && batch.Runs == 0 {
			t.Fatalf("oversized batch: %d runs, %d records", batch.Runs, len(batch.Records))
		}
		for _, record := range batch.Records {
			run, ok := record.(map[string]any)["run"].(Run)
			if !ok {
				continue
			}
			runs++
			repositories[run.Repository] = true
			for _, request := range run.FirewallAnalysis.Requests {
				if strings.HasPrefix(request.Host, "unapproved") {
					blocked[request.Host] = true
				}
			}
			for line := range strings.SplitSeq(record.(map[string]any)["session"].(string), "\n") {
				if !json.Valid([]byte(line)) {
					t.Fatalf("invalid session line %q", line)
				}
			}
		}
	}
	if runs != Runs || batches[0].Runs != 100 {
		t.Fatalf("runs = %d, first batch = %d", runs, batches[0].Runs)
	}
	if len(repositories) != Repositories || len(blocked) != len(blockedDomains) {
		t.Fatalf("repositories = %d, blocked = %d", len(repositories), len(blocked))
	}
}

func TestActivityIsDeterministic(t *testing.T) {
	repositories, runs := 20.0, 120.0
	options := ActivityOptions{Repositories: &repositories, Runs: &runs}
	_, first := drain(t, options)
	_, second := drain(t, options)
	left, _ := json.Marshal(first)
	right, _ := json.Marshal(second)
	if string(left) != string(right) {
		t.Fatal("identical inputs produced different activity")
	}
}

func TestInvalidRequestsFailWithJavaScriptErrorTypes(t *testing.T) {
	var rangeError RangeError
	if _, err := Repository(-1); !errors.As(err, &rangeError) {
		t.Fatalf("Repository(-1) error = %v", err)
	}
	var typeError TypeError
	negative, tooMany := -1.0, 1001.0
	for _, options := range []ActivityOptions{{Runs: &negative}, {Repositories: &tooMany}} {
		if _, err := NewActivity(testNow, options); !errors.As(err, &typeError) {
			t.Fatalf("NewActivity(%+v) error = %v", options, err)
		}
	}
}

func TestSessionEncodingMatchesEncodingJSON(t *testing.T) {
	repositories, runs := 30.0, 200.0
	_, batches := drain(t, ActivityOptions{Repositories: &repositories, Runs: &runs})
	for _, batch := range batches {
		for _, record := range batch.Records {
			session, ok := record.(map[string]any)["session"].(string)
			if !ok {
				continue
			}
			for line := range strings.SplitSeq(session, "\n") {
				var value any
				if err := json.Unmarshal([]byte(line), &value); err != nil {
					t.Fatal(err)
				}
				if got, want := string(appendJSON(nil, value)), marshal(value); got != string(want) {
					t.Fatalf("appendJSON = %s, want %s", got, want)
				}
			}
		}
	}
	for _, value := range []any{1e-7, 1e21, -0.5, 123456789.0, "\u2028<&>\x01\"\\é", []string{"a"}, 3, true} {
		if got, want := string(appendJSON(nil, value)), string(marshal(value)); got != want {
			t.Fatalf("appendJSON(%#v) = %s, want %s", value, got, want)
		}
	}
}
