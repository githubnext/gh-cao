package simulator

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// serveHistorySafeOutput exposes only the initially open object recorded in
// the usage artifact. It does not infer later disposition or adoption.
func (s Scenario) serveHistorySafeOutput(writer http.ResponseWriter, request *http.Request, requestedRepository, category string, resource []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, exists := s.repositoryIndex(requestedRepository)
	if !exists || s.History == nil || len(resource) != 1 || resource[0] == "" || (index == 1 && s.RemoveRepositories) {
		writeNotFound(writer)
		return
	}
	offset, ok := historyRunOffset(resource[0], index, s.History.Days*s.History.RunsPerDay)
	if !ok {
		writeNotFound(writer)
		return
	}
	run := s.HistoricalRun(index-1, offset)
	kind := historySafeOutputKindForCategory(category)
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
	publishedAt := historySafeOutputTime(requestedRepository, run, s.Seed, kind)
	body, err := json.Marshal(historySafeOutputObject(requestedRepository, category, kind, run.ID, publishedAt))
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic safe-output timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func historySafeOutputKindForCategory(category string) string {
	if category == "pulls" {
		return "create_pull_request"
	}
	return "create_issue"
}

func historySafeOutputTime(repository string, run HistoricalRun, seed int64, kind string) time.Time {
	_, times, _ := buildHistorySession(repository, run, seed, false)
	if kind == "create_issue" {
		return times.issue
	}
	return times.end
}

func historySafeOutputObject(repository, category, kind string, number int64, publishedAt time.Time) map[string]any {
	repositoryURL := "https://api.github.com/repos/" + repository
	numberText := strconv.FormatInt(number, 10)
	object := map[string]any{
		"id": number, "number": number, "state": "open", "locked": false,
		"html_url":   historySafeOutputURL(repository, kind, number),
		"url":        repositoryURL + "/" + category + "/" + numberText,
		"created_at": publishedAt, "updated_at": publishedAt, "closed_at": nil,
	}
	if category == "pulls" {
		object["title"] = "Synthetic pull request"
		object["issue_url"] = repositoryURL + "/issues/" + numberText
		object["merged"] = false
		object["merged_at"], object["merged_by"], object["merge_commit_sha"] = nil, nil, nil
	} else {
		object["title"] = "Synthetic issue"
		object["repository_url"], object["state_reason"] = repositoryURL, nil
	}
	return object
}
