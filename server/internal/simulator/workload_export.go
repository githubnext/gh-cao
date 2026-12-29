package simulator

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"time"
)

const (
	WorkloadSchemaName    = "gh-cao-offline-workload"
	WorkloadSchemaVersion = 1
	WorkloadGeneratorName = "github-history-simulator"
	WorkloadGeneratorVer  = "2"
)

// WorkloadJob is one synthetic runner job in an attempt. Durations and clocks
// are milliseconds and RFC3339 timestamps respectively. Queue and pickup are
// independent of job duration.
type WorkloadJob struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Dependencies  []string `json:"dependencies"`
	DependencyIDs []int64  `json:"dependency_ids"`
	CreatedAt     string   `json:"created_at"`
	StartedAt     string   `json:"started_at"`
	CompletedAt   string   `json:"completed_at"`
	QueueMS       int64    `json:"queue_ms"`
	PickupMS      int64    `json:"pickup_ms"`
	DurationMS    int64    `json:"duration_ms"`
}

// WorkloadUsage describes usage available for an attempt. Missing usage is
// explicit: github_api_calls and ai_credits remain null for a cancelled rerun.
type WorkloadUsage struct {
	Present        bool   `json:"present"`
	MissingReason  string `json:"missing_reason,omitempty"`
	GitHubAPICalls *int   `json:"github_api_calls"`
}

// WorkloadRecord is one synthetic workflow attempt. It contains only offline
// scheduling and modeled usage data, and no prompts or live GitHub identifiers.
type WorkloadRecord struct {
	Schema           string        `json:"schema"`
	SchemaVersion    int           `json:"schema_version"`
	Generator        string        `json:"generator"`
	GeneratorVersion string        `json:"generator_version"`
	Scenario         string        `json:"scenario"`
	ScenarioSeed     int64         `json:"scenario_seed"`
	AsOf             string        `json:"as_of"`
	Repository       string        `json:"repository"`
	RunID            int64         `json:"run_id"`
	Attempt          int           `json:"attempt"`
	AttemptID        int64         `json:"attempt_id"`
	CreatedAt        string        `json:"created_at"`
	RunStartedAt     string        `json:"run_started_at"`
	RunCompletedAt   string        `json:"run_completed_at"`
	Status           string        `json:"status"`
	Conclusion       *string       `json:"conclusion"`
	AgentStartStatus string        `json:"agent_start_status"`
	FailureStage     *string       `json:"failure_stage"`
	RequestCount     *int          `json:"request_count"`
	InferenceTimeMS  *int64        `json:"inference_time_ms"`
	AICredits        *float64      `json:"ai_credits"`
	Usage            WorkloadUsage `json:"usage"`
	Jobs             []WorkloadJob `json:"jobs"`
}

// WorkloadRecords renders the scenario's synthetic history in stable order.
// Repository and run offsets are ascending, and reruns follow their parent
// attempt. The draws are replayed from the existing history generators.
func (s Scenario) WorkloadRecords() ([]WorkloadRecord, error) {
	if s.History == nil {
		return nil, fmt.Errorf("scenario history is required")
	}
	s.defaults()

	records := make([]WorkloadRecord, 0)
	for repository := 0; repository < s.Repositories; repository++ {
		repositoryName := s.historyRepositoryName(repository + 1)
		for offset := 0; offset < s.History.Days*s.History.RunsPerDay; offset++ {
			run := s.HistoricalRun(repository, offset)
			first := run.firstAttempt()
			records = append(records, s.workloadAttempt(repositoryName, first))
			if run.Attempt == 2 {
				records = append(records, s.workloadAttempt(repositoryName, run))
			}
		}
	}
	return records, nil
}

// WriteWorkloadJSONL writes one JSON record per attempt, newline terminated.
func (s Scenario) WriteWorkloadJSONL(out io.Writer) error {
	records, err := s.WorkloadRecords()
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	for _, record := range records {
		if err := encoder.Encode(record); err != nil {
			return err
		}
	}
	return nil
}

// WriteWorkloadJSONL is a package function for callers that prefer a function
// over a Scenario method.
func WriteWorkloadJSONL(s Scenario, out io.Writer) error {
	return s.WriteWorkloadJSONL(out)
}

func (s Scenario) workloadAttempt(repository string, run HistoricalRun) WorkloadRecord {
	s.defaults()
	agentStatus, failureStage := workloadAgentStatus(run, s.Seed)
	requestCount, inferenceMS, aiCredits := workloadSessionCosts(run, s.Seed)
	completed := historyRunUpdatedAt(run, s.Seed)
	conclusion := run.Conclusion

	usage := WorkloadUsage{Present: true, GitHubAPICalls: intPointer(0)}
	// Cancelled reruns upload no usage for the rerun; the first attempt remains
	// independently available.
	if run.Attempt == 2 && run.cancelledBeforeAgent() {
		usage.Present = false
		usage.MissingReason = "cancelled_before_agent"
		usage.GitHubAPICalls = nil
		requestCount = intPointer(0)
		inferenceMS = int64Pointer(0)
		aiCredits = float64Pointer(0)
	} else {
		_, times, err := buildHistorySessionClock("", run, s.Seed, false, false)
		if err == nil {
			timeline := historyGitHubUsageTimeline(run, s.Seed, times)
			calls := 0
			for _, entry := range timeline.entries {
				if entry.row.Source == "response_headers" {
					calls++
				}
			}
			usage.GitHubAPICalls = &calls
		} else {
			usage.Present = false
			usage.MissingReason = "session_not_modeled"
			usage.GitHubAPICalls = nil
		}
	}

	record := WorkloadRecord{
		Schema:           WorkloadSchemaName,
		SchemaVersion:    WorkloadSchemaVersion,
		Generator:        WorkloadGeneratorName,
		GeneratorVersion: WorkloadGeneratorVer,
		Scenario:         s.Name,
		ScenarioSeed:     s.Seed,
		AsOf:             s.History.AsOf,
		Repository:       repository,
		RunID:            run.ID,
		Attempt:          run.Attempt,
		AttemptID:        run.attemptResourceID(),
		CreatedAt:        run.startedAt().UTC().Format(time.RFC3339Nano),
		RunStartedAt:     run.startedAt().UTC().Format(time.RFC3339Nano),
		RunCompletedAt:   completed.UTC().Format(time.RFC3339Nano),
		Status:           run.Status,
		Conclusion:       conclusion,
		AgentStartStatus: agentStatus,
		FailureStage:     failureStage,
		RequestCount:     requestCount,
		InferenceTimeMS:  inferenceMS,
		AICredits:        aiCredits,
		Usage:            usage,
		Jobs:             s.workloadJobs(run),
	}
	return record
}

func workloadAgentStatus(run HistoricalRun, seed int64) (string, *string) {
	if run.cancelledBeforeAgent() {
		stage := "cancelled"
		return "cancelled_before_agent", &stage
	}
	if run.Conclusion == nil {
		return "not_started", nil
	}
	if _, startup := historyStartupFailure(run, seed); startup {
		stage := "setup"
		return "setup_failure", &stage
	}
	if *run.Conclusion == "failure" {
		stage := "agent"
		return "started", &stage
	}
	if *run.Conclusion == "success" {
		return "started", nil
	}
	return "not_started", nil
}

func workloadSessionCosts(run HistoricalRun, seed int64) (*int, *int64, *float64) {
	if run.cancelledBeforeAgent() || run.Conclusion == nil {
		return intPointer(0), int64Pointer(0), float64Pointer(0)
	}
	seed = run.sessionSeed(seed)
	rng := rand.New(rand.NewPCG(uint64(seed), uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation.
	slots := historyShortTurnsMin + rng.IntN(historyShortTurnsSpan)
	if rng.IntN(historyLongSessionEvery) == 0 {
		slots = historyLongTurnsMin + rng.IntN(historyLongTurnsSpan)
	}
	if wall, startup := historyStartupFailure(run, seed); startup {
		_ = wall
		return intPointer(0), int64Pointer(0), float64Pointer(0)
	}
	requests := historyRequestCount(run, seed, slots)
	idle := historySessionIdle(run, seed, requests)
	var workload historyWorkload
	workload.draw(run, seed, rng, slots, requests, true)
	toolMillis := 0
	for _, plan := range workload.turns[:slots] {
		toolMillis += plan.toolDuration
	}
	wall := workload.proxyMillis + toolMillis + idle.startup + idle.wrapup
	if workload.toolCalls > 0 {
		wall += idle.between
	}
	if *run.Conclusion == "failure" {
		wall = historyFitFailedWall(&workload, &idle, requests, toolMillis+idle.startup+idle.wrapup)
	}
	_ = wall
	ai := float64(historySessionAIC(run, seed, workload.proxyMillis)) / historyAICUnits
	return intPointer(requests), int64Pointer(int64(workload.proxyMillis)), float64Pointer(ai)
}

func (s Scenario) workloadJobs(run HistoricalRun) []WorkloadJob {
	jobs := make([]WorkloadJob, 0)
	if run.cancelledBeforeAgent() {
		return jobs
	}

	completed := historyRunUpdatedAt(run, s.Seed).UTC()
	if window, ok := historyAgentJobWindow(run, s.Seed); ok {
		agent := WorkloadJob{
			ID: run.attemptResourceID(), Name: "agent",
			CreatedAt:   window.created.UTC().Format(time.RFC3339Nano),
			StartedAt:   window.started.UTC().Format(time.RFC3339Nano),
			CompletedAt: window.completed.UTC().Format(time.RFC3339Nano),
			PickupMS:    window.started.Sub(window.created).Milliseconds(),
			DurationMS:  window.completed.Sub(window.started).Milliseconds(),
		}
		if chain, ok := historyAttemptChain(run, s.Seed, window); ok {
			chainJobs := make([]WorkloadJob, 0, len(chain)+1)
			inserted := false
			for _, chainJob := range chain {
				if !inserted && !chainJob.created.Before(window.created) {
					chainJobs = append(chainJobs, agent)
					inserted = true
				}
				item := WorkloadJob{
					ID: chainJob.id, Name: chainJob.name,
					CreatedAt:   chainJob.created.UTC().Format(time.RFC3339Nano),
					StartedAt:   chainJob.started.UTC().Format(time.RFC3339Nano),
					CompletedAt: chainJob.completed.UTC().Format(time.RFC3339Nano),
					PickupMS:    chainJob.started.Sub(chainJob.created).Milliseconds(),
					DurationMS:  chainJob.completed.Sub(chainJob.started).Milliseconds(),
				}
				if len(chainJobs) == 0 && !inserted {
					item.QueueMS = max(0, chainJob.created.Sub(run.startedAt()).Milliseconds())
				}
				chainJobs = append(chainJobs, item)
			}
			if !inserted {
				chainJobs = append(chainJobs, agent)
			}
			jobs = workloadDependencies(chainJobs)
			return jobs
		}
		jobs = append(jobs, agent)
	} else {
		at := run.startedAt().UTC()
		jobs = append(jobs, WorkloadJob{
			ID: run.attemptResourceID(), Name: "agent",
			CreatedAt:   at.Format(time.RFC3339Nano),
			StartedAt:   at.Format(time.RFC3339Nano),
			CompletedAt: completed.Format(time.RFC3339Nano),
			DurationMS:  completed.Sub(at).Milliseconds(),
		})
	}
	return workloadDependencies(jobs)
}

func workloadDependencies(jobs []WorkloadJob) []WorkloadJob {
	for i := range jobs {
		jobs[i].Dependencies = make([]string, 0)
		jobs[i].DependencyIDs = make([]int64, 0)
		if i == 0 {
			continue
		}
		switch jobs[i].Name {
		case "detection":
			jobs[i].Dependencies = []string{"agent"}
			jobs[i].DependencyIDs = []int64{jobs[i-1].ID}
		case "safe_outputs":
			jobs[i].Dependencies = []string{"detection"}
			jobs[i].DependencyIDs = []int64{workloadFindJobID(jobs, "detection")}
		case "evals":
			jobs[i].Dependencies = []string{"detection"}
			jobs[i].DependencyIDs = []int64{workloadFindJobID(jobs, "detection")}
		case "push_evals_state":
			jobs[i].Dependencies = []string{"evals"}
			jobs[i].DependencyIDs = []int64{workloadFindJobID(jobs, "evals")}
		case "conclusion":
			jobs[i].Dependencies = []string{"safe_outputs"}
			jobs[i].DependencyIDs = []int64{workloadFindJobID(jobs, "safe_outputs")}
			if push := workloadFindJobID(jobs, "push_evals_state"); push != 0 {
				jobs[i].Dependencies = append(jobs[i].Dependencies, "push_evals_state")
				jobs[i].DependencyIDs = append(jobs[i].DependencyIDs, push)
			}
		case "agent":
			if i > 0 {
				jobs[i].Dependencies = []string{jobs[i-1].Name}
				jobs[i].DependencyIDs = []int64{jobs[i-1].ID}
			}
		default:
			if i > 0 {
				jobs[i].Dependencies = []string{jobs[i-1].Name}
				jobs[i].DependencyIDs = []int64{jobs[i-1].ID}
			}
		}
	}
	return jobs
}

func workloadFindJobID(jobs []WorkloadJob, name string) int64 {
	for _, job := range jobs {
		if job.Name == name {
			return job.ID
		}
	}
	return 0
}

func intPointer(value int) *int             { return &value }
func int64Pointer(value int64) *int64       { return &value }
func float64Pointer(value float64) *float64 { return &value }
