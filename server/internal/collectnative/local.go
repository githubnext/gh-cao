package collectnative

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/internal/dashboardquery"

	"github.com/githubnext/gh-cao/server/internal/model"
)

// LocalFile is one trusted local gh-aw artifact already scoped to its run.
type LocalFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// LocalArtifacts are the selected run's downloaded gh-aw artifact files.
type LocalArtifacts struct {
	Run struct {
		GithubRunID any `json:"githubRunId"`
		Attempt     any `json:"attempt"`
	} `json:"run"`
	Files []LocalFile `json:"files"`
}

// LocalInput is the CLI's bounded gh-aw cache selection: schema 5 run and
// safe_output_item envelopes plus optional per-run artifact files.
type LocalInput struct {
	JSONL      string           `json:"jsonl"`
	Artifacts  []LocalArtifacts `json:"artifacts"`
	LineOffset int              `json:"lineOffset,omitempty"`
}

type localRun struct {
	fields   map[string]any
	identity Identity
	items    []any
	gaps     []string
	line     int
}

// HydrateLocal projects locally acquired gh-aw evidence through the same
// native session, artifact, canonical and declarative routing projection as
// hosted collection. It never reads files, the network or a database.
func HydrateLocal(ctx context.Context, input LocalInput, published time.Time, limits Limits) (map[string][]model.Row, error) {
	collections, runCount, err := ProjectLocal(ctx, input, published, limits)
	if err != nil {
		return nil, err
	}
	return ConvergeLocal(collections, runCount, limits)
}

// ProjectLocal projects one bounded local chunk without running cross-run
// canonical convergence, preserving repository-wide envelope line positions via
// input.LineOffset so multiple chunks can converge once into the exact result
// of single-batch HydrateLocal.
func ProjectLocal(ctx context.Context, input LocalInput, published time.Time, limits Limits) (map[string][]model.Row, int, error) {
	limits = limits.defaults()
	if input.LineOffset < 0 {
		return nil, 0, ErrIdentity
	}
	runs, err := localEnvelopes(ctx, input.JSONL, input.LineOffset, limits)
	if err != nil {
		return nil, 0, err
	}
	byID := map[string]*localRun{}
	for _, run := range runs {
		byID[strconv.FormatInt(run.identity.RunID, 10)] = run
	}
	artifacts := map[string]LocalArtifacts{}
	for _, artifact := range input.Artifacts {
		id := scalar(jsonNumber(artifact.Run.GithubRunID))
		if byID[id] == nil {
			return nil, 0, errors.New("local artifacts have no selected parent run")
		}
		attempt, err := strconv.Atoi(scalar(jsonNumber(artifact.Run.Attempt)))
		if err != nil || attempt != byID[id].identity.Attempt {
			return nil, 0, errors.New("local artifacts do not match the selected run attempt")
		}
		if _, duplicate := artifacts[id]; duplicate {
			return nil, 0, errors.New("ambiguous local artifacts for one run")
		}
		artifacts[id] = artifact
	}
	collections := map[string][]model.Row{}
	for _, run := range runs {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		id := strconv.FormatInt(run.identity.RunID, 10)
		if artifact, present := artifacts[id]; present {
			if err := localArtifacts(ctx, run, artifact, limits); err != nil {
				return nil, 0, err
			}
		} else {
			run.markUnsupportedAuditEngine()
		}
		localSafeOutputs(run)
		evidence := Evidence{Version: 1, Identity: run.identity, Run: run.fields, Gaps: run.gaps}
		projection, err := projectCanonical(ctx, evidence, published, limits, run.line)
		if err != nil {
			return nil, 0, fmt.Errorf("project local run %s: %w", id, err)
		}
		if err := LocalRouting(ctx, &projection); err != nil {
			return nil, 0, err
		}
		for collection, rows := range projection.Collections {
			collections[collection] = append(collections[collection], rows...)
		}
	}
	return collections, len(runs), ctx.Err()
}

func (run *localRun) markUnsupportedAuditEngine() bool {
	engine, ok := run.fields["engine_id"].(string)
	if !ok || validateAuditEngine(engine) == nil {
		return false
	}
	run.gaps = []string{"unsupported-audit-engine"}
	return true
}

// ConvergeLocal runs canonical record convergence once across all projected
// local chunks and enforces the per-run output entry bound.
func ConvergeLocal(collections map[string][]model.Row, runCount int, limits Limits) (map[string][]model.Row, error) {
	limits = limits.defaults()
	converged := make(map[string][]model.Row, len(collections))
	total := 0
	for collection, rows := range collections {
		merged := convergeRecords(collection, rows)
		converged[collection] = merged
		total += len(merged)
	}
	if total > limits.Entries*max(1, runCount) {
		return nil, ErrCapacity
	}
	return converged, nil
}

func jsonNumber(value any) any {
	switch value := value.(type) {
	case float64:
		return json.Number(strconv.FormatFloat(value, 'f', -1, 64))
	case int:
		return json.Number(strconv.Itoa(value))
	case int64:
		return json.Number(strconv.FormatInt(value, 10))
	}
	return value
}

func localEnvelopes(ctx context.Context, content string, lineOffset int, limits Limits) ([]*localRun, error) {
	if len(content) > limits.Bytes {
		return nil, ErrCapacity
	}
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, min(4096, limits.LineBytes)), limits.LineBytes)
	runs := []*localRun{}
	byID := map[string]*localRun{}
	items := []map[string]any{}
	lineNumber := lineOffset
	for scanner.Scan() {
		lineNumber++
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		if len(runs)+len(items) >= limits.Entries {
			return nil, ErrCapacity
		}
		var envelope map[string]any
		if err := decode(line, &envelope); err != nil || envelope == nil {
			return nil, errors.New("invalid local gh-aw JSONL")
		}
		if scalar(envelope["schema_version"]) != "5" {
			return nil, errors.New("unsupported local gh-aw JSONL schema version")
		}
		switch envelope["kind"] {
		case "run":
			fields := object(envelope["run"])
			if fields == nil {
				return nil, errors.New("invalid local gh-aw run envelope")
			}
			runID, err := strconv.ParseInt(scalar(fields["run_id"]), 10, 64)
			if err != nil {
				return nil, ErrIdentity
			}
			attempt, err := strconv.Atoi(scalar(first(fields["run_attempt"], json.Number("1"))))
			if err != nil {
				return nil, ErrIdentity
			}
			identity := Identity{Repository: repositoryOf(fields), InstallationID: 1, RunID: runID, Attempt: attempt}
			if identity.Validate() != nil {
				return nil, ErrIdentity
			}
			fields["repository"], fields["organization"] = identity.Repository, strings.Split(identity.Repository, "/")[0]
			key := strconv.FormatInt(runID, 10)
			if byID[key] != nil {
				return nil, errors.New("duplicate local gh-aw run envelope")
			}
			run := &localRun{fields: fields, identity: identity, line: lineNumber}
			byID[key] = run
			runs = append(runs, run)
		case "safe_output_item":
			item := object(envelope["safe_output"])
			if item == nil {
				return nil, errors.New("invalid local gh-aw safe output envelope")
			}
			if item["sessionPayloadRef"] == nil {
				item["sessionPayloadRef"] = fmt.Sprintf("gh-aw-logs-shards#L%d", lineNumber)
			}
			items = append(items, item)
		}
	}
	if err := scanner.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, ErrCapacity
		}
		return nil, err
	}
	for _, item := range items {
		if run := byID[scalar(item["run_id"])]; run != nil {
			run.items = append(run.items, item)
		}
	}
	return runs, nil
}

func localArtifacts(ctx context.Context, run *localRun, artifact LocalArtifacts, limits Limits) error {
	files := map[string][]byte{}
	bytesUsed := 0
	for _, file := range artifact.Files {
		name := strings.ReplaceAll(file.Path, "\\", "/")
		if name == "" || path.Clean(name) != name || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") {
			return ErrIdentity
		}
		if _, duplicate := files[name]; duplicate {
			return errors.New("ambiguous local artifact evidence")
		}
		bytesUsed += len(file.Content)
		if bytesUsed > limits.Bytes {
			return ErrCapacity
		}
		files[name] = []byte(file.Content)
	}
	var session map[string]any
	sessions := candidates(files, "aw_session.jsonl")
	if len(sessions) > 1 {
		return errors.New("multiple unified sessions found for one run")
	}
	if len(sessions) == 1 {
		projected, _, err := ProjectSession(ctx, files[sessions[0]], sessions[0], run.identity, limits)
		if err != nil {
			return fmt.Errorf("project unified session: %w", err)
		}
		session = projected
	}
	if err := supplementArtifacts(run.fields, session, files, run.identity); err != nil {
		return err
	}
	// Skip the optional audit for unsupported compact sessions only. Explicit
	// audit metadata and agent reports keep the default audit path.
	skipped := session != nil && len(candidates(files, "aw_info.json")) == 0 &&
		len(candidates(files, "agent_output.json")) == 0 && run.markUnsupportedAuditEngine()
	if !skipped {
		if _, err := enrichAudit(ctx, run.fields, files, run.identity, limits); err != nil {
			return err
		}
	}
	if session != nil {
		run.fields["cao_unified_session"] = session
	}
	return nil
}

// Explicit safe-output items supersede nested run items; a unified session's
// items remain authoritative but keep explicitly observed GitHub issue status.
func localSafeOutputs(run *localRun) {
	if len(run.items) == 0 {
		return
	}
	explicit := make([]any, 0, len(run.items))
	for _, candidate := range run.items {
		item := map[string]any{}
		merge(item, object(candidate))
		explicit = append(explicit, item)
	}
	session := object(object(run.fields["cao_unified_session"])["run"])
	if outputs, ok := session["safe_outputs"].([]any); ok {
		for index, candidate := range outputs {
			output := object(candidate)
			for _, value := range explicit {
				existing := object(value)
				if existing["url"] == output["url"] {
					if status, present := existing["github_issue_status"]; present && status != nil && status != false && status != "" {
						copy := map[string]any{}
						merge(copy, output)
						copy["github_issue_status"] = status
						outputs[index] = copy
					}
					break
				}
			}
		}
		return
	}
	run.fields["safe_outputs"] = explicit
}

// LocalRouting evaluates the authoritative routing aggregate with the
// in-memory Dashboard Language engine, then removes ingestion-only fields.
func LocalRouting(ctx context.Context, projection *Projection) error {
	audits := projection.Collections["audits"]
	if !slices.ContainsFunc(audits, func(row model.Row) bool { return row["type"] == "session.format" }) {
		return nil
	}
	contract, err := CanonicalContract()
	if err != nil {
		return err
	}
	var raw struct {
		Queries []map[string]any `json:"queries"`
	}
	if err := json.Unmarshal(projectionContract, &raw); err != nil {
		return err
	}
	definitions := map[string]map[string]any{}
	for _, definition := range raw.Queries {
		definitions[text(definition["name"])] = definition
	}
	runs, err := rows(projection.Collections["runs"])
	if err != nil {
		return err
	}
	auditRows, err := rows(audits)
	if err != nil {
		return err
	}
	sources := map[string][]map[string]any{"$runs": runs, "$audits": auditRows}
	evaluator := dashboardquery.NewEvaluator(ctx)
	resolving := map[string]bool{}
	var load func(string) ([]map[string]any, error)
	load = func(name string) ([]map[string]any, error) {
		if result, present := sources[name]; present {
			return result, nil
		}
		definition := definitions[name]
		if definition == nil || resolving[name] {
			return nil, fmt.Errorf("routing source %q is unavailable", name)
		}
		resolving[name] = true
		result, err := evaluator.Execute(definition, load)
		resolving[name] = false
		if err != nil {
			return nil, err
		}
		sources[name] = result
		return result, nil
	}
	result, err := load("routing-ingestion-aggregate")
	if err != nil {
		return fmt.Errorf("local declarative routing projection: %w", err)
	}
	if len(result) > 1 || len(result) == 1 && result[0]["canonical-run-id"] != projection.RunID {
		return errors.New("routing aggregate has no unique owning local run")
	}
	if len(result) == 1 {
		run := projection.Collections["runs"][0]
		run["routingAggregateVersion"] = 1
		for field, input := range contract.RoutingFields {
			run[field] = result[0][input]
		}
	}
	for _, row := range audits {
		for _, field := range contract.Transient {
			delete(row, field)
		}
	}
	return nil
}

// The in-memory engine consumes plain JSON values, not decoder numbers.
func rows(values []model.Row) ([]map[string]any, error) {
	content, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	var result []map[string]any
	return result, json.Unmarshal(content, &result)
}
