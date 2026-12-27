package simulator

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

func (s Scenario) serveHistoryGitBlob(writer http.ResponseWriter, request *http.Request, repository string, parts []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.historyGitRepository(repository)
	if len(parts) != 1 || !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	// Resolve only the existing file advertised by this repository's tree. Git
	// blob reads do not resample fixtures or scan run history.
	// Resolve the lock file and aw.json advertised by the default-branch tree
	// and the ledger advertised by the work-queue branch tree.
	var source, sha string
	ledger, _ := s.historyWorkQueueBranch(index)
	candidates := []string{historyWorkflowSource(index), string(historyAwConfig(index)), string(ledger)}
	for _, campaign := range historyMemoryCampaigns {
		files, _ := s.historyMemoryBranch(index, campaign)
		for _, file := range files {
			candidates = append(candidates, string(file.content))
		}
	}
	for _, candidate := range candidates {
		if candidate != "" && parts[0] == historyBlobSHA(candidate) {
			source, sha = candidate, parts[0]
		}
	}
	if sha == "" {
		writeNotFound(writer)
		return
	}

	writer.Header().Set("Vary", "Accept")
	switch strings.ToLower(strings.TrimSpace(request.Header.Get("Accept"))) {
	case "application/vnd.github.raw", "application/vnd.github.raw+json", "application/vnd.github.v3.raw":
		writeConditionalBody(writer, request, "application/octet-stream", []byte(source))
	case "", "*/*", "application/json", "application/vnd.github+json", "application/vnd.github.v3+json":
		body, err := json.Marshal(struct {
			SHA      string `json:"sha"`
			URL      string `json:"url"`
			Size     int    `json:"size"`
			Encoding string `json:"encoding"`
			Content  string `json:"content"`
		}{
			SHA: sha, URL: "https://api.github.com/repos/" + repository + "/git/blobs/" + sha,
			Size: len(source), Encoding: "base64", Content: base64.StdEncoding.EncodeToString([]byte(source)),
		})
		if err != nil {
			writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Git blob")
			return
		}
		writeConditionalJSON(writer, request, body)
	default:
		writeHistoryRunsError(writer, http.StatusNotAcceptable, "Unsupported Git blob media type")
	}
}
