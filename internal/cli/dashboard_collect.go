package cli

import (
	"bufio"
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
	Workflows  []dashboardWorkflow
	// AgenticWorkflows holds lowercase workflow IDs reported by `gh aw list`.
	AgenticWorkflows map[string]bool
	// Campaigns are declared by the local checkout of this repository only.
	Campaigns         []dashboardCampaign
	Runs              []map[string]any
	Enriched          map[string]map[string]any
	Directory         string
	StagingDirectory  string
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
			}
		}
		state.summarize(repositories, time.Now().UTC().Add(-options.window), time.Now().UTC(), options.window)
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
		cursor := dashboardHistoryRange(state.Cursors[repository], cutoff, now)
		history, nextCursor, err := collectDashboardHistory(ctx, repository, cursor, options.count, gh)
		if err != nil {
			return nil, err
		}
		history = slices.DeleteFunc(history, dashboardRunNotExecuted)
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
		backlog, err := readDashboardArtifactBacklog(cache, repository)
		if err != nil {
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
			if !isRoot && info.completed && !strings.EqualFold(nativeText(prior.Enriched[id]["status"]), "completed") {
				continue
			}
			verifiedPrior[id] = prior.Enriched[id]
		}
		// Artifacts, and the issue safe outputs inside them, follow discovery
		// through a persisted backlog so runs left by a time or quota ceiling
		// or missing verified usage bytes are retried via clean staging.
		queue := dashboardArtifactQueue(backlog, eligible, verifiedPrior, cutoff)
		// Prioritize untouched backlog runs ahead of runs already recorded for
		// the current attempt without verified usage so a newest cancelled run
		// cannot starve older runs under a small --count.
		slices.SortStableFunc(queue, func(left, right map[string]any) int {
			leftID, rightID := nativeScalar(left["databaseId"]), nativeScalar(right["databaseId"])
			leftTried := prior.Enriched[leftID] != nil && nativeScalar(prior.Enriched[leftID]["run_attempt"]) == nativeScalar(left["attempt"])
			rightTried := prior.Enriched[rightID] != nil && nativeScalar(prior.Enriched[rightID]["run_attempt"]) == nativeScalar(right["attempt"])
			switch {
			case !leftTried && rightTried:
				return -1
			case leftTried && !rightTried:
				return 1
			default:
				return 0
			}
		})
		richRuns := queue[:min(len(queue), options.count)]
		workflowIDs := dashboardObservedWorkflowIDs(workflows, richRuns)
		streamed := map[string]map[string]any{}
		attempted := map[string]bool{}
		limited := false
		var incoming dashboardCachedLogs
		if len(workflowIDs) > 0 {
			var acquireErr error
			incoming, limited, acquireErr = acquireDashboardRepositoryLogs(ctx, dashboardRepoAcquireParams{
				repositories: repositories,
				repository:   repository,
				githubID:     resolved.ID,
				cache:        cache,
				managedDir:   managedDir,
				readOnlyDir:  readOnlyDir,
				workflows:    workflows,
				agentic:      agentic,
				campaigns:    campaigns,
				richRuns:     richRuns,
				workflowIDs:  workflowIDs,
				options:      options,
				budget:       budget,
				logs:         logs,
				state:        state,
				now:          now,
				cutoff:       cutoff,
				streamed:     streamed,
				attempted:    attempted,
			})
			if acquireErr != nil {
				return nil, acquireErr
			}
		}
		// A completed, unlimited request has yielded every artifact this batch
		// can provide; only a time or quota ceiling leaves runs for retry.
		remaining := slices.DeleteFunc(slices.Clone(queue), func(run map[string]any) bool {
			id := nativeScalar(run["databaseId"])
			return attempted[id] || !limited && slices.ContainsFunc(richRuns, func(selected map[string]any) bool {
				return nativeScalar(selected["databaseId"]) == id
			})
		})
		if err := writeDashboardArtifactBacklog(cache, repository, remaining); err != nil {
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
					if _, err := promoteDashboardUsageArtifacts(ctx, readOnlyDir, managedDir, repository, id, attempt, false); err != nil {
						return nil, err
					}
				}
			}
		}
		pruneExpiredDashboardRuns(managedDir, retainedRunIDs, now.Add(-options.window-24*time.Hour))
		evidence = append(evidence, dashboardRepositoryEvidence{
			Repository: repository, Workflows: workflows, AgenticWorkflows: agentic, Campaigns: campaigns, Runs: runs, Enriched: cached.Enriched,
			Directory: managedDir, ReadOnlyDirectory: readOnlyDir, SafeOutputs: cached.SafeOutputs,
			GithubID: resolved.ID,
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
	state.summarize(repositories, cutoff, time.Now().UTC(), options.window)
	state.NextAt = time.Now().UTC().Add(dashboardNextRefresh(*state, options.refresh, time.Now())).Format(time.RFC3339)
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
		if err := json.Unmarshal(scanner.Bytes(), &envelope); err != nil {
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
	repositories []string
	repository   string
	githubID     string
	cache        string
	managedDir   string
	readOnlyDir  string
	workflows    []dashboardWorkflow
	agentic      map[string]bool
	campaigns    []dashboardCampaign
	richRuns     []map[string]any
	workflowIDs  []string
	options      dashboardOptions
	budget       *dashboardAcquisition
	logs         dashboardLogsCollector
	state        *dashboardIngestion
	now          time.Time
	cutoff       time.Time
	streamed     map[string]map[string]any
	attempted    map[string]bool
}

// acquireDashboardRepositoryLogs runs one repository's gh aw logs invocation in
// a scoped staging directory, promotes verified usage artifacts without
// redundant copies, and cleans up staging before returning.
func acquireDashboardRepositoryLogs(ctx context.Context, p dashboardRepoAcquireParams) (dashboardCachedLogs, bool, error) {
	stagingDir, err := os.MkdirTemp(filepath.Join(p.cache, "logs"), ".staging-*")
	if err != nil {
		return dashboardCachedLogs{}, false, err
	}
	defer func() { _ = os.RemoveAll(stagingDir) }()
	invocationCache := filepath.Join(stagingDir, "invocation.jsonl")
	start, end := p.now, p.cutoff
	before, after := int64(0), int64(1<<63-1)
	workflowCounts := map[string]int{}
	workflowPaths := map[string]string{}
	for _, workflow := range p.workflows {
		workflowPaths[strconv.FormatInt(workflow.ID, 10)] = workflow.Path
	}
	for _, run := range p.richRuns {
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
	selectedRun := func(record map[string]any) (map[string]any, error) {
		id := nativeScalar(record["run_id"])
		rawIndex := slices.IndexFunc(p.richRuns, func(raw map[string]any) bool {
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
		raw := p.richRuns[rawIndex]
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
	promoteOnce := func(promoteCtx context.Context, id string, attempt int) error {
		key := id + ":" + strconv.Itoa(attempt)
		if promoted[key] {
			return nil
		}
		rank, err := promoteDashboardUsageArtifacts(promoteCtx, stagingDir, p.managedDir, p.repository, id, attempt, true)
		if err != nil {
			return err
		}
		if rank > 0 {
			promoted[key] = true
		}
		return nil
	}
	onRuns := func(streamCtx context.Context, records []map[string]any) error {
		source := dashboardRepositoryEvidence{
			Repository: p.repository, Workflows: p.workflows, AgenticWorkflows: p.agentic, Campaigns: p.campaigns,
			Directory: p.managedDir, StagingDirectory: stagingDir, ReadOnlyDirectory: p.readOnlyDir,
			GithubID: p.githubID, Enriched: map[string]map[string]any{},
		}
		for _, record := range records {
			id := nativeScalar(record["run_id"])
			p.attempted[id] = true
			raw, err := selectedRun(record)
			if err != nil {
				return err
			}
			if raw == nil {
				continue
			}
			if attempt, err := strconv.Atoi(nativeScalar(raw["attempt"])); err == nil && attempt >= 1 {
				if err := promoteOnce(streamCtx, id, attempt); err != nil {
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
	if err := p.options.progress.publish("receiving", p.repository); err != nil {
		return dashboardCachedLogs{}, false, err
	}
	if err := p.budget.check(ctx, 1); err != nil && !errors.Is(err, errDashboardQuota) {
		return dashboardCachedLogs{}, false, err
	}
	limited := false
	err = p.logs(ctx, dashboardLogRequest{
		Repository: p.repository, Directory: stagingDir, Cache: invocationCache,
		StartDate: start.Format(time.RFC3339), EndDate: end.Format(time.RFC3339),
		Count:        p.options.count,
		ManagedCache: true, WorkflowIDs: p.workflowIDs,
		WorkflowCounts: workflowCounts, WorkflowPaths: workflowPaths, BeforeRunID: before + 1, AfterRunID: max(0, after-1),
		MaxAPIUsed: p.budget.ceiling, CheckQuota: p.budget.check, Limited: &limited,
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
			return dashboardCachedLogs{}, limited, err
		}
		return dashboardCachedLogs{}, limited, fmt.Errorf("gh-aw log collection failed for %s; last published evidence and history checkpoint retained: %w", p.repository, err)
	}
	if limited {
		p.state.Message = "Artifact acquisition reached its time or quota ceiling; history discovery continues with partial artifact evidence."
	}
	for _, run := range p.richRuns {
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err != nil || attempt < 1 {
			continue
		}
		if err := promoteOnce(ctx, id, attempt); err != nil {
			return dashboardCachedLogs{}, limited, err
		}
	}
	incoming, err := readDashboardLogCache(invocationCache, p.repository)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return dashboardCachedLogs{}, limited, err
	}
	return incoming, limited, nil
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
		batch["repositories"] = append(batch["repositories"], map[string]any{
			"id": repositoryID, "githubId": source.GithubID, "owner": parts[0], "name": parts[1], "observedAt": observed,
			"provenance": map[string]any{"source": "local-dashboard", "sourceId": source.Repository, "observedAt": observed},
		})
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
