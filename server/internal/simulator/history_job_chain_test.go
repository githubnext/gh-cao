package simulator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

type historyChainSample struct {
	jobs   []historyChainJob
	window historyJobWindow
	run    HistoricalRun
	times  historySessionTiming
}

func historyChainSamples(t *testing.T, scenario Scenario, runs int) (samples []historyChainSample, successes int) {
	t.Helper()
	scenario.defaults()
	for offset := range runs {
		run := scenario.HistoricalRun(0, offset)
		window, ok := historyAgentJobWindow(run, scenario.Seed)
		if !ok {
			continue
		}
		successes++
		jobs, ok := historyAttemptChain(run, scenario.Seed, window)
		if !ok {
			continue
		}
		_, times, _ := buildHistorySession("", run, scenario.Seed, false)
		samples = append(samples, historyChainSample{jobs: jobs, window: window, run: run, times: times})
	}
	return samples, successes
}

func (s historyChainSample) job(slot int) (historyChainJob, bool) {
	i := slices.IndexFunc(s.jobs, func(job historyChainJob) bool { return job.slot == slot })
	if i < 0 {
		return historyChainJob{}, false
	}
	return s.jobs[i], true
}

func TestHistoryAttemptChainIsDeterministicAndOrdered(t *testing.T) {
	scenario := historyJobStepsScenario(400)
	first, _ := historyChainSamples(t, scenario, 400)
	second, _ := historyChainSamples(t, scenario, 400)
	if len(first) < 100 || len(first) != len(second) {
		t.Fatalf("job chain is not reproducible or too rare (%d)", len(first))
	}
	for i := range first {
		if fmt.Sprint(first[i].jobs) != fmt.Sprint(second[i].jobs) {
			t.Fatalf("run %d: job chain is not reproducible", first[i].run.ID)
		}
	}
	ids := map[int64]bool{}
	for _, sample := range first {
		order := map[int]historyChainJob{}
		for _, job := range sample.jobs {
			order[job.slot] = job
			if job.created.After(job.started) || job.started.After(job.completed) || ids[job.id] || job.id == sample.run.attemptResourceID() {
				t.Fatalf("run %d: invalid or reused job %+v", sample.run.ID, job)
			}
			ids[job.id] = true
		}
		pre, activation, detection := order[historyChainPre], order[historyChainActivation], order[historyChainDetection]
		safe, conclusion := order[historyChainSafeOutputs], order[historyChainConclusion]
		if pre.created.Before(sample.run.startedAt()) || activation.created.Before(pre.completed) ||
			sample.window.created.Before(activation.completed) || detection.created.Before(sample.window.completed) ||
			safe.created.Before(detection.completed) || conclusion.created.Before(safe.completed) ||
			conclusion.completed.After(sample.times.completion) {
			t.Fatalf("run %d: chain violates job dependencies", sample.run.ID)
		}
		if prefilter, ok := order[historyChainPrefilter]; ok && (prefilter.created.Before(activation.completed) || sample.window.created.Before(prefilter.completed)) {
			t.Fatalf("run %d: prefilter must sit between activation and agent", sample.run.ID)
		}
		if evals, ok := order[historyChainEvals]; ok {
			push := order[historyChainPush]
			if !evals.created.Equal(safe.created) || push.created.Before(evals.completed) || conclusion.created.Before(push.completed) {
				t.Fatalf("run %d: evals branch is not parallel to safe_outputs", sample.run.ID)
			}
		} else if len(sample.jobs) != 5 {
			t.Fatalf("run %d: base chain has %d jobs", sample.run.ID, len(sample.jobs))
		}
		if !slices.IsSortedFunc(sample.jobs, func(a, b historyChainJob) int { return a.created.Compare(b.created) }) {
			t.Fatalf("run %d: jobs are not in creation order", sample.run.ID)
		}
	}
}

// Fitted from 81 completed gh-aw attempts (see history_job_chain.go). After
// scaling to the run windows, job durations keep the fitted medians.
func TestHistoryAttemptChainMatchesFittedQuantiles(t *testing.T) {
	const runs = 8000
	samples, successes := historyChainSamples(t, historyJobStepsScenario(runs), runs)
	if len(samples) < 2000 || float64(len(samples)) < 0.93*float64(successes) {
		t.Fatalf("only %d of %d modeled attempts carry a chain", len(samples), successes)
	}
	durations := map[int][]float64{}
	pre := make([]float64, 0, len(samples))
	post := make([]float64, 0, len(samples))
	var base, evals, prefilter float64
	for _, sample := range samples {
		for _, job := range sample.jobs {
			seconds := job.completed.Sub(job.started).Seconds()
			durations[job.slot] = append(durations[job.slot], seconds)
		}
		agent := sample.window
		first := sample.jobs[0]
		pre = append(pre, agent.created.Sub(first.created).Seconds())
		post = append(post, sample.times.completion.Sub(agent.completed).Seconds())
		switch len(sample.jobs) {
		case 5:
			base++
		case 7:
			evals++
		case 8:
			prefilter++
		}
	}
	total := float64(len(samples))
	within(t, "base share", base/total, 28.0/81, 0.30)
	within(t, "evals share", evals/total, 35.0/81, 0.30)
	within(t, "prefilter share", prefilter/total, 18.0/81, 0.30)
	// The run windows were fitted earlier and stay authoritative: the chain is
	// scaled to span them, which stretches the activation-side jobs (the window
	// is about 20 s longer than the pooled chain at the median). Keep the
	// stretch bounded.
	for _, want := range []struct {
		slot     int
		p50, p95 float64
	}{
		{historyChainPre, 22.2, 39.4},
		{historyChainActivation, 70.4, 110.3},
		{historyChainDetection, 99, 116.6},
		{historyChainConclusion, 39.4, 60.1},
		{historyChainPush, 36.8, 51.1},
	} {
		got := durations[want.slot]
		within(t, historyChainNames[want.slot]+" p50", quantileOf(got, 0.5), want.p50, 0.40)
		within(t, historyChainNames[want.slot]+" p95", quantileOf(got, 0.95), want.p95, 0.40)
	}
	// The post-agent window is that of the existing model. The pre-agent window
	// ends 28 s earlier than before because the execution step begins that long
	// before the session.
	within(t, "pre-agent p50", quantileOf(pre, 0.5), 114, 0.10)
	within(t, "post-agent p50", quantileOf(post, 0.5), 220, 0.10)
	t.Logf("shares base/evals/prefilter=%.3f/%.3f/%.3f", base/total, evals/total, prefilter/total)
	t.Logf("n=%d pre-agent p50/p95=%.0f/%.0f post-agent p50/p95=%.0f/%.0f", len(samples),
		quantileOf(pre, 0.5), quantileOf(pre, 0.95), quantileOf(post, 0.5), quantileOf(post, 0.95))
	for slot := range historyChainSlots {
		if got := durations[slot]; len(got) > 0 {
			t.Logf("%-17s n=%4d p5/p50/p95=%.1f/%.1f/%.1f", historyChainNames[slot], len(got), quantileOf(got, 0.05), quantileOf(got, 0.5), quantileOf(got, 0.95))
		}
	}
}

func TestHistoryAttemptJobsServeChain(t *testing.T) {
	scenario := historyJobStepsScenario(60)
	api := newHistoryJobsAPI(t, scenario)
	scenario.defaults()
	repository := repositoryName(0)
	chains, agentOnly := 0, 0
	for offset := range 60 {
		run := scenario.HistoricalRun(0, offset)
		path := fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/1/jobs", repository, run.ID)
		response := requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+path, "", http.StatusOK)
		var page historyJobResponse
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || page.Total != len(page.Jobs) {
			t.Fatalf("invalid job page: %v", err)
		}
		window, modeled := historyAgentJobWindow(run, scenario.Seed)
		chain, hasChain := []historyChainJob(nil), false
		if modeled {
			chain, hasChain = historyAttemptChain(run, scenario.Seed, window)
		}
		if !hasChain {
			agentOnly++
			if len(page.Jobs) != 1 || page.Jobs[0].Name != "agent" {
				t.Fatalf("run %d: unmodeled attempt must list only the agent job: %+v", run.ID, page.Jobs)
			}
			continue
		}
		chains++
		if len(page.Jobs) != len(chain)+1 || !slices.ContainsFunc(page.Jobs, func(job historyJobEntry) bool { return job.Name == "agent" }) {
			t.Fatalf("run %d: listed %d jobs for a %d-job chain", run.ID, len(page.Jobs), len(chain)+1)
		}
		for _, job := range page.Jobs {
			if job.RunID != run.ID || job.Status != "completed" || job.Conclusion == nil || *job.Conclusion != "success" {
				t.Fatalf("run %d: invalid job %+v", run.ID, job)
			}
			log := requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+historyJobLogPath(repository, job.ID), "", http.StatusOK)
			if job.Name != "agent" && !strings.Contains(log.Body.String(), "Job "+job.Name+" started.") {
				t.Fatalf("run %d: %s log does not name its job: %q", run.ID, job.Name, log.Body)
			}
		}
		// Slots that the attempt does not contain have no log.
		missing := historyChainID(run, historyChainSlots)
		requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+historyJobLogPath(repository, missing), "", http.StatusNotFound)
		detached := historyChainID(run, historyChainPrefilter)
		if _, ok := (historyChainSample{jobs: chain}).job(historyChainPrefilter); !ok {
			requestHistoryJobs(t, api, http.MethodGet, "/api/v3"+historyJobLogPath(repository, detached), "", http.StatusNotFound)
		}
	}
	if chains < 10 || agentOnly == 0 {
		t.Fatalf("scenario lacks chains (%d) or agent-only attempts (%d)", chains, agentOnly)
	}
}

// The unscaled draws reproduce the pooled fitted quantile tables, including the
// shape-dependent safe_outputs duration.
func TestHistoryChainDrawMatchesFittedTables(t *testing.T) {
	scenario := historyJobStepsScenario(6000)
	scenario.defaults()
	durations := map[int][]float64{}
	pickups := map[int][]float64{}
	for offset := range 6000 {
		run := scenario.HistoricalRun(0, offset)
		draw := historyDrawChain(run, scenario.Seed, 143*time.Second, 220*time.Second)
		if again := historyDrawChain(run, scenario.Seed, 143*time.Second, 220*time.Second); draw != again {
			t.Fatalf("run %d: draw is not reproducible", run.ID)
		}
		for slot := range historyChainSlots {
			if draw.present[slot] {
				durations[slot] = append(durations[slot], draw.duration[slot].Seconds())
				pickups[slot] = append(pickups[slot], draw.pickup[slot].Seconds())
			}
		}
	}
	for slot, name := range historyChainNames {
		table := historyChainDuration[slot]
		within(t, name+" duration p50", quantileOf(durations[slot], 0.5), float64(table[3])/1000, 0.08)
		within(t, name+" duration p95", quantileOf(durations[slot], 0.95), float64(table[5])/1000, 0.10)
		pickup := historyChainPickup[slot]
		within(t, name+" pickup p50", quantileOf(pickups[slot], 0.5), float64(pickup[3])/1000, 0.30)
	}
}
