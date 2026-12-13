package livestatus

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/githubwebhook"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
)

const repository = "octo/agents"

func workflowRun(action, status, conclusion string, runID int64, attempt int, updated string) []byte {
	return fmt.Appendf(nil, `{"action":%q,"installation":{"id":7},"repository":{"full_name":%q},
		"workflow_run":{"id":%d,"run_attempt":%d,"name":"Triage","path":".github/workflows/triage.lock.yml",
		"event":"issues","head_branch":"main","status":%q,"conclusion":%q,
		"html_url":"https://github.com/octo/agents/actions/runs/%d","run_started_at":"2026-12-13T10:00:00Z",
		"updated_at":%q}}`, action, repository, runID, attempt, status, conclusion, runID, updated)
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { c.now = c.now.Add(time.Second); return c.now }

func newTracker(t *testing.T, scope ScopeFunc) (*Tracker, *int) {
	t.Helper()
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	services := store.OperationalServices()
	if scope == nil {
		scope = func(_ context.Context, name string) (int64, error) {
			if name == repository {
				return 7, nil
			}
			return 0, nil
		}
	}
	notified := 0
	tick := &clock{now: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)}
	tracker, err := New(Config{State: services.State, Leases: services.Leases, Scope: scope,
		Notify: func() { notified++ }, Now: tick.Now, MaxRuns: 3})
	if err != nil {
		t.Fatal(err)
	}
	return tracker, &notified
}

func deliver(t *testing.T, tracker *Tracker, id, event string, payload []byte) githubwebhook.Outcome {
	t.Helper()
	outcome, err := tracker.HandleGitHubWebhook(t.Context(), githubwebhook.Delivery{Delivery: id, Event: event, Payload: payload})
	if err != nil {
		t.Fatalf("live status failed a delivery: %v", err)
	}
	return outcome
}

func onlyRun(t *testing.T, tracker *Tracker) Run {
	t.Helper()
	view, err := tracker.Snapshot(t.Context())
	if err != nil || len(view.Runs) != 1 {
		t.Fatalf("snapshot = %+v, %v", view, err)
	}
	return view.Runs[0]
}

func TestTrackerOrdersLifecycleDuplicatesAndReruns(t *testing.T) {
	tracker, notified := newTracker(t, nil)
	if got := deliver(t, tracker, "d1", "workflow_run", workflowRun("requested", "queued", "", 9, 1, "2026-12-13T10:00:00Z")); got.Duplicate {
		t.Fatal("first observation reported duplicate")
	}
	deliver(t, tracker, "d2", "workflow_run", workflowRun("in_progress", "in_progress", "", 9, 1, "2026-12-13T10:00:05Z"))
	if run := onlyRun(t, tracker); run.Status != "in_progress" || run.Conclusion != "" || run.Workflow != "Triage" {
		t.Fatalf("in-progress run = %+v", run)
	}
	deliver(t, tracker, "d3", "workflow_run", workflowRun("completed", "completed", "success", 9, 1, "2026-12-13T10:03:00Z"))
	// A delayed in-progress delivery must not regress a completed attempt.
	if got := deliver(t, tracker, "d4", "workflow_run", workflowRun("in_progress", "in_progress", "", 9, 1, "2026-12-13T10:01:00Z")); got.Fields["liveRunStatus"] != "superseded" {
		t.Fatalf("delayed delivery outcome = %+v", got)
	}
	if got := deliver(t, tracker, "d3", "workflow_run", workflowRun("completed", "completed", "success", 9, 1, "2026-12-13T10:03:00Z")); !got.Duplicate {
		t.Fatal("redelivery was not reported as duplicate")
	}
	if run := onlyRun(t, tracker); run.Status != "completed" || run.Conclusion != "success" || run.Attempt != 1 {
		t.Fatalf("completed run = %+v", run)
	}
	// A rerun replaces the earlier attempt even though its status rank is lower,
	// and a late event for the superseded attempt is ignored.
	deliver(t, tracker, "d5", "workflow_run", workflowRun("requested", "queued", "", 9, 2, "2026-12-13T11:00:00Z"))
	deliver(t, tracker, "d6", "workflow_run", workflowRun("completed", "completed", "failure", 9, 1, "2026-12-13T11:00:01Z"))
	if run := onlyRun(t, tracker); run.Attempt != 2 || run.Status != "queued" || run.Conclusion != "" {
		t.Fatalf("rerun = %+v", run)
	}
	if *notified != 4 {
		t.Fatalf("notified %d times, want 4 applied changes", *notified)
	}
}

func TestTrackerIgnoresUnscopedAndNonAgenticDeliveries(t *testing.T) {
	tracker, _ := newTracker(t, nil)
	cases := map[string]struct {
		event   string
		payload []byte
	}{
		"ping":          {"ping", []byte(`{}`)},
		"push":          {"push", []byte(`{"ref":"refs/heads/main"}`)},
		"other action":  {"workflow_run", []byte(`{"action":"queued"}`)},
		"plain yml":     {"workflow_run", []byte(`{"action":"completed","installation":{"id":7},"repository":{"full_name":"octo/agents"},"workflow_run":{"id":1,"run_attempt":1,"path":".github/workflows/ci.yml"}}`)},
		"not enrolled":  {"workflow_run", []byte(`{"action":"completed","installation":{"id":7},"repository":{"full_name":"octo/other"},"workflow_run":{"id":1,"run_attempt":1,"path":".github/workflows/a.lock.yml"}}`)},
		"wrong install": {"workflow_run", []byte(`{"action":"completed","installation":{"id":8},"repository":{"full_name":"octo/agents"},"workflow_run":{"id":1,"run_attempt":1,"path":".github/workflows/a.lock.yml"}}`)},
	}
	for name, test := range cases {
		if got := deliver(t, tracker, name, test.event, test.payload); !got.Duplicate {
			t.Fatalf("%s changed the shared duplicate verdict: %+v", name, got)
		}
	}
	view, err := tracker.Snapshot(t.Context())
	if err != nil || len(view.Runs) != 0 || view.CoverageSince != "" || view.Degraded != "" {
		t.Fatalf("ignored deliveries produced state: %+v, %v", view, err)
	}
}

func TestTrackerDegradesWithoutFailingDelivery(t *testing.T) {
	tracker, _ := newTracker(t, func(context.Context, string) (int64, error) { return 0, errors.New("scope down") })
	if got := deliver(t, tracker, "d1", "workflow_run", workflowRun("completed", "completed", "success", 1, 1, "")); got.Fields["liveRunStatus"] != "degraded" {
		t.Fatalf("outcome = %+v", got)
	}
	if got := deliver(t, tracker, "d2", "workflow_run", []byte(`{`)); got.Fields["liveRunStatus"] != "degraded" {
		t.Fatalf("malformed outcome = %+v", got)
	}
	if view, _ := tracker.Snapshot(t.Context()); view.Degraded == "" || len(view.Runs) != 0 {
		t.Fatalf("degradation was hidden: %+v", view)
	}
}

func TestTrackerBoundsRunsAndMarksStaleRuns(t *testing.T) {
	tracker, _ := newTracker(t, nil)
	for id := int64(1); id <= 5; id++ {
		deliver(t, tracker, fmt.Sprint(id), "workflow_run", workflowRun("in_progress", "in_progress", "", id, 1, ""))
	}
	view, err := tracker.Snapshot(t.Context())
	if err != nil || len(view.Runs) != 3 || view.Runs[0].RunID != 5 || view.Runs[2].RunID != 3 {
		t.Fatalf("bounded snapshot = %+v, %v", view, err)
	}
	observed, _ := time.Parse(observedLayout, view.Runs[0].ObservedAt)
	if view.Stale(view.Runs[0], observed.Add(time.Hour)) || !view.Stale(view.Runs[0], observed.Add(DefaultStaleAfter+time.Second)) {
		t.Fatal("stale threshold was not applied to a non-terminal run")
	}
}
