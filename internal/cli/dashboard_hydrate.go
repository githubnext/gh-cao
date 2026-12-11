package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/localprojection"
)

func publishDashboardEvidence(ctx context.Context, repositories []string, cache string, options dashboardOptions, evidence []dashboardRepositoryEvidence, state dashboardIngestion, now time.Time) error {
	start := time.Now()
	batch, err := projectDashboardEvidence(evidence, now.Add(-options.window), now)
	if err != nil {
		return err
	}
	if options.onSessionArchiveRuns != nil {
		for _, source := range evidence {
			options.onSessionArchiveRuns(source, batch["runs"])
		}
	}
	batch, err = hydrateDashboardEvidence(ctx, evidence, batch)
	options.timings.record("normalization", start)
	if err != nil {
		return err
	}
	counts := map[string]int{}
	for store, rows := range batch {
		counts[store] = len(rows)
	}
	state.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	state.Message = "Streaming collected run evidence; history and artifact coverage remain partial."
	checkpoint, err := dashboardIngestionRecord(state)
	if err != nil {
		return err
	}
	batch["transactions"] = []map[string]any{dashboardObservationMetadata(repositories, options, now, counts), checkpoint}
	if options.onRunBundles != nil {
		bundles, err := dashboardRunBundles(batch, time.Now())
		if err != nil {
			return err
		}
		start := time.Now()
		if err := writeDashboardSnapshotWithBundles(ctx, cache, batch, true, bundles); err != nil {
			return err
		}
		options.timings.record("snapshot", start)
		if options.timings != nil {
			options.timings.publications++
		}
		return options.onRunBundles()
	}
	if err := options.publishSnapshot(ctx, cache, batch); err != nil {
		return err
	}
	if options.onPublished != nil {
		return options.onPublished()
	}
	return nil
}

const (
	dashboardMaxRunJSONLBytes    = 32 << 20
	dashboardMaxRunArtifactBytes = 32 << 20
)

var (
	dashboardHydrationChunkJSONLBytes    = dashboardMaxRunJSONLBytes
	dashboardHydrationChunkArtifactBytes = dashboardMaxRunArtifactBytes
)

func hydrateDashboardEvidence(ctx context.Context, evidence []dashboardRepositoryEvidence, batch map[string][]map[string]any) (map[string][]map[string]any, error) {
	result := map[string][]map[string]any{}
	indexes := map[string]map[string]int{}
	for store, rows := range batch {
		result[store] = append(result[store], rows...)
		indexes[store] = map[string]int{}
		for index, row := range rows {
			indexes[store][nativeText(row["id"])] = index
		}
	}
	result["runs"] = nil
	indexes["runs"] = map[string]int{}
	published := time.Now()
	for _, source := range evidence {
		repoRuns := make([]map[string]any, 0, len(batch["runs"]))
		selected := map[string]int{}
		base := map[string]map[string]any{}
		for _, run := range batch["runs"] {
			if run["repositoryFullName"] != source.Repository {
				continue
			}
			repoRuns = append(repoRuns, run)
			selected[nativeScalar(run["githubRunId"])] = int(nativeNumber(run["attempt"]))
			base[nativeText(run["id"])] = run
		}
		if len(repoRuns) == 0 {
			continue
		}
		normalized, err := hydrateDashboardRepository(ctx, source, repoRuns, selected, published)
		if err != nil {
			return nil, err
		}
		for store, rows := range normalized {
			if indexes[store] == nil {
				indexes[store] = map[string]int{}
			}
			for _, row := range rows {
				id := nativeText(row["id"])
				if id == "" {
					return nil, errors.New("normalizer emitted a missing canonical identity")
				}
				index, present := indexes[store][id]
				if store == "repositories" || store == "workflows" {
					if !present {
						return nil, errors.New("normalizer emitted inventory outside selected repositories")
					}
					for key, value := range row {
						if _, present := result[store][index][key]; !present {
							result[store][index][key] = value
						}
					}
					continue
				}
				if store == "issues" && nativeText(row["owner"])+"/"+nativeText(row["repository"]) != source.Repository {
					continue
				}
				if store == "runs" {
					fresh := base[nativeText(row["id"])]
					if fresh == nil {
						return nil, errors.New("normalizer emitted a run outside selected observations")
					}
					for key, value := range fresh {
						if key != "provenance" && key != "observedAt" {
							row[key] = value
						}
					}
				}
				if !present {
					indexes[store][id] = len(result[store])
					result[store] = append(result[store], row)
				} else if !reflect.DeepEqual(result[store][index], row) {
					return nil, fmt.Errorf("conflicting canonical %s identity across repository observations", store)
				}
			}
		}
	}
	return result, nil
}

func hydrateDashboardRepository(ctx context.Context, source dashboardRepositoryEvidence, repoRuns []map[string]any, selected map[string]int, published time.Time) (map[string][]map[string]any, error) {
	workflows := map[string]dashboardWorkflow{}
	for _, workflow := range source.Workflows {
		workflows[strconv.FormatInt(workflow.ID, 10)] = workflow
	}
	rawByID := map[string]map[string]any{}
	for _, raw := range source.Runs {
		rawByID[nativeScalar(raw["databaseId"])] = raw
	}
	// Index each matching safe-output item with its repository-wide envelope
	// line so chunked projection emits identical payload references without
	// buffering serialized envelopes across the whole repository upfront.
	type indexedSafeOutput struct {
		item map[string]any
		line int
	}
	safeOutputsByRun := map[string][]indexedSafeOutput{}
	itemLine := len(repoRuns)
	for _, item := range source.SafeOutputs {
		runID := nativeScalar(item["run_id"])
		attempt, exists := selected[runID]
		if !exists || !dashboardSafeOutputMatchesAttempt(item, source.Enriched[runID], attempt) {
			continue
		}
		itemLine++
		safeOutputsByRun[runID] = append(safeOutputsByRun[runID], indexedSafeOutput{item: item, line: itemLine})
	}

	hydrator := localprojection.NewHydrator(published)
	var chunkRunLines, chunkItemLines [][]byte
	var chunkArtifacts []localprojection.Artifact
	chunkJSONLBytes, chunkArtifactBytes, lineOffset := 0, 0, 0
	flush := func() error {
		if len(chunkRunLines) == 0 {
			return nil
		}
		var jsonl strings.Builder
		jsonl.Grow(chunkJSONLBytes)
		for _, line := range chunkRunLines {
			jsonl.Write(line)
			jsonl.WriteByte('\n')
		}
		for _, line := range chunkItemLines {
			jsonl.Write(line)
			jsonl.WriteByte('\n')
		}
		if err := hydrator.Add(ctx, localprojection.Input{
			JSONL:      jsonl.String(),
			Artifacts:  chunkArtifacts,
			LineOffset: lineOffset,
		}); err != nil {
			return fmt.Errorf("native gh-aw normalization failed: %w", err)
		}
		lineOffset += len(chunkRunLines)
		chunkRunLines, chunkItemLines, chunkArtifacts = nil, nil, nil
		chunkJSONLBytes, chunkArtifactBytes = 0, 0
		return nil
	}

	owner := strings.Split(source.Repository, "/")[0]
	for _, run := range repoRuns {
		id := nativeScalar(run["githubRunId"])
		attempt := int(nativeNumber(run["attempt"]))
		raw := rawByID[id]
		workflow := workflows[nativeScalar(raw["workflowDatabaseId"])]
		enriched := source.Enriched[id]
		matching := enriched != nil && nativeScalar(enriched["run_attempt"]) == strconv.Itoa(attempt)
		value := map[string]any{}
		if matching {
			for key, field := range enriched {
				value[key] = field
			}
			adaptDashboardRunPayload(value)
		}
		for from, to := range map[string]string{
			"createdAt": "created_at", "startedAt": "started_at", "updatedAt": "updated_at",
			"status": "status", "conclusion": "conclusion", "event": "event", "url": "url",
			"displayTitle": "display_title", "headBranch": "branch", "headSha": "head_sha",
		} {
			if field, exists := raw[from]; exists {
				value[to] = field
			}
		}
		value["run_id"], value["run_attempt"] = id, strconv.Itoa(attempt)
		value["organization"] = owner
		value["repository"] = source.Repository
		value["workflow_name"], value["workflow_path"] = workflow.Name, workflow.Path
		runLine, err := json.Marshal(map[string]any{"schema_version": 5, "kind": "run", "run": value})
		if err != nil {
			return nil, err
		}
		runJSONLBytes := len(runLine) + 1
		if runJSONLBytes > dashboardMaxRunJSONLBytes {
			return nil, errors.New("selected gh-aw cache evidence exceeds the 32 MiB hydration budget")
		}
		indexedItems := safeOutputsByRun[id]
		var itemLines [][]byte
		if len(indexedItems) > 0 {
			itemLines = make([][]byte, 0, len(indexedItems))
			for _, entry := range indexedItems {
				payload := entry.item
				if payload["sessionPayloadRef"] == nil {
					payload = maps.Clone(entry.item)
					payload["sessionPayloadRef"] = fmt.Sprintf("gh-aw-logs-shards#L%d", entry.line)
				}
				content, err := json.Marshal(map[string]any{"schema_version": 5, "kind": "safe_output_item", "safe_output": payload})
				if err != nil {
					return nil, err
				}
				runJSONLBytes += len(content) + 1
				if runJSONLBytes > dashboardMaxRunJSONLBytes {
					return nil, errors.New("selected gh-aw cache evidence exceeds the 32 MiB hydration budget")
				}
				itemLines = append(itemLines, content)
			}
		}
		var files []localprojection.File
		runArtifactBytes := 0
		if matching && source.Directory != "" {
			files, err = readDashboardArtifacts(ctx, source.Directory, id, &runArtifactBytes)
			if err != nil {
				return nil, err
			}
		}
		if len(chunkRunLines) > 0 && (chunkJSONLBytes+runJSONLBytes > dashboardHydrationChunkJSONLBytes ||
			chunkArtifactBytes+runArtifactBytes > dashboardHydrationChunkArtifactBytes) {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		chunkRunLines = append(chunkRunLines, runLine)
		chunkItemLines = append(chunkItemLines, itemLines...)
		chunkJSONLBytes += runJSONLBytes
		chunkArtifactBytes += runArtifactBytes
		if len(files) > 0 {
			chunkArtifacts = append(chunkArtifacts, localprojection.Artifact{RunID: id, Attempt: attempt, Files: files})
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	normalized, err := hydrator.Finish(ctx)
	if err != nil {
		return nil, fmt.Errorf("native gh-aw normalization failed: %w", err)
	}
	return normalized, nil
}

func adaptDashboardRunPayload(value map[string]any) {
	rawCoverage, hasCoverage := value["aic_coverage"]
	delete(value, "aic_coverage")
	if !hasCoverage {
		return
	}
	coverageText, isString := rawCoverage.(string)
	coverage := strings.ToLower(strings.TrimSpace(coverageText))
	// Strip gh-aw summary AIC so explicit v8 coverage controls summary fallback
	// while independently observed unified-session artifact usage can still apply.
	if summary, ok := value["token_usage_summary"].(map[string]any); ok {
		cloned := maps.Clone(summary)
		delete(cloned, "total_aic")
		delete(cloned, "aic_found")
		if len(cloned) == 0 {
			delete(value, "token_usage_summary")
		} else {
			value["token_usage_summary"] = cloned
		}
	}
	if !isString || coverage != "available" || !dashboardFiniteNumber(value["aic"]) {
		delete(value, "aic")
	}
}

func dashboardFiniteNumber(value any) bool {
	var parsed float64
	switch value := value.(type) {
	case float64:
		parsed = value
	case json.Number:
		var err error
		if parsed, err = value.Float64(); err != nil {
			return false
		}
	default:
		return false
	}
	return !math.IsNaN(parsed) && !math.IsInf(parsed, 0)
}

func dashboardSafeOutputMatchesAttempt(item, enriched map[string]any, attempt int) bool {
	if enriched == nil || nativeScalar(enriched["run_attempt"]) != strconv.Itoa(attempt) {
		return false
	}
	if item["run_attempt"] != nil {
		return nativeScalar(item["run_attempt"]) == strconv.Itoa(attempt)
	}
	copy := make(map[string]any, len(item))
	for key, value := range item {
		if key != "run_id" {
			copy[key] = value
		}
	}
	return slices.ContainsFunc(nativeObjects(enriched["safe_outputs"]), func(nested map[string]any) bool {
		return reflect.DeepEqual(copy, nested)
	})
}

func readDashboardArtifacts(ctx context.Context, directory, id string, total *int) (files []localprojection.File, err error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	run, err := root.OpenRoot("run-" + id)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open scoped gh-aw run artifacts: %w", err)
	}
	defer func() { err = errors.Join(err, run.Close()) }()
	paths := []string{}
	entries := 0
	err = fs.WalkDir(run.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return walkErr
		}
		entries++
		if entries > 10000 {
			return errors.New("gh-aw run artifacts exceed the 10000-file inspection budget")
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return errors.New("gh-aw run artifacts must not contain symbolic links")
		}
		if !entry.IsDir() && dashboardArtifactPath(name) {
			paths = append(paths, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	unified := slices.ContainsFunc(paths, func(name string) bool { return path.Base(name) == "aw_session.jsonl" })
	for _, name := range paths {
		if unified && (path.Base(name) == "gateway.jsonl" || path.Base(name) == "rpc-messages.jsonl" ||
			strings.Contains(name, "firewall") || strings.Contains(name, "copilot-session-state")) {
			continue
		}
		file, err := run.Open(name)
		if err != nil {
			return nil, err
		}
		info, statErr := file.Stat()
		if statErr != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
			return nil, errors.Join(statErr, file.Close(), errors.New("gh-aw artifact must be a regular file within the 16 MiB budget"))
		}
		content, readErr := io.ReadAll(io.LimitReader(file, (16<<20)+1))
		if err := errors.Join(readErr, file.Close()); err != nil {
			return nil, err
		}
		*total += len(content)
		if len(content) > 16<<20 || *total > dashboardMaxRunArtifactBytes {
			return nil, errors.New("gh-aw artifacts exceed the 32 MiB per-run hydration budget")
		}
		files = append(files, localprojection.File{Path: "run-" + id + "/" + name, Content: string(content)})
	}
	return files, nil
}

func dashboardArtifactPath(name string) bool {
	switch path.Base(name) {
	case "aw_session.jsonl", "gateway.jsonl", "rpc-messages.jsonl", "evals.jsonl",
		"grader_results.json", "grader_manifest.json", "assignments.json":
		return true
	case "audit.jsonl":
		return strings.Contains(name, "firewall")
	case "events.jsonl":
		return strings.Contains(name, "copilot-session-state/")
	}
	return false
}
