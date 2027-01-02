package simulator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"
)

func historyJobStepsScenario(runs int) Scenario {
	return Scenario{Name: "job-steps", Seed: 42, Repositories: 1,
		History: &History{Days: 1, RunsPerDay: runs, AsOf: "2026-10-01T12:00:00Z"}}
}

func quantileOf(values []float64, p float64) float64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	return sorted[int(p*float64(len(sorted)-1))]
}

func within(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if got < want*(1-tolerance) || got > want*(1+tolerance) {
		t.Errorf("%s = %.1f, want %.1f within %.0f%%", name, got, want, tolerance*100)
	}
}

func TestHistoryAgentJobWindowIsDeterministicAndOrdered(t *testing.T) {
	scenario := historyJobStepsScenario(300)
	scenario.defaults()
	modeled := 0
	for offset := range 300 {
		run := scenario.HistoricalRun(0, offset)
		first, ok := historyAgentJobWindow(run, scenario.Seed)
		second, again := historyAgentJobWindow(run, scenario.Seed)
		if ok != again || fmt.Sprint(first) != fmt.Sprint(second) {
			t.Fatalf("run %d: job window is not reproducible", run.ID)
		}
		if !ok {
			_, times, _ := buildHistorySession("", run, scenario.Seed, false)
			if run.Conclusion != nil && *run.Conclusion == "success" && times.start.Sub(run.startedAt()) >= historyJobMinSetup {
				t.Errorf("run %d: successful attempt with room for setup lacks a modeled inventory", run.ID)
			}
			continue
		}
		modeled++
		_, times, _ := buildHistorySession("", run, scenario.Seed, false)
		last := time.Time{}
		agents := 0
		for i, step := range first.steps {
			if step.ended.Before(step.started) || step.started.Before(last) {
				t.Fatalf("run %d: step %d (%s) is out of order", run.ID, i, step.name)
			}
			last = step.ended
			if step.name == historyAgentExecuteStep {
				agents++
				if !step.started.Equal(times.start.Add(-first.startupLag)) || !step.ended.Equal(times.end) {
					t.Fatalf("run %d: agent step must carry the session window and its startup", run.ID)
				}
				if first.startupLag < 0 || first.startupLag > 43*time.Second {
					t.Fatalf("run %d: startup lag %s is outside the observed range", run.ID, first.startupLag)
				}
			}
		}
		if agents != 1 || first.created.Before(run.startedAt()) || first.created.After(first.started) ||
			first.started.After(first.steps[0].started) || first.completed.Before(last) || first.completed.After(times.completion) {
			t.Fatalf("run %d: invalid job envelope %+v", run.ID, first)
		}
		if n := len(first.steps); n != 61 && n != 63 {
			t.Fatalf("run %d: %d steps, want one of the two observed shapes", run.ID, n)
		}
	}
	if modeled < 100 {
		t.Fatalf("only %d of 300 runs have a step inventory", modeled)
	}
}

// Fitted from 43 completed Copilot agent jobs: pre-agent steps p50/p95 78/96 s,
// post-agent steps 11/14 s, job queue 6/18 s, last step to completion 3/6 s,
// and 22 of 43 jobs with the shorter inventory.
func TestHistoryAgentJobWindowMatchesFittedQuantiles(t *testing.T) {
	const runs = 6000
	scenario := historyJobStepsScenario(runs)
	scenario.defaults()
	var pre, post, queue, tail []float64
	short, total := 0, 0
	for offset := range runs {
		window, ok := historyAgentJobWindow(scenario.HistoricalRun(0, offset), scenario.Seed)
		if !ok {
			continue
		}
		total++
		agent := slices.IndexFunc(window.steps, func(s historyJobStepClock) bool { return s.name == historyAgentExecuteStep })
		last := window.steps[len(window.steps)-1]
		pre = append(pre, window.steps[agent].started.Sub(window.steps[0].started).Seconds())
		post = append(post, last.ended.Sub(window.steps[agent].ended).Seconds())
		queue = append(queue, window.started.Sub(window.created).Seconds())
		tail = append(tail, window.completed.Sub(last.ended).Seconds())
		if len(window.steps) == 61 {
			short++
		}
	}
	if total < 2500 {
		t.Fatalf("only %d modeled attempts", total)
	}
	within(t, "pre p50", quantileOf(pre, 0.5), 78, 0.15)
	within(t, "pre p95", quantileOf(pre, 0.95), 96, 0.15)
	within(t, "post p50", quantileOf(post, 0.5), 11, 0.15)
	within(t, "post p95", quantileOf(post, 0.95), 14, 0.20)
	within(t, "queue p50", quantileOf(queue, 0.5), 6, 0.15)
	within(t, "tail p50", quantileOf(tail, 0.5), 3, 0.20)
	within(t, "short share", float64(short)/float64(total), 22.0/43, 0.10)
	t.Logf("n=%d pre p50/p95=%.1f/%.1f post=%.1f/%.1f queue p50=%.1f tail p50=%.1f", total,
		quantileOf(pre, 0.5), quantileOf(pre, 0.95), quantileOf(post, 0.5), quantileOf(post, 0.95), quantileOf(queue, 0.5), quantileOf(tail, 0.5))
}

type historyStepJob struct {
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
	Steps       []struct {
		Name, Status string
		Conclusion   string
		Number       int
		StartedAt    time.Time `json:"started_at"`
		CompletedAt  time.Time `json:"completed_at"`
	} `json:"steps"`
}

func TestHistoryAttemptJobsServeStepInventory(t *testing.T) {
	scenario := historyJobStepsScenario(40)
	api := newHistoryJobsAPI(t, scenario)
	scenario.defaults()
	var sawSuccess, sawFailure bool
	for offset := range 40 {
		run := scenario.HistoricalRun(0, offset)
		path := fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/1/jobs", repositoryName(0), run.ID)
		response := requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+path, "", http.StatusOK)
		var page struct {
			Jobs []historyStepJob `json:"jobs"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || len(page.Jobs) == 0 {
			t.Fatalf("invalid job page: %v", err)
		}
		agent := slices.IndexFunc(page.Jobs, func(job historyStepJob) bool { return job.Name == "agent" })
		if agent < 0 {
			t.Fatalf("run %d: no agent job", run.ID)
		}
		job := page.Jobs[agent]
		if _, modeled := historyAgentJobWindow(run, scenario.Seed); modeled {
			sawSuccess = true
			if len(job.Steps) < 61 || job.Steps[0].Name != "Set up job" || job.Steps[len(job.Steps)-1].Name != "Complete job" {
				t.Fatalf("run %d: invalid step inventory: %+v", run.ID, job.Steps)
			}
			if job.Steps[len(job.Steps)-1].Number != 2*(len(job.Steps)-historyJobPostSteps)-3+historyJobPostSteps-1 ||
				job.Steps[0].StartedAt.Before(job.StartedAt) || job.Steps[len(job.Steps)-1].CompletedAt.After(job.CompletedAt) ||
				job.StartedAt.Sub(job.CreatedAt) < 0 || job.StartedAt.Nanosecond() != 0 {
				t.Fatalf("run %d: step clocks must lie inside the job at whole seconds: %+v", run.ID, job)
			}
		} else {
			sawFailure = true
			if job.Steps != nil {
				t.Fatalf("run %d: unmodeled attempts must not invent steps", run.ID)
			}
		}
	}
	if !sawSuccess || !sawFailure {
		t.Fatalf("scenario lacks both outcomes: success=%t other=%t", sawSuccess, sawFailure)
	}
}

// Fitted from 30 successful agent attempts (see historyJobStartupLagMs): the
// execution step starts 28 s (p50) and 41.5 s (p95) before the session does.
func TestHistoryAgentJobStartupLagMatchesFittedQuantiles(t *testing.T) {
	const runs = 8000
	scenario := historyJobStepsScenario(runs)
	scenario.defaults()
	var lags []float64
	for offset := range runs {
		run := scenario.HistoricalRun(0, offset)
		window, ok := historyAgentJobWindow(run, scenario.Seed)
		if !ok {
			continue
		}
		again, _ := historyAgentJobWindow(run, scenario.Seed)
		if again.startupLag != window.startupLag {
			t.Fatalf("run %d: startup lag is not reproducible", run.ID)
		}
		lags = append(lags, window.startupLag.Seconds())
	}
	if len(lags) < 3000 {
		t.Fatalf("only %d modeled attempts", len(lags))
	}
	// Runs with little slack before the session shorten the lag, which only
	// thins the lower tail; the bulk follows the fitted table.
	within(t, "startup lag p50", quantileOf(lags, 0.5), 28.0, 0.15)
	within(t, "startup lag p95", quantileOf(lags, 0.95), 41.5, 0.15)
	within(t, "startup lag p5", quantileOf(lags, 0.05), 24.3, 0.15)
	t.Logf("n=%d startup lag p5/p25/p50/p75/p95=%.1f/%.1f/%.1f/%.1f/%.1f", len(lags),
		quantileOf(lags, 0.05), quantileOf(lags, 0.25), quantileOf(lags, 0.5), quantileOf(lags, 0.75), quantileOf(lags, 0.95))
}
