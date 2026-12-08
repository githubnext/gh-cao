package simulator

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// serveHistoryIssue exposes only the immutable, initially open issue created
// by a synthetic safe output. It does not infer later disposition or adoption.
func (s Scenario) serveHistoryIssue(writer http.ResponseWriter, request *http.Request, repository string, resource []string) {
	writer.Header().Set("Content-Type", "application/json")
	name, synthetic := strings.CutPrefix(repository, "simulator/repo-")
	if !synthetic || s.History == nil || len(resource) != 1 || resource[0] == "" {
		writeNotFound(writer)
		return
	}
	if s.RenameRepositories && name == "00001-renamed" {
		name = "00001"
	}
	index, err := s.historyRepository(name)
	if err != nil || repository != s.historyRepositoryName(index) || (index == 1 && s.RemoveRepositories) {
		writeNotFound(writer)
		return
	}
	offset, ok := historyRunOffset(resource[0], index, s.History.Days*s.History.RunsPerDay)
	if !ok {
		writeNotFound(writer)
		return
	}
	run := s.HistoricalRun(index-1, offset)
	if resource[0] != strconv.FormatInt(run.ID, 10) || historySafeOutputKind(run, s.Seed) != "create_issue" {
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
	path := "/" + repository + "/issues/" + resource[0]
	body, err := json.Marshal(map[string]any{
		"id": run.ID, "number": run.ID, "state": "open", "state_reason": nil,
		"html_url": "https://github.com" + path, "url": "https://api.github.com/repos" + path,
		"repository_url": "https://api.github.com/repos/" + repository,
		"title":          "Synthetic issue", "locked": false,
		"created_at": publishedAt, "updated_at": publishedAt, "closed_at": nil,
	})
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Invalid synthetic issue timestamp"})
		return
	}
	writeConditionalJSON(writer, request, body)
}
