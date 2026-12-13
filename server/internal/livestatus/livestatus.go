// Package livestatus keeps an experimental, near-real-time view of agentic
// workflow run status derived only from verified GitHub webhook deliveries.
//
// Live status is deliberately separate from canonical audit evidence: it never
// writes dashboard entities, never enqueues collection, never calls GitHub, and
// never participates in profile equivalence. It records only what deliveries
// said, bounded in size and age, so missing or delayed deliveries remain
// visible as incomplete coverage rather than inferred state.
package livestatus

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/githubwebhook"
	"github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/operational"
)

var liveLog = logger.New("cao:livestatus")

// ListenerName is the webhook service registration name.
const ListenerName = "live-run-status"

const (
	stateKey      = "live-run-status"
	leaseKey      = "live-run-status"
	leaseTTL      = 5 * time.Second
	schemaVersion = 1
	// observedLayout is fixed width so observation times order lexically.
	observedLayout = "2006-01-02T15:04:05.000000Z"
)

// Defaults bound the persisted snapshot independently of traffic.
const (
	DefaultMaxRuns       = 200
	DefaultRetention     = 24 * time.Hour
	DefaultMaxDeliveries = 512
	DefaultStaleAfter    = 6 * time.Hour
)

// ScopeFunc reports the installation currently covering an enrolled
// repository, or zero when it is not enrolled. It must not contact GitHub.
type ScopeFunc func(context.Context, string) (int64, error)

// Run is the latest webhook-observed state of one workflow run.
type Run struct {
	Repository     string `json:"repository"`
	InstallationID int64  `json:"installationId"`
	RunID          int64  `json:"runId"`
	Attempt        int    `json:"attempt"`
	Workflow       string `json:"workflow,omitempty"`
	WorkflowPath   string `json:"workflowPath"`
	Event          string `json:"event,omitempty"`
	HeadBranch     string `json:"headBranch,omitempty"`
	Status         string `json:"status"`
	Conclusion     string `json:"conclusion,omitempty"`
	URL            string `json:"url,omitempty"`
	RunStartedAt   string `json:"runStartedAt,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
	ObservedAt     string `json:"observedAt"`
}

type snapshot struct {
	Version       int      `json:"version"`
	CoverageSince string   `json:"coverageSince,omitempty"`
	Runs          []Run    `json:"runs"`
	Deliveries    []string `json:"deliveries"`
}

// View is a read-only copy of the current live status.
type View struct {
	Runs          []Run
	CoverageSince string
	// Degraded is the last time a delivery could not be applied in this
	// process; empty when every applicable delivery since start was applied.
	Degraded string
	// StaleAfter marks non-terminal runs whose last delivery is older than
	// this as unconfirmed rather than still running.
	StaleAfter time.Duration
}

// Config configures a Tracker.
type Config struct {
	State  operational.StateStore
	Leases operational.LeaseStore
	Scope  ScopeFunc
	// Notify is called after a delivery changes the snapshot.
	Notify        func()
	Now           func() time.Time
	MaxRuns       int
	Retention     time.Duration
	MaxDeliveries int
	StaleAfter    time.Duration
}

// Tracker is the live-status webhook listener and snapshot reader.
type Tracker struct {
	config   Config
	mu       sync.Mutex
	degraded string
}

var _ githubwebhook.Listener = (*Tracker)(nil)

// New validates configuration and returns a Tracker.
func New(config Config) (*Tracker, error) {
	if config.State == nil || config.Leases == nil || config.Scope == nil {
		return nil, errors.New("live run status requires operational state, leases and enrollment scope")
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.MaxRuns <= 0 {
		config.MaxRuns = DefaultMaxRuns
	}
	if config.Retention <= 0 {
		config.Retention = DefaultRetention
	}
	if config.MaxDeliveries <= 0 {
		config.MaxDeliveries = DefaultMaxDeliveries
	}
	if config.StaleAfter <= 0 {
		config.StaleAfter = DefaultStaleAfter
	}
	return &Tracker{config: config}, nil
}

type observation struct {
	run     Run
	applies bool
}

type workflowRunPayload struct {
	Action       string `json:"action"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	WorkflowRun struct {
		ID           int64  `json:"id"`
		Attempt      int    `json:"run_attempt"`
		Name         string `json:"name"`
		Path         string `json:"path"`
		Event        string `json:"event"`
		HeadBranch   string `json:"head_branch"`
		Status       string `json:"status"`
		Conclusion   string `json:"conclusion"`
		HTMLURL      string `json:"html_url"`
		RunStartedAt string `json:"run_started_at"`
		UpdatedAt    string `json:"updated_at"`
	} `json:"workflow_run"`
}

// parse classifies a delivery. Only well-formed workflow_run deliveries for
// agentic lock workflows apply; everything else is ignored without error.
func parse(event string, payload []byte) (observation, error) {
	if strings.TrimSpace(event) != "workflow_run" {
		return observation{}, nil
	}
	var body workflowRunPayload
	if err := json.Unmarshal(payload, &body); err != nil {
		return observation{}, fmt.Errorf("parse workflow_run payload: %w", err)
	}
	switch body.Action {
	case "requested", "in_progress", "completed":
	default:
		return observation{}, nil
	}
	run := body.WorkflowRun
	if !collectnative.IsAgenticWorkflowPath(run.Path) {
		return observation{}, nil
	}
	attempt := run.Attempt
	if attempt == 0 {
		attempt = 1
	}
	identity := collectnative.Identity{Repository: body.Repository.FullName,
		InstallationID: body.Installation.ID, RunID: run.ID, Attempt: attempt}
	if err := identity.Validate(); err != nil {
		return observation{}, fmt.Errorf("workflow_run identity: %w", err)
	}
	status := strings.TrimSpace(run.Status)
	if body.Action == "completed" {
		status = "completed"
	}
	if status == "" {
		status = body.Action
	}
	conclusion := ""
	if status == "completed" {
		conclusion = run.Conclusion
	}
	return observation{applies: true, run: Run{
		Repository: identity.Repository, InstallationID: identity.InstallationID,
		RunID: identity.RunID, Attempt: attempt, Workflow: bounded(run.Name, 256), WorkflowPath: run.Path,
		Event: bounded(run.Event, 64), HeadBranch: bounded(run.HeadBranch, 256), Status: bounded(status, 32),
		Conclusion: bounded(conclusion, 32), URL: githubRunURL(run.HTMLURL), RunStartedAt: timestamp(run.RunStartedAt),
		UpdatedAt: timestamp(run.UpdatedAt),
	}}, nil
}

func bounded(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) > limit {
		return value[:limit]
	}
	return value
}

func timestamp(value string) string {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return ""
	}
	return parsed.UTC().Format(time.RFC3339)
}

func githubRunURL(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 512 || !strings.HasPrefix(value, "https://") || !strings.Contains(value, "/actions/runs/") {
		return ""
	}
	return value
}

func statusRank(status string) int {
	switch status {
	case "completed":
		return 3
	case "in_progress":
		return 2
	default:
		return 1
	}
}

// newer reports whether candidate supersedes current for the same run. A
// rerun attempt supersedes earlier attempts; within an attempt status never
// regresses, and the payload's updated_at breaks ties. Equal observations do
// not replace, so redelivery and duplicates are no-ops.
func newer(candidate, current Run) bool {
	if candidate.Attempt != current.Attempt {
		return candidate.Attempt > current.Attempt
	}
	if rank, existing := statusRank(candidate.Status), statusRank(current.Status); rank != existing {
		return rank > existing
	}
	return candidate.UpdatedAt > current.UpdatedAt
}

// Result labels how one delivery affected the snapshot.
type Result string

const (
	ResultIgnored    Result = "ignored"
	ResultOutOfScope Result = "out-of-scope"
	ResultApplied    Result = "applied"
	ResultSuperseded Result = "superseded"
	ResultDuplicate  Result = "duplicate"
	ResultDegraded   Result = "degraded"
)

// HandleGitHubWebhook applies one verified delivery. It never fails the
// delivery: live status is best-effort and must not change collector
// admission or redelivery behavior. Deliveries it does not newly observe
// report Duplicate so they never alter other listeners' duplicate verdicts.
func (t *Tracker) HandleGitHubWebhook(ctx context.Context, delivery githubwebhook.Delivery) (githubwebhook.Outcome, error) {
	result := t.apply(ctx, delivery)
	outcome := githubwebhook.Outcome{Duplicate: result != ResultApplied && result != ResultSuperseded}
	if result != ResultIgnored {
		outcome.Fields = map[string]any{"liveRunStatus": string(result)}
	}
	return outcome, nil
}

func (t *Tracker) apply(ctx context.Context, delivery githubwebhook.Delivery) Result {
	observed, err := parse(delivery.Event, delivery.Payload)
	if err != nil {
		return t.degrade(ctx, "parse")
	}
	if !observed.applies {
		return ResultIgnored
	}
	installation, err := t.config.Scope(ctx, observed.run.Repository)
	if err != nil {
		return t.degrade(ctx, "scope")
	}
	if installation <= 0 || installation != observed.run.InstallationID {
		return ResultOutOfScope
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	token, err := leaseToken()
	if err != nil || !t.acquire(ctx, token) {
		return t.degradeLocked(ctx, "lease")
	}
	defer func() {
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = t.config.Leases.Unlock(release, leaseKey, token)
	}()
	current, err := t.load(ctx)
	if err != nil {
		return t.degradeLocked(ctx, "state")
	}
	if slices.Contains(current.Deliveries, delivery.Delivery) {
		return ResultDuplicate
	}
	now := t.config.Now().UTC()
	observed.run.ObservedAt = now.Format(observedLayout)
	result := ResultApplied
	index := slices.IndexFunc(current.Runs, func(run Run) bool {
		return run.Repository == observed.run.Repository && run.RunID == observed.run.RunID
	})
	switch {
	case index < 0:
		current.Runs = append(current.Runs, observed.run)
	case newer(observed.run, current.Runs[index]):
		current.Runs[index] = observed.run
	default:
		result = ResultSuperseded
	}
	if current.CoverageSince == "" {
		current.CoverageSince = now.Format(observedLayout)
	}
	current.Deliveries = append(current.Deliveries, delivery.Delivery)
	if excess := len(current.Deliveries) - t.config.MaxDeliveries; excess > 0 {
		current.Deliveries = current.Deliveries[excess:]
	}
	t.prune(&current, now)
	if err := t.save(ctx, current); err != nil {
		return t.degradeLocked(ctx, "state")
	}
	if result == ResultApplied && t.config.Notify != nil {
		t.config.Notify()
	}
	liveLog.PrintfContext(ctx, "live run status %s", result)
	return result
}

func (t *Tracker) acquire(ctx context.Context, token string) bool {
	for attempt := 0; attempt < 20; attempt++ {
		acquired, err := t.config.Leases.TryLock(ctx, leaseKey, token, leaseTTL)
		if err != nil {
			return false
		}
		if acquired {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
	return false
}

func leaseToken() (string, error) {
	var buffer [16]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer[:]), nil
}

func (t *Tracker) degrade(ctx context.Context, reason string) Result {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.degradeLocked(ctx, reason)
}

func (t *Tracker) degradeLocked(ctx context.Context, reason string) Result {
	t.degraded = t.config.Now().UTC().Format(observedLayout)
	liveLog.PrintfContext(ctx, "live run status delivery not applied reason=%s", reason)
	return ResultDegraded
}

func (t *Tracker) prune(current *snapshot, now time.Time) {
	cutoff := now.Add(-t.config.Retention).Format(observedLayout)
	current.Runs = slices.DeleteFunc(current.Runs, func(run Run) bool { return run.ObservedAt < cutoff })
	if len(current.Runs) > t.config.MaxRuns {
		slices.SortStableFunc(current.Runs, func(a, b Run) int { return strings.Compare(b.ObservedAt, a.ObservedAt) })
		current.Runs = current.Runs[:t.config.MaxRuns]
	}
}

func (t *Tracker) load(ctx context.Context) (snapshot, error) {
	content, err := t.config.State.OperationalState(ctx, stateKey)
	if err != nil {
		return snapshot{}, err
	}
	if len(content) == 0 {
		return snapshot{Version: schemaVersion}, nil
	}
	// An unreadable or foreign snapshot restarts coverage rather than
	// presenting state this version cannot interpret.
	return decode(content), nil
}

func decode(content []byte) snapshot {
	var current snapshot
	if json.Unmarshal(content, &current) != nil || current.Version != schemaVersion {
		return snapshot{Version: schemaVersion}
	}
	return current
}

func (t *Tracker) save(ctx context.Context, current snapshot) error {
	current.Version = schemaVersion
	content, err := json.Marshal(current)
	if err != nil {
		return err
	}
	return t.config.State.SetOperationalState(ctx, stateKey, content)
}

// Snapshot returns the current live status, most recently observed first.
func (t *Tracker) Snapshot(ctx context.Context) (View, error) {
	current, err := t.load(ctx)
	if err != nil {
		return View{}, err
	}
	t.mu.Lock()
	degraded := t.degraded
	t.mu.Unlock()
	t.prune(&current, t.config.Now().UTC())
	slices.SortStableFunc(current.Runs, func(a, b Run) int { return strings.Compare(b.ObservedAt, a.ObservedAt) })
	return View{Runs: current.Runs, CoverageSince: current.CoverageSince, Degraded: degraded,
		StaleAfter: t.config.StaleAfter}, nil
}

// Stale reports whether a non-terminal run has gone unconfirmed for longer
// than the configured threshold at now.
func (v View) Stale(run Run, now time.Time) bool {
	if run.Status == "completed" {
		return false
	}
	observed, err := time.Parse(observedLayout, run.ObservedAt)
	return err != nil || now.Sub(observed) > v.StaleAfter
}
