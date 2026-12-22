package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/workqueue"
)

const dashboardRetainedRunBudget = 10000

var dashboardRunID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

type dashboardWorkflow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	State string `json:"state"`
}

type dashboardRepositoryEvidence struct {
	Repository string
	Queue      *workqueue.Activity
	Workflows  []dashboardWorkflow
	// AgenticWorkflows holds lowercase workflow IDs reported by `gh aw list`.
	AgenticWorkflows map[string]bool
	// Campaigns are declared by the local checkout of this repository only.
	Campaigns         []dashboardCampaign
	Runs              []map[string]any
	Enriched          map[string]map[string]any
	Directory         string
	ReadOnlyDirectory string
	SafeOutputs       []map[string]any
	GithubID          string
}

type dashboardLogRequest struct {
	Repository, Directory, Cache, StartDate string
	EndDate                                 string
	Count                                   int
	ManagedCache                            bool
	WorkflowIDs                             []string
	WorkflowPaths                           map[string]string
	WorkflowCounts                          map[string]int
	BeforeRunID, AfterRunID                 int64
	MaxAPIUsed                              int
	Deadline                                time.Time
	CheckQuota                              func(context.Context, int) error
	Limited                                 *bool
	OnRuns                                  func(context.Context, []map[string]any) error
	OnRunReceived                           func(context.Context, map[string]any) error
}

type dashboardLogsCollector func(context.Context, dashboardLogRequest) error

func collectDashboard(ctx context.Context, repositories []string, cache string, options dashboardOptions, gh ghExecutor, logs dashboardLogsCollector) (metadata map[string]any, err error) {
	if err := prepareDashboardCache(cache); err != nil {
		return nil, err
	}
	lock := filepath.Join(cache, "collection.lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		return nil, errors.New("dashboard collection is already locked; if its owner crashed, remove the empty collection.lock directory before retrying")
	}
	defer func() { _ = os.Remove(lock) }()
	if _, err := os.Stat(filepath.Join(cache, "inventory-sources.json")); err == nil {
		if _, err := readDashboardStatus(ctx, cache, repositories); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	now := time.Now().UTC()
	state, err := readDashboardIngestion(ctx, cache)
	if err != nil {
		return nil, err
	}
	progress := newDashboardProgress(cache, now)
	if err := progress.publish("discovering", ""); err != nil {
		return nil, err
	}
	defer func() {
		phase := "waiting"
		if state.Status == "paused" {
			phase = "paused"
		}
		if err != nil {
			phase = "failed"
			if errors.Is(err, errDashboardQuota) {
				phase = "paused"
			}
		}
		err = errors.Join(err, progress.publish(phase, progress.value.Repository))
	}()
	options.progress = progress
	if state.TargetHours != 0 && state.TargetHours != options.window.Hours()*float64(len(repositories)) {
		state.Cursors = map[string]dashboardHistoryCursor{}
		state.NextRepo = 0
	}
	previous := maps.Clone(state.Cursors)
	previousRepo := state.NextRepo
	passStarted := false
	state.Status, state.Message = "collecting", "Discovering retained history and collecting available artifacts; coverage remains partial."
	state.NextAt = ""
	state.summarize(repositories, now.Add(-options.window), now, options.window)
	if _, statErr := os.Stat(filepath.Join(cache, "inventory-sources.json")); errors.Is(statErr, os.ErrNotExist) {
		metadata = dashboardObservationMetadata(repositories, options, now, nil)
		metadata["coverage"] = "Initial collection pending; upstream evidence is not yet available."
		if err := publishDashboardSnapshot(ctx, cache, map[string][]map[string]any{"transactions": {metadata}}); err != nil {
			return nil, err
		}
	}
	defer func() {
		if err != nil {
			state.Cursors, state.NextRepo = maps.Clone(previous), previousRepo
			state.Status, state.Message = "failed", dashboardPauseMessage(err)
			if errors.Is(err, errDashboardQuota) {
				state.Status = "paused"
				state.NextAt = time.Now().UTC().Add(dashboardNextRefresh(state, options.refresh, time.Now())).Format(time.RFC3339)
				if state.Remaining != nil && *state.Remaining <= state.Reserve {
					state.NextAt = state.ResetAt
				}
			} else if passStarted && ctx.Err() == nil && len(repositories) > 1 {
				// Retry this repository on the next rotation without losing its history
				// checkpoint or blocking the remaining repositories behind it.
				state.NextRepo = (previousRepo%len(repositories) + 1) % len(repositories)
			}
		}
		nowDefer := time.Now().UTC()
		summarizeDashboardIngestion(&state, cache, repositories, nowDefer.Add(-options.window), nowDefer, options.window)
		if err != nil {
			state.Cursors = previous
		}
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		writeErr := writeDashboardIngestion(writeCtx, cache, state)
		if errors.Is(err, errDashboardQuota) && writeErr == nil {
			metadata, err = readDashboardStatus(writeCtx, cache, repositories)
		} else {
			err = errors.Join(err, writeErr)
		}
	}()
	budget, err := newDashboardAcquisition(ctx, gh, &state)
	if err != nil {
		return nil, err
	}
	passStarted = true
	metadata, err = collectDashboardPass(ctx, repositories, cache, options, budget, logs, &state, now)
	return metadata, err
}

func collectDashboardPass(ctx context.Context, repositories []string, cache string, options dashboardOptions, budget *dashboardAcquisition, logs dashboardLogsCollector, state *dashboardIngestion, now time.Time) (map[string]any, error) {
	gh := budget.exec
	cutoff := now.Add(-options.window)
	evidence := make([]dashboardRepositoryEvidence, 0, 1)
	repositoryIndex := state.NextRepo % len(repositories)
	for _, repository := range repositories[repositoryIndex : repositoryIndex+1] {
		state.Repository = repository
		if err := options.progress.publish("discovering", repository); err != nil {
			return nil, err
		}
		if err := writeDashboardIngestion(ctx, cache, *state); err != nil {
			return nil, err
		}
		if options.onCollecting != nil {
			options.onCollecting()
		}
		target := "github.com/" + repository
		identity, _, err := gh(ctx, "repo", "view", target, "--json", "nameWithOwner,url,id")
		if err != nil {
			if errors.Is(err, errDashboardQuota) {
				return nil, err
			}
			return nil, fmt.Errorf("cannot access %s; check 'gh auth status --hostname github.com', repository access, and API quota; previous snapshot preserved", repository)
		}
		var resolved struct {
			Name string `json:"nameWithOwner"`
			URL  string `json:"url"`
			ID   string `json:"id"`
		}
		if json.Unmarshal([]byte(identity), &resolved) != nil || !strings.EqualFold(resolved.Name, repository) ||
			!strings.EqualFold(resolved.URL, "https://github.com/"+repository) || resolved.ID == "" {
			return nil, errors.New("repository lookup did not resolve the exact requested github.com repository")
		}
		var activitySnapshot *workqueue.Activity
		ledger, _, queueErr := gh(ctx, "api", "--hostname", "github.com", "-H", "Accept: "+workqueue.MediaType, "repos/"+repository+workqueue.Endpoint)
		if errors.Is(queueErr, errDashboardQuota) || ctx.Err() != nil {
			return nil, errors.Join(queueErr, ctx.Err())
		}
		if queueErr == nil {
			if activity, err := workqueue.Read(repository, []byte(ledger)); err == nil {
				activitySnapshot = &activity
			}
		}
		inventory, _, err := gh(ctx, "workflow", "list", "--repo", target, "--all", "--limit", "1000", "--json", "id,name,path,state")
		if err != nil {
			if errors.Is(err, errDashboardQuota) {
				return nil, err
			}
			return nil, fmt.Errorf("cannot read workflow inventory for %s; previous snapshot preserved", repository)
		}
		workflows := []dashboardWorkflow{}
		if err := json.Unmarshal([]byte(inventory), &workflows); err != nil || workflows == nil {
			return nil, errors.New("GitHub workflow inventory is not a valid workflow list")
		}
		// gh aw rejects host-qualified targets; the helper refuses non-github.com GH_HOST.
		agentic, err := collectDashboardAgenticWorkflows(ctx, repository, gh)
		if err != nil {
			if errors.Is(err, errDashboardQuota) {
				return nil, err
			}
			return nil, fmt.Errorf("cannot read agentic workflow list for %s; previous snapshot preserved: %w", repository, err)
		}
		var campaigns []dashboardCampaign
		if options.localRepository == repository {
			// Remote repositories expose no checkout, so their membership stays unknown.
			campaigns, err = detectDashboardCampaigns(".")
			if err != nil {
				return nil, fmt.Errorf("cannot read campaign declarations for %s; previous snapshot preserved: %w", repository, err)
			}
		}
		raw, _, err := gh(ctx, "run", "list", "--repo", target, "--created", ">="+cutoff.Format(time.RFC3339),
			"--limit", strconv.Itoa(options.count), "--json",
			"databaseId,workflowDatabaseId,workflowName,displayTitle,status,conclusion,event,headBranch,headSha,createdAt,startedAt,updatedAt,url,attempt")
		if err != nil {
			if errors.Is(err, errDashboardQuota) {
				return nil, err
			}
			return nil, fmt.Errorf("cannot read recent runs for %s; previous snapshot preserved", repository)
		}
		runs := []map[string]any{}
		if err := json.Unmarshal([]byte(raw), &runs); err != nil || runs == nil {
			return nil, errors.New("GitHub runs response is not a valid run list")
		}
		runs = slices.DeleteFunc(runs, dashboardRunNotExecuted)
		backlog, err := readDashboardArtifactBacklog(cache, repository)
		if err != nil {
			return nil, err
		}
		attemptState, err := readDashboardArtifactState(cache, repository, cutoff)
		if err != nil {
			return nil, err
		}
		nextCursor := state.Cursors[repository]
		var history []map[string]any
		// While history discovery has already reached the window and completed
		// runs still wait in the artifact backlog, spend the pass budget draining
		// artifacts instead of re-scanning all seven days of history.
		if !nextCursor.Done || !dashboardBacklogHasEligibleCompleted(backlog, attemptState, cutoff, now) {
			cursor := dashboardHistoryRange(nextCursor, cutoff, now)
			history, nextCursor, err = collectDashboardHistory(ctx, repository, cursor, options.count, gh)
			if err != nil {
				return nil, err
			}
			history = slices.DeleteFunc(history, dashboardRunNotExecuted)
		}
		seen := map[string]bool{}
		for _, run := range runs {
			seen[nativeScalar(run["databaseId"])] = true
		}
		for _, run := range history {
			if !seen[nativeScalar(run["databaseId"])] {
				runs = append(runs, run)
			}
		}
		eligible := make([]map[string]any, 0, len(runs))
		for _, run := range runs {
			created, createdErr := time.Parse(time.RFC3339, nativeText(run["createdAt"]))
			id, idErr := strconv.ParseInt(nativeScalar(run["databaseId"]), 10, 64)
			if createdErr != nil || idErr != nil || id < 1 || id == 1<<63-1 ||
				!dashboardRunID.MatchString(nativeScalar(run["databaseId"])) {
				return nil, errors.New("agentic run has an invalid creation time or identity")
			}
			if !created.Before(cutoff) && !created.After(now) {
				eligible = append(eligible, run)
			}
		}
		eligible = slices.DeleteFunc(eligible, func(run map[string]any) bool {
			return !slices.Contains(dashboardObservedWorkflowIDs(workflows, []map[string]any{run}), nativeScalar(run["workflowDatabaseId"]))
		})
		shard := filepath.Join(cache, dashboardCoordinate(repository)+".jsonl")
		if info, err := os.Lstat(shard); err == nil && !info.Mode().IsRegular() {
			return nil, errors.New("gh-aw cache must be a regular JSONL file")
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		prior, err := readDashboardLogCache(shard, repository)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		managedDir := filepath.Join(cache, "logs", dashboardCoordinate(repository))
		if err := os.MkdirAll(managedDir, 0o700); err != nil {
			return nil, err
		}
		readOnlyDir := ""
		if options.logs != "" {
			readOnlyDir, err = filepath.Abs(options.logs)
			if err != nil {
				return nil, err
			}
		} else if len(repositories) == 1 && options.localRepository == repository {
			// Read from the operator's local artifact cache only for its own repository,
			// never writing into or modifying it.
			if dashboardLocalLogsPresent() {
				readOnlyDir, err = filepath.Abs(dashboardLocalLogs)
				if err != nil {
					return nil, err
				}
			}
		}
		if readOnlyDir != "" && (dashboardPathsOverlap(cache, readOnlyDir) || dashboardPathsOverlap(managedDir, readOnlyDir)) {
			return nil, errors.New("read-only logs directory must not overlap with the dashboard cache directory")
		}
		// Verify only candidate runs (in backlog or newly discovered within cutoff)
		// whose cached attempt matches, avoiding full-cache disk scans. If only a
		// prefixed callee archive was cached before the caller completed, recheck
		// once the run completes so root usage/ is not hidden.
		type candidateInfo struct {
			attempt   int
			completed bool
		}
		candidateRuns := map[string]candidateInfo{}
		for _, run := range slices.Concat(backlog, eligible) {
			created, err := time.Parse(time.RFC3339, nativeText(run["createdAt"]))
			if err != nil || created.Before(cutoff) {
				continue
			}
			id := nativeScalar(run["databaseId"])
			if record := prior.Enriched[id]; record != nil && nativeScalar(record["run_attempt"]) == nativeScalar(run["attempt"]) {
				if attempt, err := strconv.Atoi(nativeScalar(run["attempt"])); err == nil && attempt >= 1 {
					candidateRuns[id] = candidateInfo{
						attempt:   attempt,
						completed: strings.EqualFold(nativeText(run["status"]), "completed"),
					}
				}
			}
		}
		verifiedPrior := map[string]map[string]any{}
		for id, info := range candidateRuns {
			ok, isRoot, verifyErr := hasVerifiedDashboardUsage(ctx, []string{managedDir, readOnlyDir}, repository, id, info.attempt)
			if verifyErr != nil {
				return nil, verifyErr
			}
			if !ok {
				continue
			}
			outcome := attemptState[dashboardAttemptKey(id, info.attempt)]
			if !isRoot && info.completed && (outcome.Failures > 0 || !strings.EqualFold(nativeText(prior.Enriched[id]["status"]), "completed")) {
				continue
			}
			verifiedPrior[id] = prior.Enriched[id]
		}
		// Artifacts, and the issue safe outputs inside them, follow discovery
		// through a persisted backlog so runs left by a time or quota ceiling
		// or missing verified usage bytes are retried via clean staging.
		// Exclude exact-attempt terminal outcomes before applying the backlog
		// cap so rediscovered terminal runs cannot evict older pending work.
		queue := dashboardArtifactQueue(
			filterNonTerminalDashboardRuns(backlog, attemptState),
			filterNonTerminalDashboardRuns(eligible, attemptState),
			verifiedPrior,
			cutoff,
		)
		eligibleQueue, deferredBackoff := filterDashboardBacklogQueue(queue, attemptState, now)
		availableWorkflows := map[string]bool{}
		for _, id := range dashboardObservedWorkflowIDs(workflows, eligibleQueue) {
			availableWorkflows[id] = true
		}
		eligibleQueue = slices.DeleteFunc(eligibleQueue, func(run map[string]any) bool {
			if availableWorkflows[nativeScalar(run["workflowDatabaseId"])] {
				return false
			}
			attempt, _ := strconv.Atoi(nativeScalar(run["attempt"]))
			key := dashboardAttemptKey(nativeScalar(run["databaseId"]), attempt)
			attemptState[key] = backoffDashboardAttempt(run, attempt, attemptState[key], now)
			deferredBackoff = append(deferredBackoff, run)
			return true
		})
		// First finish artifact-absence checks deferred from a prior budget-limited
		// pass so reached startup-failure runs retire before spending budget on new slices.
		eligibleQueue, deferredBackoff, limited := resolvePendingDashboardAbsenceChecks(
			ctx, budget, repository, eligibleQueue, deferredBackoff, attemptState, now,
		)
		// Prioritize completed runs ahead of in-progress runs, and untouched runs
		// ahead of previously attempted runs without verified usage, so neither
		// in-progress runs nor retries starve older completed backlog runs.
		slices.SortStableFunc(eligibleQueue, func(left, right map[string]any) int {
			leftCompleted := strings.EqualFold(nativeText(left["status"]), "completed")
			rightCompleted := strings.EqualFold(nativeText(right["status"]), "completed")
			if leftCompleted != rightCompleted {
				if leftCompleted {
					return -1
				}
				return 1
			}
			leftID, rightID := nativeScalar(left["databaseId"]), nativeScalar(right["databaseId"])
			leftAttempt, _ := strconv.Atoi(nativeScalar(left["attempt"]))
			rightAttempt, _ := strconv.Atoi(nativeScalar(right["attempt"]))
			leftTried := attemptState[dashboardAttemptKey(leftID, leftAttempt)].Failures > 0 ||
				(prior.Enriched[leftID] != nil && nativeScalar(prior.Enriched[leftID]["run_attempt"]) == nativeScalar(left["attempt"]))
			rightTried := attemptState[dashboardAttemptKey(rightID, rightAttempt)].Failures > 0 ||
				(prior.Enriched[rightID] != nil && nativeScalar(prior.Enriched[rightID]["run_attempt"]) == nativeScalar(right["attempt"]))
			switch {
			case !leftTried && rightTried:
				return -1
			case leftTried && !rightTried:
				return 1
			default:
				return 0
			}
		})
		richRuns := eligibleQueue[:min(len(eligibleQueue), options.count)]
		workflowIDs := dashboardObservedWorkflowIDs(workflows, richRuns)
		streamed := map[string]map[string]any{}
		reached := map[string]bool{}
		checked := map[string]bool{}
		var incoming dashboardCachedLogs
		if !limited && len(workflowIDs) > 0 {
			knownAcquired := dashboardKnownAcquiredByWorkflow(slices.Concat(runs, backlog), prior.Enriched, workflows, richRuns, attemptState)
			var acquireErr error
			incoming, limited, acquireErr = acquireDashboardRepositoryLogs(ctx, dashboardRepoAcquireParams{
				repositories:  repositories,
				repository:    repository,
				githubID:      resolved.ID,
				queue:         activitySnapshot,
				cache:         cache,
				managedDir:    managedDir,
				readOnlyDir:   readOnlyDir,
				workflows:     workflows,
				agentic:       agentic,
				campaigns:     campaigns,
				richRuns:      richRuns,
				knownAcquired: knownAcquired,
				options:       options,
				budget:        budget,
				logs:          logs,
				state:         state,
				now:           now,
				cutoff:        cutoff,
				streamed:      streamed,
				reached:       reached,
				checked:       checked,
				attemptState:  attemptState,
			})
			if acquireErr != nil {
				return nil, acquireErr
			}
		}
		remaining, retireLimited, err := retireDashboardBacklog(ctx, dashboardRetireParams{
			repository:      repository,
			managedDir:      managedDir,
			readOnlyDir:     readOnlyDir,
			eligibleQueue:   eligibleQueue,
			deferredBackoff: deferredBackoff,
			reached:         reached,
			checked:         checked,
			attemptState:    attemptState,
			priorEnriched:   prior.Enriched,
			budget:          budget,
			now:             now,
			limited:         limited,
		})
		if err != nil {
			return nil, err
		}
		if retireLimited && !limited {
			state.Message = "Artifact acquisition reached its time or quota ceiling; history discovery continues with partial artifact evidence."
		}
		if err := writeDashboardArtifactBacklog(cache, repository, remaining); err != nil {
			return nil, err
		}
		if err := writeDashboardArtifactState(cache, repository, attemptState, cutoff); err != nil {
			return nil, err
		}
		cached := mergeDashboardLogCaches(prior, incoming, streamed, cutoff)
		for _, run := range runs {
			id := nativeScalar(run["databaseId"])
			record := cached.Enriched[id]
			if record == nil {
				continue
			}
			if nativeText(record["created_at"]) == "" && nativeText(run["createdAt"]) != "" {
				record["created_at"] = run["createdAt"]
			}
			if nativeText(record["updated_at"]) == "" && nativeText(run["updatedAt"]) != "" {
				record["updated_at"] = run["updatedAt"]
			}
		}
		if len(incoming.Enriched) > 0 || len(incoming.Runs) > 0 || len(incoming.SafeOutputs) > 0 || len(streamed) > 0 ||
			len(cached.Enriched) < len(prior.Enriched) || len(cached.Runs) < len(prior.Runs) {
			if err := writeDashboardLogCache(shard, repository, cached); err != nil {
				return nil, err
			}
		}
		runs = slices.DeleteFunc(mergeDashboardCachedRuns(runs, workflows, cached, dashboardRetainedRunBudget), dashboardRunNotExecuted)
		retainedRunIDs := map[string]bool{}
		for _, run := range runs {
			created, err := time.Parse(time.RFC3339Nano, nativeText(run["createdAt"]))
			if err != nil || created.Before(cutoff) || created.After(now) {
				continue
			}
			id := nativeScalar(run["databaseId"])
			retainedRunIDs[id] = true
			// Copy verified read-only usage evidence into managed storage only when
			// managed storage does not already hold an equal-or-higher ranked archive,
			// so both hydration and the session archive observe the exact same artifacts
			// without mutating operator directories or replacing richer staged files.
			if readOnlyDir != "" {
				if attempt, err := strconv.Atoi(nativeScalar(run["attempt"])); err == nil && attempt >= 1 {
					if _, err := promoteDashboardUsageArtifacts(ctx, readOnlyDir, managedDir, repository, id, attempt, nil); err != nil {
						return nil, err
					}
				}
			}
		}
		pruneExpiredDashboardRuns(managedDir, retainedRunIDs, now.Add(-options.window-24*time.Hour))
		evidence = append(evidence, dashboardRepositoryEvidence{
			Repository: repository, Workflows: workflows, AgenticWorkflows: agentic, Campaigns: campaigns, Runs: runs, Enriched: cached.Enriched,
			Directory: managedDir, ReadOnlyDirectory: readOnlyDir, SafeOutputs: cached.SafeOutputs,
			GithubID: resolved.ID, Queue: activitySnapshot,
		})
		state.Cursors[repository] = nextCursor
		state.NextRepo = (repositoryIndex + 1) % len(repositories)
	}
	normalizationStart := time.Now()
	if err := options.progress.publish("ingesting", state.Repository); err != nil {
		return nil, err
	}
	batch, err := projectDashboardEvidence(evidence, cutoff, now)
	if err != nil {
		return nil, err
	}
	// Cached and non-streamed runs reach the archive only through the merged pass.
	if options.onSessionArchiveRuns != nil {
		for _, source := range evidence {
			options.onSessionArchiveRuns(source, batch["runs"])
		}
	}
	batch, err = hydrateDashboardEvidence(ctx, evidence, batch)
	options.timings.record("normalization", normalizationStart)
	if err != nil {
		return nil, fmt.Errorf("hydrate canonical gh-aw evidence; previous snapshot preserved: %w", err)
	}
	counts := map[string]int{}
	for store, rows := range batch {
		counts[store] = len(rows)
	}
	metadata := dashboardObservationMetadata(repositories, options, now, counts)
	batch["transactions"] = []map[string]any{metadata}
	quota, err := budget.quota(ctx)
	if err != nil {
		return nil, err
	}
	state.Status = "waiting"
	state.Remaining = &quota.Remaining
	if quota.Remaining <= state.Reserve {
		state.Status, state.Message = "paused", dashboardPauseMessage(errDashboardQuota)
	}
	nowAfter := time.Now().UTC()
	summarizeDashboardIngestion(state, cache, repositories, cutoff, nowAfter, options.window)
	state.NextAt = nowAfter.Add(dashboardNextRefresh(*state, options.refresh, nowAfter)).Format(time.RFC3339)
	if state.Status == "paused" {
		state.NextAt = state.ResetAt
	}
	checkpoint, err := dashboardIngestionRecord(*state)
	if err != nil {
		return nil, err
	}
	batch["transactions"] = append(batch["transactions"], checkpoint)
	if err := options.publishSnapshot(ctx, cache, batch); err != nil {
		return nil, err
	}
	return metadata, nil
}

func dashboardObservationMetadata(repositories []string, options dashboardOptions, now time.Time, counts map[string]int) map[string]any {
	return map[string]any{
		"id": "local-dashboard", "kind": "local-dashboard", "createdAt": now.Format(time.RFC3339Nano),
		"repositories": repositories, "windowStart": now.Add(-options.window).Format(time.RFC3339Nano),
		"windowEnd": now.Format(time.RFC3339Nano), "windowHours": options.window.Hours(),
		"runLimitPerAcquisition": options.count, "historyPageSize": min(options.count, 100),
		"workflowLimitPerRepository": 1000,
		"availability":               "available", "completeness": "partial",
		"coverage": "Resumable bounded history discovery and available gh-aw artifacts; partial upstream and daily observations. A scanned interval does not establish complete artifacts, accepted outcomes, campaign policy or Operational Value.",
		"counts":   counts,
	}
}

type dashboardCachedLogs struct {
	Enriched    map[string]map[string]any
	Runs        map[string]map[string]any
	SafeOutputs []map[string]any
}

func supportedDashboardLogCacheVersion(version int) bool {
	switch version {
	case 2, 4, 5, 6, 7, 8:
		return true
	default:
		return false
	}
}

const dashboardLogCacheMaxLineBytes = 4 << 20

func readDashboardLogCache(filename, repository string) (result dashboardCachedLogs, err error) {
	file, err := os.Open(filename)
	if err != nil {
		return result, fmt.Errorf("read gh-aw cached JSONL: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			result = dashboardCachedLogs{}
		}
	}()
	const (
		cachedSafeOutputsAppend uint8 = iota
		cachedSafeOutputsReplace
		cachedSafeOutputsIgnore
	)
	result = dashboardCachedLogs{Enriched: map[string]map[string]any{}, Runs: map[string]map[string]any{}}
	safeOutputsByRun := map[string][]map[string]any{}
	safeOutputOrder := []string{}
	safeOutputState := map[string]uint8{}
	retainedSafeOutputs := 0
	scanner := bufio.NewScanner(io.LimitReader(file, (256<<20)+1))
	scanner.Buffer(make([]byte, 64<<10), dashboardLogCacheMaxLineBytes)
	total := 0
	for scanner.Scan() {
		total += len(scanner.Bytes()) + 1
		if total > 256<<20 {
			return dashboardCachedLogs{}, errors.New("gh-aw JSONL cache exceeds the 256 MiB collection budget")
		}
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var envelope struct {
			Version    int              `json:"schema_version"`
			Kind       string           `json:"kind"`
			Run        map[string]any   `json:"run"`
			Request    map[string]any   `json:"request"`
			Payload    []map[string]any `json:"payload"`
			SafeOutput map[string]any   `json:"safe_output"`
		}
		// Match the stream decoder: numeric fields must compare equal when
		// matching cached items against the streamed run's nested safe outputs.
		decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
		decoder.UseNumber()
		if decoder.Decode(&envelope) != nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
			return dashboardCachedLogs{}, errors.New("gh-aw cache contains malformed JSONL")
		}
		if !supportedDashboardLogCacheVersion(envelope.Version) {
			return dashboardCachedLogs{}, errors.New("gh-aw cache uses an unsupported run schema version")
		}
		if envelope.Kind != "run" && envelope.Kind != "workflow_runs" && envelope.Kind != "safe_output_item" {
			continue
		}
		if envelope.Kind == "safe_output_item" {
			id := nativeScalar(envelope.SafeOutput["run_id"])
			if !dashboardRunID.MatchString(id) {
				return dashboardCachedLogs{}, errors.New("gh-aw safe output contains an invalid GitHub run ID")
			}
			// Repeated passes append another run envelope followed by its safe-output
			// items; replace prior items for that run so array indexes and delivery
			// evidence IDs remain stable across passes.
			switch safeOutputState[id] {
			case cachedSafeOutputsIgnore:
				continue
			case cachedSafeOutputsReplace:
				if existing, exists := safeOutputsByRun[id]; exists {
					retainedSafeOutputs -= len(existing)
					safeOutputsByRun[id] = nil
				}
				safeOutputState[id] = cachedSafeOutputsAppend
			}
			if _, seen := safeOutputsByRun[id]; !seen {
				safeOutputOrder = append(safeOutputOrder, id)
			}
			safeOutputsByRun[id] = append(safeOutputsByRun[id], envelope.SafeOutput)
			retainedSafeOutputs++
			if retainedSafeOutputs > 10000 {
				return dashboardCachedLogs{}, errors.New("gh-aw cache exceeds the retained safe-output budget")
			}
			continue
		}
		if envelope.Kind == "workflow_runs" {
			if !strings.EqualFold(nativeText(envelope.Request["repository"]), repository) ||
				envelope.Request["host"] != nil && envelope.Request["host"] != "github.com" {
				return dashboardCachedLogs{}, errors.New("gh-aw cached listing is outside the requested repository")
			}
			for _, run := range envelope.Payload {
				id := nativeScalar(run["databaseId"])
				if !dashboardRunID.MatchString(id) {
					return dashboardCachedLogs{}, errors.New("gh-aw cache contains an invalid GitHub run ID")
				}
				previous := result.Runs[id]
				if previous == nil || nativeTimestamp(run["updatedAt"]) >= nativeTimestamp(previous["updatedAt"]) {
					result.Runs[id] = run
				}
			}
			if len(result.Runs) > dashboardRetainedRunBudget {
				return dashboardCachedLogs{}, errors.New("gh-aw cache exceeds the retained run budget")
			}
			continue
		}
		if !strings.EqualFold(nativeText(envelope.Run["repository"]), repository) {
			return dashboardCachedLogs{}, errors.New("gh-aw cache contains a run outside the requested repository")
		}
		id := nativeScalar(envelope.Run["run_id"])
		if !dashboardRunID.MatchString(id) {
			return dashboardCachedLogs{}, errors.New("gh-aw cache contains an invalid GitHub run ID")
		}
		old := result.Enriched[id]
		if old == nil {
			result.Enriched[id] = envelope.Run
			safeOutputState[id] = cachedSafeOutputsReplace
		} else if nativeTimestamp(envelope.Run["updated_at"]) >= nativeTimestamp(old["updated_at"]) {
			result.Enriched[id] = envelope.Run
			if existing, exists := safeOutputsByRun[id]; exists {
				retainedSafeOutputs -= len(existing)
				safeOutputsByRun[id] = nil
			}
			safeOutputState[id] = cachedSafeOutputsAppend
		} else {
			safeOutputState[id] = cachedSafeOutputsIgnore
		}
		if len(result.Enriched) > dashboardRetainedRunBudget {
			return dashboardCachedLogs{}, errors.New("gh-aw cache exceeds the retained run budget")
		}
	}
	for _, id := range safeOutputOrder {
		items := safeOutputsByRun[id]
		// If an append was interrupted before every item for the retained run
		// landed, fall back to the complete nested run.safe_outputs list.
		if len(items) > 0 && len(items) < len(nativeObjects(result.Enriched[id]["safe_outputs"])) {
			continue
		}
		result.SafeOutputs = append(result.SafeOutputs, items...)
	}
	return result, scanner.Err()
}

type dashboardRepoAcquireParams struct {
	queue         *workqueue.Activity
	repositories  []string
	repository    string
	githubID      string
	cache         string
	managedDir    string
	readOnlyDir   string
	workflows     []dashboardWorkflow
	agentic       map[string]bool
	campaigns     []dashboardCampaign
	richRuns      []map[string]any
	knownAcquired map[string][]int64
	options       dashboardOptions
	budget        *dashboardAcquisition
	logs          dashboardLogsCollector
	state         *dashboardIngestion
	now           time.Time
	cutoff        time.Time
	streamed      map[string]map[string]any
	reached       map[string]bool
	checked       map[string]bool
	attemptState  map[string]dashboardAttemptOutcome
}

type dashboardRetireParams struct {
	repository      string
	managedDir      string
	readOnlyDir     string
	eligibleQueue   []map[string]any
	deferredBackoff []map[string]any
	reached         map[string]bool
	checked         map[string]bool
	attemptState    map[string]dashboardAttemptOutcome
	priorEnriched   map[string]map[string]any
	budget          *dashboardAcquisition
	now             time.Time
	limited         bool
}

func summarizeDashboardIngestion(state *dashboardIngestion, cache string, repositories []string, cutoff, now time.Time, window time.Duration) {
	state.summarize(repositories, cutoff, now, window)
	if state.Status == "watching" && dashboardRepositoriesHaveEligibleBacklog(cache, repositories, cutoff, now) {
		state.Status = "waiting"
		state.Message = "History discovery reached the requested window; continuing artifact backfill for completed runs."
	}
}

func filterNonTerminalDashboardRuns(runs []map[string]any, attempts map[string]dashboardAttemptOutcome) []map[string]any {
	if len(runs) == 0 || len(attempts) == 0 {
		return runs
	}
	filtered := make([]map[string]any, 0, len(runs))
	for _, run := range runs {
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err == nil && attempt >= 1 && attempts[dashboardAttemptKey(id, attempt)].TerminalNoUsage {
			continue
		}
		filtered = append(filtered, run)
	}
	return filtered
}

func filterDashboardBacklogQueue(queue []map[string]any, attempts map[string]dashboardAttemptOutcome, now time.Time) (eligible, deferred []map[string]any) {
	for _, run := range queue {
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err != nil || attempt < 1 {
			continue
		}
		outcome := attempts[dashboardAttemptKey(id, attempt)]
		if outcome.TerminalNoUsage {
			continue
		}
		if dashboardAttemptInBackoff(outcome, now) {
			deferred = append(deferred, run)
			continue
		}
		eligible = append(eligible, run)
	}
	return eligible, deferred
}

func dashboardKnownAcquiredByWorkflow(runs []map[string]any, priorEnriched map[string]map[string]any, workflows []dashboardWorkflow, richRuns []map[string]any, outcomes map[string]dashboardAttemptOutcome) map[string][]int64 {
	queued := map[string]bool{}
	for _, run := range richRuns {
		queued[nativeScalar(run["databaseId"])] = true
	}
	workflowByPath := map[string]string{}
	for _, wf := range workflows {
		workflowByPath[strings.ToLower(wf.Path)] = strconv.FormatInt(wf.ID, 10)
	}
	seen := map[string]map[int64]bool{}
	add := func(wfID string, id int64) {
		if wfID == "" || id <= 0 {
			return
		}
		if seen[wfID] == nil {
			seen[wfID] = map[int64]bool{}
		}
		seen[wfID][id] = true
	}
	for _, run := range runs {
		idText := nativeScalar(run["databaseId"])
		if queued[idText] {
			continue
		}
		if id, err := strconv.ParseInt(idText, 10, 64); err == nil {
			add(nativeScalar(run["workflowDatabaseId"]), id)
		}
	}
	for idText, record := range priorEnriched {
		if queued[idText] {
			continue
		}
		if id, err := strconv.ParseInt(idText, 10, 64); err == nil {
			add(workflowByPath[strings.ToLower(nativeText(record["workflow_path"]))], id)
		}
	}
	// Terminal attempts can fall outside the current history interval, but
	// still occupy a slot in gh-aw's listing if a slice crosses them.
	for _, outcome := range outcomes {
		if outcome.TerminalNoUsage && !queued[outcome.RunID] {
			id, _ := strconv.ParseInt(outcome.RunID, 10, 64)
			add(outcome.WorkflowID, id)
		}
	}
	result := make(map[string][]int64, len(seen))
	for wfID, ids := range seen {
		sorted := make([]int64, 0, len(ids))
		for id := range ids {
			sorted = append(sorted, id)
		}
		slices.Sort(sorted)
		result[wfID] = sorted
	}
	return result
}

// partitionDashboardSparseSlices splits queued runs into contiguous ID slices
// whenever a known already-acquired run for any workflow in the current slice
// sits between two queued runs, preventing already-acquired spans from
// consuming --count slots and starving older queued attempts.
func partitionDashboardSparseSlices(richRuns []map[string]any, knownAcquired map[string][]int64) [][]map[string]any {
	if len(richRuns) <= 1 {
		if len(richRuns) == 0 {
			return nil
		}
		return [][]map[string]any{slices.Clone(richRuns)}
	}
	ordered := slices.Clone(richRuns)
	slices.SortFunc(ordered, func(left, right map[string]any) int {
		a, _ := strconv.ParseInt(nativeScalar(left["databaseId"]), 10, 64)
		b, _ := strconv.ParseInt(nativeScalar(right["databaseId"]), 10, 64)
		if a > b {
			return -1
		}
		if a < b {
			return 1
		}
		return 0
	})
	hasBetween := func(wfID string, low, high int64) bool {
		ids := knownAcquired[wfID]
		if len(ids) == 0 || high-low <= 1 {
			return false
		}
		idx, _ := slices.BinarySearch(ids, low+1)
		return idx < len(ids) && ids[idx] < high
	}
	var result [][]map[string]any
	current := []map[string]any{ordered[0]}
	sliceWorkflows := map[string]bool{nativeScalar(ordered[0]["workflowDatabaseId"]): true}
	prevID, _ := strconv.ParseInt(nativeScalar(ordered[0]["databaseId"]), 10, 64)
	for _, run := range ordered[1:] {
		id, _ := strconv.ParseInt(nativeScalar(run["databaseId"]), 10, 64)
		wfID := nativeScalar(run["workflowDatabaseId"])
		split := hasBetween(wfID, id, prevID)
		if !split {
			for existingWF := range sliceWorkflows {
				if hasBetween(existingWF, id, prevID) {
					split = true
					break
				}
			}
		}
		if split {
			result = append(result, current)
			current = []map[string]any{run}
			sliceWorkflows = map[string]bool{wfID: true}
		} else {
			current = append(current, run)
			sliceWorkflows[wfID] = true
		}
		prevID = id
	}
	return append(result, current)
}

func dashboardBackoffAnchor(passStart time.Time) time.Time {
	now := time.Now().UTC()
	if passStart.After(now) {
		return passStart
	}
	return now
}

func backoffDashboardAttempt(run map[string]any, attempt int, outcome dashboardAttemptOutcome, passStart time.Time) dashboardAttemptOutcome {
	outcome.RunID = nativeScalar(run["databaseId"])
	outcome.Attempt = attempt
	outcome.CreatedAt = nativeText(run["createdAt"])
	outcome.NeedsAbsenceCheck = false
	outcome.Failures++
	outcome.NextRetryAt = dashboardBackoffAnchor(passStart).Add(dashboardRetryBackoff(outcome.Failures)).Format(time.RFC3339Nano)
	return outcome
}

func resolvePendingDashboardAbsenceChecks(
	ctx context.Context,
	budget *dashboardAcquisition,
	repository string,
	eligibleQueue, deferredBackoff []map[string]any,
	attemptState map[string]dashboardAttemptOutcome,
	passStart time.Time,
) (remainingEligible, remainingDeferred []map[string]any, limited bool) {
	remainingEligible = make([]map[string]any, 0, len(eligibleQueue))
	remainingDeferred = append(remainingDeferred, deferredBackoff...)
	for _, run := range eligibleQueue {
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err != nil || attempt < 1 {
			continue
		}
		key := dashboardAttemptKey(id, attempt)
		outcome := attemptState[key]
		if !outcome.NeedsAbsenceCheck || !strings.EqualFold(nativeText(run["status"]), "completed") {
			remainingEligible = append(remainingEligible, run)
			continue
		}
		if limited {
			remainingEligible = append(remainingEligible, run)
			continue
		}
		absent, quotaLimited, lookupErr := confirmDashboardUsageAbsent(ctx, budget, repository, run, attempt)
		if quotaLimited {
			limited = true
			remainingEligible = append(remainingEligible, run)
			continue
		}
		if lookupErr == nil && absent {
			attemptState[key] = dashboardAttemptOutcome{
				RunID:           id,
				Attempt:         attempt,
				CreatedAt:       nativeText(run["createdAt"]),
				WorkflowID:      nativeScalar(run["workflowDatabaseId"]),
				TerminalNoUsage: true,
			}
			continue
		}
		attemptState[key] = backoffDashboardAttempt(run, attempt, outcome, passStart)
		remainingDeferred = append(remainingDeferred, run)
	}
	return remainingEligible, remainingDeferred, limited
}

func retireDashboardBacklog(ctx context.Context, p dashboardRetireParams) ([]map[string]any, bool, error) {
	remaining := make([]map[string]any, 0, len(p.eligibleQueue)+len(p.deferredBackoff))
	limited := p.limited
	for _, run := range p.eligibleQueue {
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err != nil || attempt < 1 {
			continue
		}
		key := dashboardAttemptKey(id, attempt)
		completed := strings.EqualFold(nativeText(run["status"]), "completed")
		ok, isRoot, verifyErr := hasVerifiedDashboardUsage(ctx, []string{p.managedDir, p.readOnlyDir}, p.repository, id, attempt)
		if verifyErr != nil {
			return nil, limited, verifyErr
		}
		if ok {
			// If an unreached run only has a callee archive from before completion,
			// keep it queued until a pass checks for a root usage archive.
			if !p.checked[id] && !isRoot && completed {
				priorRecord := p.priorEnriched[id]
				if p.attemptState[key].Failures > 0 || nativeScalar(priorRecord["run_attempt"]) != nativeScalar(run["attempt"]) ||
					!strings.EqualFold(nativeText(priorRecord["status"]), "completed") {
					remaining = append(remaining, run)
					continue
				}
			}
			delete(p.attemptState, key)
			continue
		}
		if !p.reached[id] {
			remaining = append(remaining, run)
			continue
		}
		if !completed {
			// In-progress runs stay pending until completion without terminal state or backoff.
			remaining = append(remaining, run)
			continue
		}
		if limited {
			outcome := p.attemptState[key]
			outcome.RunID = id
			outcome.Attempt = attempt
			outcome.CreatedAt = nativeText(run["createdAt"])
			outcome.NeedsAbsenceCheck = true
			p.attemptState[key] = outcome
			remaining = append(remaining, run)
			continue
		}
		absent, quotaLimited, lookupErr := confirmDashboardUsageAbsent(ctx, p.budget, p.repository, run, attempt)
		if quotaLimited {
			limited = true
			outcome := p.attemptState[key]
			outcome.RunID = id
			outcome.Attempt = attempt
			outcome.CreatedAt = nativeText(run["createdAt"])
			outcome.NeedsAbsenceCheck = true
			p.attemptState[key] = outcome
			remaining = append(remaining, run)
			continue
		}
		if lookupErr == nil && absent {
			p.attemptState[key] = dashboardAttemptOutcome{
				RunID:           id,
				Attempt:         attempt,
				CreatedAt:       nativeText(run["createdAt"]),
				WorkflowID:      nativeScalar(run["workflowDatabaseId"]),
				TerminalNoUsage: true,
			}
			continue
		}
		p.attemptState[key] = backoffDashboardAttempt(run, attempt, p.attemptState[key], p.now)
		remaining = append(remaining, run)
	}
	remaining = append(remaining, p.deferredBackoff...)
	return remaining, limited, nil
}

// acquireDashboardRepositoryLogs runs one repository's gh aw logs acquisition
// in scoped date-bounded slices sharing a single pass deadline and pinned API
// ceiling, promotes verified usage artifacts, and cleans up staging before returning.
func acquireDashboardRepositoryLogs(ctx context.Context, p dashboardRepoAcquireParams) (dashboardCachedLogs, bool, error) {
	stagingRoot, err := os.MkdirTemp(filepath.Join(p.cache, "logs"), ".staging-*")
	if err != nil {
		return dashboardCachedLogs{}, false, err
	}
	defer func() { _ = os.RemoveAll(stagingRoot) }()
	workflowPaths := map[string]string{}
	for _, workflow := range p.workflows {
		workflowPaths[strconv.FormatInt(workflow.ID, 10)] = workflow.Path
	}
	combined := dashboardCachedLogs{
		Enriched: map[string]map[string]any{},
		Runs:     map[string]map[string]any{},
	}
	pendingSlices := partitionDashboardSparseSlices(p.richRuns, p.knownAcquired)
	remainingRunBudget := p.options.count
	limited := false
	if err := p.options.progress.publish("receiving", p.repository); err != nil {
		return dashboardCachedLogs{}, false, err
	}
	for sliceIndex := 0; len(pendingSlices) > 0; sliceIndex++ {
		if remainingRunBudget <= 0 {
			limited = true
			break
		}
		sliceRuns := pendingSlices[0]
		pendingSlices = pendingSlices[1:]
		if len(sliceRuns) == 0 {
			continue
		}
		if len(sliceRuns) > remainingRunBudget {
			sliceRuns = sliceRuns[:remainingRunBudget]
			limited = true
		}
		probeCtx := ctx
		var cancelProbe context.CancelFunc
		if !p.budget.acquireDeadline.IsZero() {
			remaining := time.Until(p.budget.acquireDeadline)
			if remaining <= 0 {
				limited = true
				break
			}
			probeCtx, cancelProbe = context.WithTimeout(ctx, remaining)
		}
		probeErr := p.budget.check(probeCtx, 1)
		probeTimedOut := !p.budget.acquireDeadline.IsZero() && ctx.Err() == nil && errors.Is(probeCtx.Err(), context.DeadlineExceeded)
		if cancelProbe != nil {
			cancelProbe()
		}
		if probeErr != nil {
			if errors.Is(probeErr, errDashboardQuota) || probeTimedOut ||
				(!p.budget.acquireDeadline.IsZero() && ctx.Err() == nil && errors.Is(probeErr, context.DeadlineExceeded)) {
				limited = true
				break
			}
			return combined, limited, probeErr
		}
		sliceDir, err := os.MkdirTemp(stagingRoot, fmt.Sprintf("slice-%d-*", sliceIndex))
		if err != nil {
			return combined, limited, err
		}
		invocationCache := filepath.Join(sliceDir, "invocation.jsonl")
		start, end := p.now, p.cutoff
		before, after := int64(0), int64(1<<63-1)
		workflowCounts := map[string]int{}
		for _, run := range sliceRuns {
			created, _ := time.Parse(time.RFC3339, nativeText(run["createdAt"]))
			if created.Before(start) {
				start = created
			}
			if created.After(end) {
				end = created
			}
			id, _ := strconv.ParseInt(nativeScalar(run["databaseId"]), 10, 64)
			before, after = max(before, id), min(after, id)
			workflowCounts[nativeScalar(run["workflowDatabaseId"])]++
		}
		sliceWorkflowIDs := dashboardObservedWorkflowIDs(p.workflows, sliceRuns)
		if len(sliceWorkflowIDs) == 0 {
			continue
		}
		sliceReturned := map[string]bool{}
		selectedRun := func(record map[string]any) (map[string]any, error) {
			id := nativeScalar(record["run_id"])
			rawIndex := slices.IndexFunc(sliceRuns, func(raw map[string]any) bool {
				return nativeScalar(raw["databaseId"]) == id
			})
			if !strings.EqualFold(nativeText(record["repository"]), p.repository) {
				return nil, errors.New("gh-aw streamed a run outside the selected observations")
			}
			if rawIndex < 0 {
				runID, err := strconv.ParseInt(id, 10, 64)
				known := slices.ContainsFunc(p.workflows, func(workflow dashboardWorkflow) bool {
					return nativeText(record["workflow_path"]) == workflow.Path
				})
				if err != nil || runID < after || runID > before || !known {
					return nil, errors.New("gh-aw streamed a run outside the selected observations")
				}
				return nil, nil
			}
			raw := sliceRuns[rawIndex]
			workflowIndex := slices.IndexFunc(p.workflows, func(workflow dashboardWorkflow) bool {
				return strconv.FormatInt(workflow.ID, 10) == nativeScalar(raw["workflowDatabaseId"])
			})
			if workflowIndex < 0 || nativeText(record["workflow_path"]) != p.workflows[workflowIndex].Path {
				return nil, errors.New("gh-aw streamed a mismatched workflow identity")
			}
			if nativeScalar(record["run_attempt"]) != nativeScalar(raw["attempt"]) {
				return nil, nil
			}
			return raw, nil
		}
		promoted := map[string]bool{}
		promote := func(promoteCtx context.Context, staged dashboardStaging, id string, attempt int) error {
			key := id + ":" + strconv.Itoa(attempt)
			if promoted[key] {
				return nil
			}
			rank, err := promoteDashboardUsageArtifacts(promoteCtx, sliceDir, p.managedDir, p.repository, id, attempt, staged)
			if err != nil {
				return err
			}
			// A caller's root usage may arrive after its reusable workflow's archive.
			if rank == dashboardUsageRank(true) {
				promoted[key] = true
			}
			return nil
		}
		onRuns := func(streamCtx context.Context, records []map[string]any) error {
			staged, err := indexDashboardStaging(streamCtx, sliceDir)
			if err != nil {
				return err
			}
			source := dashboardRepositoryEvidence{
				Repository: p.repository, Workflows: p.workflows, AgenticWorkflows: p.agentic, Campaigns: p.campaigns,
				Directory: p.managedDir, ReadOnlyDirectory: p.readOnlyDir,
				GithubID: p.githubID, Queue: p.queue, Enriched: map[string]map[string]any{},
			}
			for _, record := range records {
				id := nativeScalar(record["run_id"])
				sliceReturned[id] = true
				raw, err := selectedRun(record)
				if err != nil {
					return err
				}
				if raw == nil {
					continue
				}
				if attempt, err := strconv.Atoi(nativeScalar(raw["attempt"])); err == nil && attempt >= 1 {
					if err := promote(streamCtx, staged, id, attempt); err != nil {
						return err
					}
				}
				p.streamed[id], source.Enriched[id] = record, record
				source.Runs = append(source.Runs, raw)
			}
			if len(source.Runs) == 0 {
				return nil
			}
			if err := p.options.progress.publish("ingesting", p.repository); err != nil {
				return err
			}
			if err := publishDashboardEvidence(streamCtx, p.repositories, p.cache, p.options, []dashboardRepositoryEvidence{source}, *p.state, p.now); err != nil {
				return err
			}
			return p.options.progress.publish("receiving", p.repository)
		}
		sliceLimited := false
		err = p.logs(ctx, dashboardLogRequest{
			Repository: p.repository, Directory: sliceDir, Cache: invocationCache,
			StartDate: start.Format(time.RFC3339), EndDate: end.Format(time.RFC3339),
			Count:        len(sliceRuns),
			ManagedCache: true, WorkflowIDs: sliceWorkflowIDs,
			WorkflowCounts: workflowCounts, WorkflowPaths: workflowPaths, BeforeRunID: before + 1, AfterRunID: max(0, after-1),
			MaxAPIUsed: p.budget.ceiling, Deadline: p.budget.acquireDeadline, Limited: &sliceLimited,
			OnRuns: onRuns,
			OnRunReceived: func(_ context.Context, record map[string]any) error {
				raw, err := selectedRun(record)
				if err != nil || raw == nil {
					return err
				}
				return p.options.progress.receive(p.repository, record)
			},
		})
		if err != nil {
			if errors.Is(err, errDashboardQuota) {
				limited = true
				break
			}
			return combined, limited, fmt.Errorf("gh-aw log collection failed for %s; last published evidence and history checkpoint retained: %w", p.repository, err)
		}
		staged, err := indexDashboardStaging(ctx, sliceDir)
		if err != nil {
			return combined, limited, err
		}
		for _, run := range sliceRuns {
			id := nativeScalar(run["databaseId"])
			attempt, attemptErr := strconv.Atoi(nativeScalar(run["attempt"]))
			if attemptErr != nil || attempt < 1 {
				continue
			}
			if err := promote(ctx, staged, id, attempt); err != nil {
				return combined, limited, err
			}
		}
		sliceIncoming, readErr := readDashboardLogCache(invocationCache, p.repository)
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return combined, limited, readErr
		}
		for id := range sliceIncoming.Enriched {
			sliceReturned[id] = true
		}
		combined = mergeDashboardLogCaches(combined, sliceIncoming, nil, p.cutoff)
		var missed []map[string]any
		rootChecks := map[string]bool{}
		for _, run := range sliceRuns {
			id := nativeScalar(run["databaseId"])
			attempt, attemptErr := strconv.Atoi(nativeScalar(run["attempt"]))
			verified, isRoot := false, false
			if attemptErr == nil && attempt >= 1 {
				ok, root, verifyErr := hasVerifiedDashboardUsage(ctx, []string{p.managedDir, p.readOnlyDir}, p.repository, id, attempt)
				if verifyErr != nil {
					return combined, limited, verifyErr
				}
				verified, isRoot = ok, root
			}
			matchedReturn := false
			if rec := p.streamed[id]; rec != nil && nativeScalar(rec["run_attempt"]) == nativeScalar(run["attempt"]) {
				matchedReturn = true
			} else if rec := sliceIncoming.Enriched[id]; rec != nil && nativeScalar(rec["run_attempt"]) == nativeScalar(run["attempt"]) {
				matchedReturn = true
			}
			needsRootCheck := verified && !isRoot && strings.EqualFold(nativeText(run["status"]), "completed")
			if sliceLimited && attemptErr == nil && attempt >= 1 && (needsRootCheck || (!matchedReturn && !verified)) {
				key := dashboardAttemptKey(id, attempt)
				p.attemptState[key] = backoffDashboardAttempt(run, attempt, p.attemptState[key], p.now)
			}
			if matchedReturn || (verified && !needsRootCheck) {
				p.reached[id] = true
				if !sliceLimited {
					p.checked[id] = true
				}
			} else {
				missed = append(missed, run)
				if needsRootCheck {
					rootChecks[id] = true
				}
			}
		}
		consumed := max(len(sliceReturned), len(sliceRuns)-len(missed))
		if len(rootChecks) > 0 && len(sliceRuns) > 1 {
			// Unreported intervening runs may have used all the requested slots.
			consumed = len(sliceRuns)
		}
		remainingRunBudget -= consumed
		if sliceLimited {
			limited = true
			break
		}
		// If --count was saturated by intervening runs inside the span, re-slice
		// the missed subset under tighter bounds within the remaining pass run budget.
		if len(missed) > 0 && len(sliceReturned) >= len(sliceRuns) {
			if remainingRunBudget <= 0 {
				limited = true
				break
			}
			if len(missed) < len(sliceRuns) {
				pendingSlices = append([][]map[string]any{missed}, pendingSlices...)
			} else if len(sliceRuns) > 1 {
				mid := len(sliceRuns) / 2
				pendingSlices = append([][]map[string]any{sliceRuns[:mid], sliceRuns[mid:]}, pendingSlices...)
			} else {
				p.reached[nativeScalar(sliceRuns[0]["databaseId"])] = true
			}
			continue
		}
		for _, run := range missed {
			id := nativeScalar(run["databaseId"])
			if len(sliceRuns) > 1 && rootChecks[id] {
				// A skipped intervening run can spend --count without returning a
				// summary. Only an exact slice can prove this caller was checked.
				pendingSlices = append(pendingSlices, []map[string]any{run})
				continue
			}
			p.reached[id], p.checked[id] = true, true
		}
	}
	if limited {
		p.state.Message = "Artifact acquisition reached its time or quota ceiling; history discovery continues with partial artifact evidence."
	}
	return combined, limited, nil
}

func mergeDashboardLogCaches(prior, incoming dashboardCachedLogs, streamed map[string]map[string]any, cutoff time.Time) dashboardCachedLogs {
	merged := dashboardCachedLogs{
		Enriched: map[string]map[string]any{},
		Runs:     map[string]map[string]any{},
	}
	inWindow := func(timestamp string) bool {
		if cutoff.IsZero() || strings.TrimSpace(timestamp) == "" {
			return true
		}
		parsed, err := time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			return true
		}
		return !parsed.Before(cutoff)
	}
	for id, run := range prior.Runs {
		if inWindow(nativeText(run["createdAt"])) {
			merged.Runs[id] = maps.Clone(run)
		}
	}
	for id, run := range incoming.Runs {
		if !inWindow(nativeText(run["createdAt"])) {
			continue
		}
		previous := merged.Runs[id]
		if previous == nil || nativeTimestamp(run["updatedAt"]) >= nativeTimestamp(previous["updatedAt"]) {
			merged.Runs[id] = maps.Clone(run)
		}
	}
	for id, record := range prior.Enriched {
		if inWindow(nativeText(record["created_at"])) {
			merged.Enriched[id] = maps.Clone(record)
		}
	}
	safeOutputsByRun := map[string][]map[string]any{}
	safeOutputOrder := []string{}
	addSafeOutputs := func(items []map[string]any) {
		for _, item := range items {
			id := nativeScalar(item["run_id"])
			if merged.Enriched[id] == nil {
				continue
			}
			if _, seen := safeOutputsByRun[id]; !seen {
				safeOutputOrder = append(safeOutputOrder, id)
			}
			safeOutputsByRun[id] = append(safeOutputsByRun[id], item)
		}
	}
	addSafeOutputs(prior.SafeOutputs)

	incomingSafeOutputs := map[string][]map[string]any{}
	for _, item := range incoming.SafeOutputs {
		id := nativeScalar(item["run_id"])
		incomingSafeOutputs[id] = append(incomingSafeOutputs[id], item)
	}
	for id, record := range incoming.Enriched {
		if !inWindow(nativeText(record["created_at"])) {
			continue
		}
		old := merged.Enriched[id]
		if old == nil ||
			nativeScalar(record["run_attempt"]) != nativeScalar(old["run_attempt"]) ||
			nativeTimestamp(record["updated_at"]) >= nativeTimestamp(old["updated_at"]) {
			merged.Enriched[id] = maps.Clone(record)
			if _, seen := safeOutputsByRun[id]; !seen && len(incomingSafeOutputs[id]) > 0 {
				safeOutputOrder = append(safeOutputOrder, id)
			}
			safeOutputsByRun[id] = incomingSafeOutputs[id]
		}
	}
	for id, record := range streamed {
		if !inWindow(nativeText(record["created_at"])) {
			continue
		}
		previous := merged.Enriched[id]
		if nativeScalar(previous["run_attempt"]) != nativeScalar(record["run_attempt"]) {
			previous = nil
		}
		combined := maps.Clone(previous)
		if combined == nil {
			combined = map[string]any{}
		}
		maps.Copy(combined, record)
		if _, hasCoverage := record["aic_coverage"]; hasCoverage {
			// Treat aic_coverage and aic as a pair so an incoming coverage
			// declaration never inherits stale cached aic when aic is omitted.
			if _, hasAIC := record["aic"]; !hasAIC {
				delete(combined, "aic")
			}
		} else if _, hasAIC := record["aic"]; hasAIC {
			delete(combined, "aic_coverage")
		} else if _, hasUsage := record["token_usage_summary"]; hasUsage {
			if _, hadCoverage := combined["aic_coverage"]; hadCoverage {
				delete(combined, "aic")
			}
			delete(combined, "aic_coverage")
		}
		merged.Enriched[id] = combined
	}
	for _, id := range safeOutputOrder {
		if merged.Enriched[id] == nil {
			continue
		}
		merged.SafeOutputs = append(merged.SafeOutputs, safeOutputsByRun[id]...)
	}
	return merged
}

func writeDashboardLogCache(filename, repository string, cached dashboardCachedLogs) (err error) {
	if len(cached.Enriched) > dashboardRetainedRunBudget || len(cached.Runs) > dashboardRetainedRunBudget {
		return errors.New("gh-aw cache exceeds the retained run budget")
	}
	if len(cached.SafeOutputs) > dashboardRetainedRunBudget {
		return errors.New("gh-aw cache exceeds the retained safe-output budget")
	}
	file, err := os.CreateTemp(filepath.Dir(filename), ".dashboard-cache-*.jsonl")
	if err != nil {
		return err
	}
	name := file.Name()
	defer func() {
		if removeErr := os.Remove(name); !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	writer := bufio.NewWriter(file)
	totalBytes := 0
	writeEnvelope := func(envelope map[string]any) error {
		encoded, err := json.Marshal(envelope)
		if err != nil {
			return err
		}
		if len(encoded)+1 > dashboardLogCacheMaxLineBytes {
			return errors.New("gh-aw JSONL cache envelope exceeds the 4 MiB line budget")
		}
		totalBytes += len(encoded) + 1
		if totalBytes > 256<<20 {
			return errors.New("gh-aw JSONL cache exceeds the 256 MiB collection budget")
		}
		if _, err := writer.Write(encoded); err != nil {
			return err
		}
		return writer.WriteByte('\n')
	}
	if len(cached.Runs) > 0 {
		runIDs := make([]string, 0, len(cached.Runs))
		for id := range cached.Runs {
			runIDs = append(runIDs, id)
		}
		slices.Sort(runIDs)
		request := map[string]any{"host": "github.com", "repository": repository}
		// Keep each workflow_runs envelope strictly under the reader's 4 MiB
		// line scanner limit by chunking payloads as serialized bytes grow.
		const runChunkLimit = dashboardLogCacheMaxLineBytes - (64 << 10)
		var chunk []map[string]any
		chunkBytes := 0
		flushRuns := func() error {
			if len(chunk) == 0 {
				return nil
			}
			err := writeEnvelope(map[string]any{
				"schema_version": 8,
				"kind":           "workflow_runs",
				"request":        request,
				"payload":        chunk,
			})
			chunk = nil
			chunkBytes = 0
			return err
		}
		for _, id := range runIDs {
			run := cached.Runs[id]
			encodedRun, err := json.Marshal(run)
			if err != nil {
				_ = file.Close()
				return err
			}
			if len(chunk) > 0 && chunkBytes+len(encodedRun)+1 > runChunkLimit {
				if err := flushRuns(); err != nil {
					_ = file.Close()
					return err
				}
			}
			chunk = append(chunk, run)
			chunkBytes += len(encodedRun) + 1
		}
		if err := flushRuns(); err != nil {
			_ = file.Close()
			return err
		}
	}
	safeOutputsByRun := map[string][]map[string]any{}
	for _, item := range cached.SafeOutputs {
		id := nativeScalar(item["run_id"])
		safeOutputsByRun[id] = append(safeOutputsByRun[id], item)
	}
	ids := make([]string, 0, len(cached.Enriched))
	for id := range cached.Enriched {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if err := writeEnvelope(map[string]any{
			"schema_version": 8,
			"kind":           "run",
			"run":            cached.Enriched[id],
		}); err != nil {
			_ = file.Close()
			return err
		}
		for _, item := range safeOutputsByRun[id] {
			if err := writeEnvelope(map[string]any{
				"schema_version": 8,
				"kind":           "safe_output_item",
				"safe_output":    item,
			}); err != nil {
				_ = file.Close()
				return err
			}
		}
	}
	if err := errors.Join(writer.Flush(), file.Chmod(0o600), file.Close()); err != nil {
		return err
	}
	return os.Rename(name, filename)
}

func pruneExpiredDashboardRuns(managedDir string, retainedRunIDs map[string]bool, expireBefore time.Time) {
	entries, err := os.ReadDir(managedDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "run-") {
			continue
		}
		id := strings.TrimPrefix(entry.Name(), "run-")
		if retainedRunIDs[id] {
			continue
		}
		if info, err := entry.Info(); err == nil && info.ModTime().Before(expireBefore) {
			_ = os.RemoveAll(filepath.Join(managedDir, entry.Name()))
		}
	}
}

// dashboardRunNotExecuted reports runs whose jobs never ran: skipped
// activations and runs held for approval. They carry no agent evidence and
// would otherwise crowd executed runs out of each bounded page.
func dashboardRunNotExecuted(run map[string]any) bool {
	switch strings.ToLower(nativeText(run["conclusion"])) {
	case "skipped", "action_required":
		return true
	}
	switch strings.ToLower(nativeText(run["status"])) {
	case "waiting", "action_required":
		return true
	}
	return false
}

func mergeDashboardCachedRuns(runs []map[string]any, workflows []dashboardWorkflow, cached dashboardCachedLogs, limit int) []map[string]any {
	paths := map[string]int64{}
	for _, workflow := range workflows {
		paths[strings.ToLower(workflow.Path)] = workflow.ID
	}
	seen := map[string]bool{}
	for index, run := range runs {
		id := nativeScalar(run["databaseId"])
		seen[id] = true
		if fresh := cached.Runs[id]; fresh != nil && nativeTimestamp(fresh["updatedAt"]) >= nativeTimestamp(run["updatedAt"]) {
			runs[index] = mergeDashboardRunListing(run, fresh)
		}
	}
	ids := make([]string, 0, len(cached.Enriched))
	for id := range cached.Enriched {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(left, right string) int {
		order := strings.Compare(nativeText(cached.Enriched[right]["created_at"]), nativeText(cached.Enriched[left]["created_at"]))
		if order == 0 {
			order = strings.Compare(left, right)
		}
		return order
	})
	for _, id := range ids[:min(limit, len(ids))] {
		if seen[id] {
			continue
		}
		enriched := cached.Enriched[id]
		workflowID := paths[strings.ToLower(nativeText(enriched["workflow_path"]))]
		if workflowID <= 0 {
			continue
		}
		run := map[string]any{"databaseId": id, "workflowDatabaseId": workflowID}
		for from, to := range map[string]string{
			"created_at": "createdAt", "updated_at": "updatedAt", "started_at": "startedAt",
			"run_attempt": "attempt", "display_title": "displayTitle", "branch": "headBranch",
			"head_sha": "headSha", "status": "status", "conclusion": "conclusion", "event": "event", "url": "url",
		} {
			if value, ok := enriched[from]; ok {
				run[to] = value
			}
		}
		if fresh := cached.Runs[id]; fresh != nil {
			run = mergeDashboardRunListing(run, fresh)
		}
		runs = append(runs, run)
	}
	return runs
}

func mergeDashboardRunListing(run, fresh map[string]any) map[string]any {
	merged := make(map[string]any, len(run)+len(fresh))
	for key, value := range run {
		merged[key] = value
	}
	if fresh["attempt"] != nil && nativeScalar(fresh["attempt"]) != nativeScalar(run["attempt"]) {
		for _, key := range []string{"startedAt", "status", "conclusion", "updatedAt"} {
			delete(merged, key)
		}
	}
	for key, value := range fresh {
		merged[key] = value
	}
	merged["workflowDatabaseId"] = run["workflowDatabaseId"]
	return merged
}

func dashboardCoordinate(value string) string {
	// Canonical coordinate IDs use JavaScript encodeURIComponent, not form encoding.
	var result strings.Builder
	for _, char := range []byte(strings.ToLower(value)) {
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || strings.ContainsRune("-_.!~*'()", rune(char)) {
			result.WriteByte(char)
		} else {
			_, _ = fmt.Fprintf(&result, "%%%02X", char)
		}
	}
	return result.String()
}

// collectDashboardAgenticWorkflows asks gh-aw which workflows in the repository
// are agentic workflows; the result carries IDs only, never source provenance.
func collectDashboardAgenticWorkflows(ctx context.Context, repository string, gh ghExecutor) (map[string]bool, error) {
	// gh aw list accepts only owner/repo, so an ambient GH_HOST would silently
	// change the queried host; fail closed instead of widening scope.
	if host := strings.TrimSpace(os.Getenv("GH_HOST")); host != "" && !strings.EqualFold(host, "github.com") {
		return nil, errors.New("gh aw list cannot be pinned to github.com while GH_HOST names another host")
	}
	raw, _, err := gh(ctx, "aw", "list", "--repo", repository, "--json")
	if err != nil {
		return nil, err
	}
	var listed []struct {
		Workflow string `json:"workflow"`
	}
	if err := json.Unmarshal([]byte(raw), &listed); err != nil || listed == nil {
		return nil, errors.New("gh aw list did not return a valid workflow list")
	}
	result := make(map[string]bool, len(listed))
	for _, entry := range listed {
		id := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(entry.Workflow), ".md"))
		if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
			return nil, errors.New("gh aw list returned an invalid workflow identity")
		}
		result[id] = true
	}
	return result, nil
}

func projectDashboardEvidence(evidence []dashboardRepositoryEvidence, cutoff, now time.Time) (map[string][]map[string]any, error) {
	batch := map[string][]map[string]any{"campaigns": {}, "repositories": {}, "workflows": {}, "runs": {}}
	observed := now.Format(time.RFC3339Nano)
	for _, source := range evidence {
		parts := strings.Split(source.Repository, "/")
		if len(parts) != 2 {
			return nil, errors.New("invalid repository evidence identity")
		}
		repositoryID := "repository:" + dashboardCoordinate(source.Repository)
		repository := map[string]any{
			"id": repositoryID, "githubId": source.GithubID, "owner": parts[0], "name": parts[1], "observedAt": observed,
			"provenance":      map[string]any{"source": "local-dashboard", "sourceId": source.Repository, "observedAt": observed},
			"workQueueStatus": "unavailable",
		}
		if queue := source.Queue; queue != nil {
			repository["workQueueStatus"] = "observed"
			repository["workQueueItems"] = queue.Items
			repository["workQueueClaims"] = queue.Claims
			repository["workQueueFinished"] = queue.Finished
			repository["workQueueTimed"] = queue.Timed
			repository["workQueueWaitSeconds"] = queue.WaitSeconds
			repository["workQueueProcessingSeconds"] = queue.ProcessingSeconds
		}
		batch["repositories"] = append(batch["repositories"], repository)
		membership := map[string]dashboardCampaign{}
		for _, campaign := range source.Campaigns {
			record := map[string]any{
				"id": dashboardCampaignID(campaign.Slug), "slug": campaign.Slug, "name": campaign.Name,
				"workerCount": len(campaign.Roles) - 1, "observedAt": observed,
				"provenance": map[string]any{"source": "local-dashboard", "sourceId": campaign.Slug + "/cao.json", "observedAt": observed},
			}
			if campaign.Description != "" {
				record["description"] = campaign.Description
			}
			if campaign.Icon != "" {
				record["icon"] = campaign.Icon
			}
			if campaign.Mode != "" {
				record["mode"] = campaign.Mode
			}
			batch["campaigns"] = append(batch["campaigns"], record)
			for workflow := range campaign.Roles {
				membership[workflow] = campaign
			}
		}
		workflows := map[string]dashboardWorkflow{}
		for _, workflow := range source.Workflows {
			if !strings.HasPrefix(workflow.Path, ".github/workflows/") || !strings.HasSuffix(workflow.Path, ".lock.yml") {
				continue
			}
			if workflow.ID <= 0 || workflow.Name == "" || strings.Contains(workflow.Path, "..") {
				return nil, errors.New("workflow inventory contains an invalid agentic workflow identity")
			}
			workflows[strconv.FormatInt(workflow.ID, 10)] = workflow
			path := strings.TrimSuffix(strings.ToLower(workflow.Path), ".lock.yml") + ".md"
			record := map[string]any{
				"id": "workflow:" + dashboardCoordinate(source.Repository+":"+path), "repositoryId": repositoryID,
				"githubId": strconv.FormatInt(workflow.ID, 10), "name": workflow.Name, "path": path, "state": workflow.State, "observedAt": observed,
				"organizationLink": "https://github.com/" + parts[0],
				"repositoryLink":   "https://github.com/" + source.Repository,
				"workflowLink":     "https://github.com/" + source.Repository + "/actions/workflows/" + filepath.Base(workflow.Path),
				"provenance":       map[string]any{"source": "local-dashboard", "sourceId": workflow.Path, "observedAt": observed},
			}
			// gh aw list exposes no source provenance, so sourceKind stays unset (unknown).
			id := strings.TrimSuffix(filepath.Base(path), ".md")
			if campaign, member := membership[id]; member {
				record["role"], record["campaignId"] = campaign.Roles[id], dashboardCampaignID(campaign.Slug)
			} else if source.AgenticWorkflows[id] {
				record["role"] = "standalone"
			}
			batch["workflows"] = append(batch["workflows"], record)
		}
		for _, raw := range source.Runs {
			workflow, exists := workflows[nativeScalar(raw["workflowDatabaseId"])]
			if !exists {
				continue
			}
			id := nativeScalar(raw["databaseId"])
			created, err := time.Parse(time.RFC3339Nano, nativeText(raw["createdAt"]))
			if err != nil || !dashboardRunID.MatchString(id) {
				return nil, errors.New("GitHub run has an invalid identity or creation time")
			}
			if created.Before(cutoff) || created.After(now) {
				continue
			}
			path := strings.TrimSuffix(strings.ToLower(workflow.Path), ".lock.yml") + ".md"
			attempt, attemptErr := strconv.Atoi(nativeScalar(raw["attempt"]))
			if attemptErr != nil || attempt < 1 {
				return nil, errors.New("GitHub run has an invalid attempt")
			}
			run := map[string]any{
				"id": "github:run:" + source.Repository + ":" + id, "githubRunId": id, "attempt": attempt,
				"repositoryId": repositoryID, "workflowId": "workflow:" + dashboardCoordinate(source.Repository+":"+path),
				"owner": parts[0], "repository": parts[1], "repositoryFullName": source.Repository,
				"workflowPath": path, "observedAt": observed,
				"organizationLink": "https://github.com/" + parts[0],
				"repositoryLink":   "https://github.com/" + source.Repository,
				"workflowLink":     "https://github.com/" + source.Repository + "/actions/workflows/" + filepath.Base(workflow.Path),
				"provenance":       map[string]any{"source": "local-dashboard", "sourceId": "run:" + id, "observedAt": observed},
			}
			for from, to := range map[string]string{
				"displayTitle": "title", "headBranch": "branch", "headSha": "headSha", "createdAt": "createdAt",
				"startedAt": "startedAt", "updatedAt": "updatedAt", "url": "runLink",
				"status": "status", "conclusion": "conclusion", "event": "event",
			} {
				if value, ok := raw[from]; ok {
					run[to] = value
				}
			}
			if raw["status"] == "completed" {
				run["completedAt"] = raw["updatedAt"]
			}
			batch["runs"] = append(batch["runs"], run)
		}
	}
	return batch, nil
}
