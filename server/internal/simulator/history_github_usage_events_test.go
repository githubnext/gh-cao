package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"
)

type githubUsageUASEvent struct {
	Type       string                     `json:"type"`
	Timestamp  string                     `json:"timestamp"`
	Provenance githubUsageEventProvenance `json:"provenance"`
	Data       githubUsageEventData       `json:"data"`
}

func githubUsageSession(t *testing.T, run HistoricalRun) (events []string, usage []githubUsageUASEvent, files map[string][]byte) {
	t.Helper()
	files, err := historyUsageFiles("simulator/repo-00001", run, 17)
	if err != nil {
		t.Fatal(err)
	}
	for line := range bytes.SplitSeq(bytes.TrimSpace(files["aw_session.jsonl"]), []byte("\n")) {
		var event githubUsageUASEvent
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatalf("invalid event %q: %v", line, err)
		}
		events = append(events, event.Type)
		if event.Type == "github_api.rate_limit" {
			usage = append(usage, event)
		}
	}
	return events, usage, files
}

func githubUsageTestRun(id int64, conclusion string) HistoricalRun {
	run := githubUsageRun(id, conclusion)
	run.CreatedAt = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	return run
}

// Every artifact row has one event with the same payload and its file index;
// the head precedes session.start and the closing cluster follows the result.
func TestHistorySessionMirrorsGitHubUsageRows(t *testing.T) {
	for _, conclusion := range []string{"success", "failure"} {
		run := githubUsageTestRun(77, conclusion)
		events, usage, files := githubUsageSession(t, run)
		rows := githubUsageRows(t, files[historyGitHubUsageMember])
		if len(usage) != len(rows) && len(usage) != len(rows)+1 {
			t.Fatalf("%s: %d events for %d artifact rows", conclusion, len(usage), len(rows))
		}
		for i, row := range rows {
			event := usage[i]
			want := githubUsageEventData{CredentialSource: row.CredentialSource, Limit: row.Limit, Operation: row.Operation, Remaining: row.Remaining,
				Reset: row.Reset, Resource: row.Resource, Source: row.Source, Used: row.Used}
			if event.Data != want || event.Timestamp != row.Timestamp || event.Provenance.Index != i || event.Provenance.Path != historyGitHubUsageMember ||
				event.Provenance.Component != "github_api" || event.Provenance.Phase != "workflow" {
				t.Fatalf("%s: event %d does not mirror row %+v: %+v", conclusion, i, row, event)
			}
			at, _ := time.Parse(time.RFC3339Nano, row.Timestamp)
			if event.Provenance.TimestampMs != at.UnixMilli() {
				t.Fatalf("%s: event %d timestampMs %d, want %d", conclusion, i, event.Provenance.TimestampMs, at.UnixMilli())
			}
		}
		if len(usage) == len(rows)+1 {
			last := usage[len(usage)-1]
			if last.Data.Operation != opJobsAttempt || last.Data.Resource != "core" || last.Data.Source != "response_headers" || last.Provenance.Index != len(rows) {
				t.Fatalf("%s: unexpected closing job listing %+v", conclusion, last)
			}
		}
		var previous time.Time
		for i, stamp := range sessionTimestamps(t, files["aw_session.jsonl"]) {
			if stamp.Before(previous) {
				t.Fatalf("%s: event %d (%s) is out of time order", conclusion, i, events[i])
			}
			previous = stamp
		}
		start, finish := slices.Index(events, "session.start"), slices.Index(events, "session.result")
		first, last := slices.Index(events, "github_api.rate_limit"), -1
		for i, kind := range events {
			if kind == "github_api.rate_limit" {
				last = i
			}
		}
		if first > start || last < finish {
			t.Fatalf("%s: usage events span %d-%d, want before session.start (%d) and after session.result (%d)", conclusion, first, last, start, finish)
		}
	}
}

// A completed run never ends before its own session events, so the later job
// listing is made no later than the run's last update for every conclusion.
func TestHistorySessionEventsDoNotFollowRunCompletion(t *testing.T) {
	for _, conclusion := range []string{"success", "failure", "skipped", "cancelled"} {
		for id := int64(1); id <= 300; id++ {
			run := githubUsageTestRun(id, conclusion)
			_, _, files := githubUsageSession(t, run)
			completion := historyRunUpdatedAt(run, 17)
			for i, stamp := range sessionTimestamps(t, files["aw_session.jsonl"]) {
				if stamp.After(completion) {
					t.Fatalf("%s run %d: session event %d at %s follows the run completion %s", conclusion, id, i, stamp, completion)
				}
			}
		}
	}
}

func TestHistorySessionGitHubUsageDeterministic(t *testing.T) {
	run := githubUsageTestRun(9001, "success")
	_, _, first := githubUsageSession(t, run)
	_, _, again := githubUsageSession(t, run)
	if !bytes.Equal(first["aw_session.jsonl"], again["aw_session.jsonl"]) || !bytes.Equal(first[historyGitHubUsageMember], again[historyGitHubUsageMember]) {
		t.Fatal("usage events are not reproducible for a fixed seed")
	}
	other, err := historyUsageFiles("simulator/repo-00001", run, 18)
	if err != nil || bytes.Equal(first[historyGitHubUsageMember], other[historyGitHubUsageMember]) {
		t.Fatalf("a different seed reproduced the usage timeline (%v)", err)
	}
}

// Fitted to 37 attempts: first call 69.1 s (p50) and 93.8 s (p95) after the
// run start; last snapshot 12.5 s and 17.9 s before the run's last update;
// 42 (p50) and 43 (p95) events per session, 37 at p5.
func TestHistoryGitHubUsageTimelineMatchesFit(t *testing.T) {
	const samples = 3000
	var head, tail, counts, missing []float64
	for id := 1; id <= samples; id++ {
		run := githubUsageTestRun(int64(id), "success")
		_, usage, files := githubUsageSession(t, run)
		rows := githubUsageRows(t, files[historyGitHubUsageMember])
		first, _ := time.Parse(time.RFC3339Nano, rows[0].Timestamp)
		last, _ := time.Parse(time.RFC3339Nano, rows[len(rows)-1].Timestamp)
		_, times, err := buildHistorySession("simulator/repo-00001", run, 17, false)
		if err != nil {
			t.Fatal(err)
		}
		if first.Before(run.CreatedAt) || first.After(times.start) || last.Before(times.end) {
			t.Fatalf("run %d: usage %s..%s is outside the run (session %s..%s)", id, first, last, times.start, times.end)
		}
		head = append(head, first.Sub(run.CreatedAt).Seconds())
		tail = append(tail, historyRunUpdatedAt(run, 17).Sub(last).Seconds())
		counts = append(counts, float64(len(usage)))
		missing = append(missing, float64(len(usage)-len(rows)))
	}
	quantile := func(values []float64, q float64) float64 {
		slices.Sort(values)
		return values[int(q*float64(len(values)-1))]
	}
	for name, check := range map[string]struct {
		values   []float64
		quantile float64
		want     float64
	}{
		"head p50": {head, .5, 69.1}, "head p95": {head, .95, 93.8},
		"tail p50": {tail, .5, 12.5}, "tail p95": {tail, .95, 17.9},
		"events p5": {counts, .05, 37}, "events p50": {counts, .5, 42}, "events p95": {counts, .95, 43},
	} {
		if got := quantile(check.values, check.quantile); got < check.want*.85 || got > check.want*1.15 {
			t.Errorf("%s = %.1f, want %.1f within 15%%", name, got, check.want)
		}
	}
	var withFinal float64
	for _, extra := range missing {
		withFinal += extra
	}
	if share := withFinal / samples; share < .95 || share > .995 {
		t.Errorf("sessions with the later job listing = %.3f, want 44/45", share)
	}
}

func sessionTimestamps(t *testing.T, session []byte) []time.Time {
	t.Helper()
	var stamps []time.Time
	for line := range bytes.SplitSeq(bytes.TrimSpace(session), []byte("\n")) {
		var event struct{ Timestamp time.Time }
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		stamps = append(stamps, event.Timestamp)
	}
	return stamps
}
