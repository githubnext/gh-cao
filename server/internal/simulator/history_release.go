package simulator

import (
	"encoding/json"
	"net/http"
	"time"
)

const historyCompilerRepository = "github/gh-aw"

// The stable fixture release is v0.68.3 (HistoryLatestCompiler), published at a fixed synthetic time.
const compilerMinor, compilerPatch = 68, 3

var historyCompilerPublishedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func historyCompilerRelease() map[string]any {
	return map[string]any{
		"tag_name":     HistoryLatestCompiler,
		"name":         "Synthetic compiler release",
		"html_url":     "https://github.com/" + historyCompilerRepository + "/releases/tag/" + HistoryLatestCompiler,
		"published_at": historyCompilerPublishedAt.Format(time.RFC3339), // Fixed synthetic fixture clock, not the upstream publication time.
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

// serveReleaseByTag serves GET /repos/{owner}/{repo}/releases/tags/{tag} for
// any tag in the listed compiler release history; every other tag, repository
// or empty tag is a JSON 404 that is never revalidated or answered with
// repository metadata.
func (s Scenario) serveReleaseByTag(writer http.ResponseWriter, request *http.Request, repository, tag string) {
	writer.Header().Set("Content-Type", "application/json")
	var release *compilerRelease
	if repository == historyCompilerRepository {
		history := compilerReleaseHistory(s.Seed)
		for i := range history {
			if history[i].tag == tag {
				release = &history[i]
				break
			}
		}
	}
	if release == nil {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	body, err := json.Marshal(release.body())
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic release")
		return
	}
	writeConditionalJSON(writer, request, body)
}
