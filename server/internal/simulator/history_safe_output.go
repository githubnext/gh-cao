package simulator

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// serveHistorySafeOutput exposes only the initially open object recorded in
// the usage artifact. It does not infer later disposition or adoption.
func (s Scenario) serveHistorySafeOutput(writer http.ResponseWriter, request *http.Request, requestedRepository, category string, resource []string) {
	writer.Header().Set("Content-Type", "application/json")
	name, synthetic := strings.CutPrefix(requestedRepository, "simulator/repo-")
	if !synthetic || s.History == nil || len(resource) != 1 || resource[0] == "" {
		writeNotFound(writer)
		return
	}
	if s.RenameRepositories && name == "00001-renamed" {
		name = "00001"
	}
	index, err := s.historyRepository(name)
	repository := s.historyRepositoryName(index)
	if err != nil || requestedRepository != repository || (index == 1 && s.RemoveRepositories) {
		writeNotFound(writer)
		return
	}
	offset, ok := historyRunOffset(resource[0], index, s.History.Days*s.History.RunsPerDay)
	if !ok {
		writeNotFound(writer)
		return
	}
	run := s.HistoricalRun(index-1, offset)
	kind := "create_issue"
	if category == "pulls" {
		kind = "create_pull_request"
	}
	if resource[0] != strconv.FormatInt(run.ID, 10) || historySafeOutputKind(run, s.Seed) != kind {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writer.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Method Not Allowed"})
		return
	}
	_, publishedAt, _ := renderHistorySession(repository, run, s.Seed, false)
	if kind == "create_issue" {
		publishedAt = historyIssuePublishedAt(run, s.Seed, publishedAt)
	}
	repositoryURL := "https://api.github.com/repos/" + repository
	object := map[string]any{
		"id": run.ID, "number": run.ID, "state": "open", "locked": false,
		"html_url":   historySafeOutputURL(repository, kind, run.ID),
		"url":        repositoryURL + "/" + category + "/" + resource[0],
		"created_at": publishedAt, "updated_at": publishedAt, "closed_at": nil,
	}
	if category == "pulls" {
		object["title"] = "Synthetic pull request"
		object["issue_url"] = repositoryURL + "/issues/" + resource[0]
		object["merged"] = false
		object["merged_at"], object["merged_by"], object["merge_commit_sha"] = nil, nil, nil
	} else {
		object["title"] = "Synthetic issue"
		object["repository_url"], object["state_reason"] = repositoryURL, nil
	}
	body, err := json.Marshal(object)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Invalid synthetic safe-output timestamp"})
		return
	}
	writeConditionalJSON(writer, request, body)
}
