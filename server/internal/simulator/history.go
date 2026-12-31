package simulator

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

// History generates identities on demand; enterprise-scale API pages do not
// allocate the complete repository/run corpus.
type History struct {
	Days       int    `json:"days"`
	RunsPerDay int    `json:"runs_per_day"`
	AsOf       string `json:"as_of"`
	// ArtifactRetentionDays overrides the public-repository default of 90 days
	// for artifacts and Actions logs, evaluated at AsOf.
	ArtifactRetentionDays int `json:"artifact_retention_days,omitempty"`
	// RerunWithoutUsageID selects one historical run whose failed first
	// attempt has usage and whose second attempt is cancelled before the agent.
	// Zero disables this fixture; it does not model a population rerun rate.
	RerunWithoutUsageID int64 `json:"rerun_without_usage_id,omitempty"`
	// RerunWithUsageID selects a run with two failed attempts, both of which
	// upload usage. Like RerunWithoutUsageID, it is opt-in, not a population rate.
	RerunWithUsageID int64 `json:"rerun_with_usage_id,omitempty"`
}

func (h History) Validate(repositories int) error {
	if repositories < 1 || repositories > maxRepositories || h.Days < 1 || h.Days > 31 || h.RunsPerDay < 1 ||
		h.RunsPerDay > 5_000_000/(repositories*h.Days) {
		return errors.New("synthetic history requires 1-31 days, positive daily runs, and at most 5000000 runs")
	}
	if h.ArtifactRetentionDays < 0 || h.ArtifactRetentionDays > defaultArtifactRetentionDays {
		return errors.New("synthetic history artifact_retention_days must be between 0 and 90 (0 uses the default)")
	}
	maxRunID := int64(repositories * h.Days * h.RunsPerDay)
	if h.RerunWithoutUsageID < 0 || h.RerunWithoutUsageID > maxRunID {
		return errors.New("synthetic history rerun_without_usage_id must refer to a historical run (0 disables it)")
	}
	if h.RerunWithUsageID < 0 || h.RerunWithUsageID > maxRunID {
		return errors.New("synthetic history rerun_with_usage_id must refer to a historical run (0 disables it)")
	}
	if h.RerunWithUsageID != 0 && h.RerunWithUsageID == h.RerunWithoutUsageID {
		return errors.New("synthetic history rerun fixtures must select distinct runs")
	}
	if _, err := time.Parse(time.RFC3339, h.AsOf); err != nil {
		return errors.New("synthetic history as_of must be an RFC3339 timestamp")
	}
	return nil
}

func repositoryName(index int) string { return fmt.Sprintf("simulator/repo-%05d", index+1) }

// historyRepositoryName uses the one-based index returned by historyRepository.
func (s Scenario) historyRepositoryName(index int) string {
	name := repositoryName(index - 1)
	if index == 1 && s.RenameRepositories {
		name += "-renamed"
	}
	return name
}

type HistoricalRun struct {
	ID         int64     `json:"id"`
	Attempt    int       `json:"run_attempt"`
	CreatedAt  time.Time `json:"created_at"`
	Status     string    `json:"status"`
	Conclusion *string   `json:"conclusion"`
	// A rerun starts later than the parent run creation.
	rerunStartedAt time.Time
}

// historyCompletionLag keeps the newest run's start far enough before AsOf that
// its agent session, safe-output delivery and Actions updated_at all end at or
// before AsOf. Real GitHub never reports a completed run, or evidence for it,
// dated after the instant the history was observed. The bound covers the longest
// fitted session plus the fitted time outside the session.
const historyCompletionLag = 40 * time.Minute

func (h History) runTime(asOf time.Time, offset int) time.Time {
	return asOf.Add(-historyCompletionLag - time.Duration(offset)*(24*time.Hour/time.Duration(h.RunsPerDay)))
}

func (s Scenario) HistoricalRun(repository, offset int) HistoricalRun {
	s.defaults()
	h := s.History
	asOf, _ := time.Parse(time.RFC3339, h.AsOf)
	created := h.runTime(asOf, offset)
	id := int64(repository*h.Days*h.RunsPerDay + offset + 1)
	run := HistoricalRun{ID: id, Attempt: 1, CreatedAt: created, Status: "completed"}
	if id == h.RerunWithoutUsageID || id == h.RerunWithUsageID {
		run.Attempt = 2
		run.Conclusion = new("failure")
		if id == h.RerunWithoutUsageID {
			run.Conclusion = new("cancelled")
		}
		// Keep the original creation time and revision. Start the rerun at the
		// next whole second after the first attempt completes.
		completion := historyRunUpdatedAt(run.firstAttempt(), s.Seed)
		run.rerunStartedAt = completion.Truncate(time.Second).Add(time.Second)
		return run
	}
	// Empirical simulation weights from ten equally weighted workflows. Keep
	// the draw independent of the PRNG that generates session length and cost.
	rng := rand.New(rand.NewPCG(^uint64(s.Seed), uint64(id))) // #nosec G115,G404 -- synthetic workload.
	switch draw := rng.IntN(10); {
	case draw < 5:
		run.Conclusion = new("success")
	case draw == 5:
		run.Conclusion = new("failure")
	case draw < 8:
		run.Conclusion = new("skipped")
	}
	return run
}

func historyPage(request *http.Request, total int) (int, int, int, bool) {
	return historyPageWithDefault(request.URL.Query(), total, 100)
}

func historyPageWithDefault(query url.Values, total, defaultSize int) (int, int, int, bool) {
	page, size := 1, defaultSize
	if value := query.Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 5_000_001 {
			return 0, 0, 0, false
		}
		page = parsed
	}
	if value := query.Get("per_page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			return 0, 0, 0, false
		}
		size = parsed
	}
	start := min((page-1)*size, total)
	return start, min(start+size, total), page, true
}

func historyLink(writer http.ResponseWriter, request *http.Request, page int) {
	next := url.URL{Scheme: "http", Host: request.Host, Path: request.URL.Path, RawPath: request.URL.RawPath}
	if prefix, ok := request.Context().Value(apiPathPrefixKey{}).(string); ok {
		next.Path = prefix + next.Path
	}
	if request.TLS != nil {
		next.Scheme = "https"
	}
	parameters := request.URL.Query()
	parameters.Set("page", strconv.Itoa(page+1))
	next.RawQuery = parameters.Encode()
	writer.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next"`, next.String()))
}

func (s Scenario) historyResponse(writer http.ResponseWriter, request *http.Request) (any, bool, error) {
	switch request.URL.Path {
	case "/installation/repositories":
		offset := s.firstInstalledRepository() - 1
		total := s.Repositories - offset
		start, end, page, valid := historyPage(request, total)
		if !valid {
			return nil, true, errors.New("invalid repository pagination")
		}
		if end < total {
			historyLink(writer, request, page)
		}
		repositories := make([]any, 0, end-start)
		for index := start + offset; index < end+offset; index++ {
			repository := map[string]any{
				"id": index + 1, "full_name": s.historyRepositoryName(index + 1), "private": false,
				"visibility": "public",
				"archived":   index == 0 && s.ArchiveRepositories && !s.UnarchiveRepositories,
			}
			if s.History != nil {
				repository["pushed_at"] = s.History.AsOf
			}
			repositories = append(repositories, repository)
		}
		return map[string]any{"total_count": total, "repositories": repositories}, true, nil
	}
	if s.History == nil {
		return nil, false, nil
	}
	if !strings.HasPrefix(request.URL.Path, "/repos/simulator/repo-") {
		return nil, false, nil
	}
	name, rest, _ := strings.Cut(strings.TrimPrefix(request.URL.Path, "/repos/simulator/repo-"), "/")
	if s.RenameRepositories && name == "00001-renamed" {
		name = "00001"
	}
	switch rest {
	case "commits/" + historyDefaultBranch:
		if _, err := s.historyRepository(name); err != nil {
			return nil, true, err
		}
		return map[string]any{"sha": historyCommitSHA(name)}, true, nil
	case "contents/" + historyWorkflowPath:
		index, err := s.historyRepository(name)
		if err != nil {
			return nil, true, err
		}
		return historyWorkflowContent(index), true, nil
	}
	return nil, false, nil
}

// Native collection lists runs per gh-aw lock workflow; the simulator exposes
// one synthetic lock workflow per repository.
const (
	historyWorkflowID    = 1
	historyWorkflowName  = "Simulated"
	historyWorkflowPath  = ".github/workflows/simulated.lock.yml"
	historyDefaultBranch = "main"
	// HistoryLatestCompiler is the stable gh-aw release the simulator publishes.
	HistoryLatestCompiler = "v0.68.3"
	historyStaleCompiler  = "v0.67.1"
	// A real gh-aw run records the agent CLI, firewall and MCP gateway versions
	// in its workflow.info session event; the synthetic runs report the same
	// component versions as the enterprise simulator.
	historyAgentVersion    = "1.0.106"
	historyFirewallVersion = "0.9.0"
	historyGatewayVersion  = "0.8.0"
	// Repositories whose lock file lags one gh-aw release still run the agent
	// CLI, firewall and gateway builds pinned by that older compiler.
	historyStaleAgentVersion    = "1.0.94"
	historyStaleFirewallVersion = "0.8.4"
	historyStaleGatewayVersion  = "0.7.9"
)

// historyComponentVersionSet is the agent CLI, firewall and MCP gateway build
// that a repository's compiled workflow runs with.
type historyComponentVersionSet struct{ agent, firewall, gateway string }

// historyComponentVersions pins the component builds to the repository's
// compiler lag (see historyCompilerVersion), so a fleet runs a mix of agent CLI
// versions as a real fleet does while a given repository stays deterministic.
func historyComponentVersions(repository string) historyComponentVersionSet {
	name, _ := strings.CutPrefix(repository, "simulator/repo-")
	index, err := strconv.Atoi(strings.TrimSuffix(name, "-renamed"))
	if err == nil && historyCompilerVersion(index) == historyStaleCompiler {
		return historyComponentVersionSet{historyStaleAgentVersion, historyStaleFirewallVersion, historyStaleGatewayVersion}
	}
	return historyComponentVersionSet{historyAgentVersion, historyFirewallVersion, historyGatewayVersion}
}

// historyEngineProfile is the agent engine and model a repository's compiled
// workflows run with, as the aw_info.json artifact and the session workflow.info
// event report them.
type historyEngineProfile struct{ id, name, provider, model string }

// historyEngineProfiles are the engines a gh-aw fleet commonly mixes.
var historyEngineProfiles = [...]historyEngineProfile{
	{"copilot", "GitHub Copilot CLI", "copilot", "synthetic-model"},
	{"claude", "Claude Code", "anthropic", "claude-sonnet-5.5"},
	{"codex", "OpenAI Codex", "openai", "gpt-5.3-codex"},
}

// historyEngine spreads the fleet across the engines by repository, so a fleet
// of three or more repositories runs several engines and models while a given
// repository, and a single-repository fleet, stays deterministic on Copilot.
func historyEngine(repository string) historyEngineProfile {
	name, _ := strings.CutPrefix(repository, "simulator/repo-")
	index, err := strconv.Atoi(strings.TrimSuffix(name, "-renamed"))
	if err != nil || index < 1 {
		return historyEngineProfiles[0]
	}
	return historyEngineProfiles[(index-1)%len(historyEngineProfiles)]
}

// historyCompilerVersion is the gh-aw compiler that produced a repository's
// lock file. Every third repository lags one release behind, as in a real fleet.
func historyCompilerVersion(index int) string {
	if index%3 == 2 {
		return historyStaleCompiler
	}
	return HistoryLatestCompiler
}

// historyCommitSHA is a stable synthetic default-branch revision.
func historyCommitSHA(name string) string {
	sum := sha256.Sum256([]byte("simulator/repo-" + name))
	return hex.EncodeToString(sum[:])[:40]
}

func historyWorkflowSource(index int) string {
	return fmt.Sprintf("# gh-aw-metadata: {\"schema_version\":\"v1\",\"compiler_version\":%q}\nname: Simulated\n", historyCompilerVersion(index))
}

// historyWorkflowContent serves the compiled lock file as the GitHub contents
// API does, with the gh-aw metadata header that records the compiler version.
func historyWorkflowContent(index int) map[string]any {
	source := historyWorkflowSource(index)
	return map[string]any{"type": "file", "encoding": "base64", "name": "simulated.lock.yml", "path": historyWorkflowPath,
		"size": len(source), "content": base64.StdEncoding.EncodeToString([]byte(source))}
}

func (s Scenario) historyRepository(name string) (int, error) {
	index, err := strconv.Atoi(name)
	if err != nil || index < 1 || index > s.Repositories {
		return 0, errors.New("unknown synthetic repository")
	}
	return index, nil
}

func (s Scenario) nativeRun(index int, run HistoricalRun, sha string) map[string]any {
	repository := s.historyRepositoryName(index)
	return map[string]any{
		"id": run.ID, "run_attempt": run.Attempt, "created_at": run.CreatedAt, "updated_at": historyRunUpdatedAt(run, s.Seed),
		"run_started_at": run.startedAt(), "html_url": fmt.Sprintf("https://github.com/%s/actions/runs/%d", repository, run.ID),
		"status": run.Status, "conclusion": run.Conclusion, "path": historyWorkflowPath, "workflow_id": historyWorkflowID,
		"name": historyWorkflowName, "display_title": historyWorkflowName,
		"event": "schedule", "head_branch": historyDefaultBranch, "head_sha": sha,
		"repository": map[string]any{"full_name": repository},
	}
}

// historyRunSHA reuses the fitted revision grouping from the workflow-scoped
// run list, without walking pages or drawing a second revision.
func (s Scenario) historyRunSHA(index, offset int) string {
	for span := range s.historyRevisions(index, offset, offset+1) {
		return s.historyRevisionSHA(index, span.start)
	}
	return ""
}

func (s Scenario) historyRunDetails(index, offset int, run HistoricalRun) map[string]any {
	if sha := s.historyRunSHA(index, offset); sha != "" {
		return s.nativeRun(index, run, sha)
	}
	return nil
}

// historyRunOffset maps a run ID to its offset within the repository's
// synthetic history, rejecting IDs outside that repository's range.
func historyRunOffset(raw string, index, total int) (int, bool) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	first := (index-1)*total + 1
	if id < first || id-first >= total {
		return 0, false
	}
	return id - first, true
}

func (s Scenario) historyRunByID(repository, rawID string) (int, int, HistoricalRun, bool) {
	name, synthetic := strings.CutPrefix(repository, "simulator/repo-")
	if !synthetic || s.History == nil {
		return 0, 0, HistoricalRun{}, false
	}
	index, err := s.historyRepository(strings.TrimSuffix(name, "-renamed"))
	if err != nil || repository != s.historyRepositoryName(index) || (index == 1 && s.DeleteRepositories) {
		return 0, 0, HistoricalRun{}, false
	}
	offset, ok := historyRunOffset(rawID, index, s.History.Days*s.History.RunsPerDay)
	if !ok {
		return 0, 0, HistoricalRun{}, false
	}
	run := s.HistoricalRun(index-1, offset)
	return index, offset, run, strconv.FormatInt(run.ID, 10) == rawID
}

// A nil rawAttempt selects the latest attempt, as does GitHub run detail.
func (s Scenario) serveHistoryRunDetail(writer http.ResponseWriter, request *http.Request, repository, rawID string, rawAttempt *string) {
	writer.Header().Set("Content-Type", "application/json")
	index, offset, run, ok := s.historyRunByID(repository, rawID)
	if ok && rawAttempt != nil {
		run, ok = run.exactAttempt(*rawAttempt)
	}
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	payload := s.historyRunDetails(index, offset, run)
	if payload == nil {
		writeNotFound(writer)
		return
	}
	body, err := json.Marshal(payload)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic run timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func historyWorkflowMetadata() map[string]any {
	return map[string]any{"id": historyWorkflowID, "name": historyWorkflowName, "path": historyWorkflowPath, "state": "active"}
}

// historyWorkflowRepresentation is the registry workflow with the GitHub-shaped
// links shared by the list and detail routes.
func historyWorkflowRepresentation(repository string) map[string]any {
	metadata := historyWorkflowMetadata()
	metadata["url"] = fmt.Sprintf("https://api.github.com/repos/%s/actions/workflows/%d", repository, historyWorkflowID)
	metadata["html_url"] = "https://github.com/" + repository + "/blob/" + historyDefaultBranch + "/" + historyWorkflowPath
	return metadata
}

// serveHistoryWorkflowList pages the repository's workflow registry the way
// the native collector reads it (per_page=100&page=N). History models a single
// lock workflow, so later pages are empty rather than repeating it. Responses
// carry total_count, a strong ETag with 304 revalidation, and scenario quota
// and fault behavior from the shared middleware; no synthetic draws are made.
func (s Scenario) serveHistoryWorkflowList(writer http.ResponseWriter, request *http.Request, repository string) {
	writer.Header().Set("Content-Type", "application/json")
	if s.History == nil {
		writeNotFound(writer)
		return
	}
	if _, ok := s.repositoryIndex(repository); !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid workflow list query")
		return
	}
	for key, values := range query {
		if (key != "page" && key != "per_page") || len(values) != 1 || values[0] == "" {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported workflow list query")
			return
		}
	}
	registry := []any{historyWorkflowRepresentation(repository)}
	start, end, page, valid := historyPage(request, len(registry))
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid workflow pagination")
		return
	}
	if end < len(registry) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(map[string]any{"total_count": len(registry), "workflows": registry[start:end]})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic workflow list")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func (s Scenario) historyWorkflowRepository(repository, workflow string) (int, bool) {
	if s.History == nil || (workflow != strconv.Itoa(historyWorkflowID) && workflow != path.Base(historyWorkflowPath)) {
		return 0, false
	}
	return s.repositoryIndex(repository)
}

func (s Scenario) serveHistoryWorkflowDetail(writer http.ResponseWriter, request *http.Request, repository, workflow string) {
	writer.Header().Set("Content-Type", "application/json")
	if _, ok := s.historyWorkflowRepository(repository, workflow); !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	body, err := json.Marshal(historyWorkflowRepresentation(repository))
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic workflow metadata")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// A nil workflow lists the repository. History currently models one workflow,
// so both list scopes can use the same rows and latest-attempt projection.
func (s Scenario) serveHistoryRuns(writer http.ResponseWriter, request *http.Request, repository string, workflow *string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.repositoryIndex(repository)
	if workflow != nil {
		index, ok = s.historyWorkflowRepository(repository, *workflow)
	}
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if workflow == nil {
		for parameter := range request.URL.Query() {
			switch parameter {
			case "page", "per_page", "created", "head_sha":
			default:
				writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported repository run list parameter")
				return
			}
		}
	}
	payload, err := s.historyRuns(writer, request, index)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusBadRequest, err.Error())
		return
	}
	body, err := json.Marshal(payload)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic run timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func writeHistoryRunsError(writer http.ResponseWriter, status int, message string) {
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(map[string]string{"message": message})
}

func (s Scenario) historyRuns(writer http.ResponseWriter, request *http.Request, index int) (any, error) {
	var after, before time.Time
	var err error
	if created := request.URL.Query().Get("created"); created != "" {
		if since, open := strings.CutPrefix(created, ">="); open {
			after, err = time.Parse(time.RFC3339, since)
			if err != nil {
				return nil, errors.New("invalid created lower bound")
			}
			before = time.Unix(1<<40, 0)
		} else {
			start, end, found := strings.Cut(created, "..")
			if !found {
				return nil, errors.New("created filter must be an inclusive time range")
			}
			after, err = time.Parse(time.RFC3339, start)
			if err != nil {
				return nil, errors.New("invalid created range start")
			}
			before, err = time.Parse(time.RFC3339, end)
			if err != nil || before.Before(after) {
				return nil, errors.New("invalid created range end")
			}
		}
	}
	first, last := 0, 0
	if s.History != nil {
		last = s.History.Days * s.History.RunsPerDay
	}
	if first < last && !after.IsZero() {
		asOf, _ := time.Parse(time.RFC3339, s.History.AsOf)
		first = sort.Search(last, func(offset int) bool { return !s.History.runTime(asOf, offset).After(before) })
		last = sort.Search(last, func(offset int) bool { return s.History.runTime(asOf, offset).Before(after) })
	}
	if sha := request.URL.Query().Get("head_sha"); sha != "" {
		first, last = s.historyRevisionRange(index, first, last, sha)
	}
	total := last - first
	start, end, page, valid := historyPage(request, total)
	if !valid {
		return nil, errors.New("invalid run pagination")
	}
	if end < total {
		historyLink(writer, request, page)
	}
	runs := make([]map[string]any, 0, end-start)
	for span := range s.historyRevisions(index, first+start, first+end) {
		sha := s.historyRevisionSHA(index, span.start)
		for offset := max(span.start, first+start); offset < min(span.end, first+end); offset++ {
			runs = append(runs, s.nativeRun(index, s.HistoricalRun(index-1, offset), sha))
		}
	}
	return map[string]any{"total_count": total, "workflow_runs": runs}, nil
}
