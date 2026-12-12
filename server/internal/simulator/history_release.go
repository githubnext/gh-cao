package simulator

import (
	"encoding/json"
	"net/http"
)

const historyCompilerRepository = "github/gh-aw"

func historyCompilerRelease() map[string]any {
	return map[string]any{
		"tag_name":     HistoryLatestCompiler,
		"name":         "Synthetic compiler release",
		"html_url":     "https://github.com/" + historyCompilerRepository + "/releases/tag/" + HistoryLatestCompiler,
		"published_at": "2026-01-01T00:00:00Z", // Fixed synthetic fixture clock, not the upstream publication time.
		"draft":        false,
		"prerelease":   false,
	}
}

func serveLatestRelease(writer http.ResponseWriter, request *http.Request, repository string, exact bool) {
	writer.Header().Set("Content-Type", "application/json")
	if !exact || repository != historyCompilerRepository {
		// Scenario repositories have no release fixture. Never fall through to
		// generic repository metadata or revalidate a missing release.
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	body, err := json.Marshal(historyCompilerRelease())
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic release")
		return
	}
	writeConditionalJSON(writer, request, body)
}
