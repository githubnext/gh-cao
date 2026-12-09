package simulator

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (s Scenario) serveHistoryGitCommit(writer http.ResponseWriter, request *http.Request, repository string, parts []string) {
	writer.Header().Set("Content-Type", "application/json")
	name, synthetic := strings.CutPrefix(repository, "simulator/repo-")
	if len(parts) != 1 || !synthetic || s.History == nil {
		writeNotFound(writer)
		return
	}
	index, err := s.historyRepository(strings.TrimSuffix(name, "-renamed"))
	if err != nil || repository != s.historyRepositoryName(index) || (index == 1 && s.DeleteRepositories) {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	sha := parts[0]
	// Reject malformed and abbreviated SHAs before searching the revision history.
	if len(sha) != 40 || strings.IndexFunc(sha, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f')
	}) >= 0 {
		writeNotFound(writer)
		return
	}
	total := s.History.Days * s.History.RunsPerDay
	_, end := s.historyRevisionRange(index, 0, total, sha)
	if end == 0 {
		writeNotFound(writer)
		return
	}

	// The existing seeded run groups define the commit chain, newest first.
	// A commit precedes or coincides with every run in its group. All revisions
	// of a repository share the same fixture files, not a second history draw.
	asOf, _ := time.Parse(time.RFC3339, s.History.AsOf)
	date := s.History.runTime(asOf, end-1).UTC().Format(time.RFC3339Nano)
	base := "https://api.github.com/repos/" + repository + "/git/"
	parents := []map[string]string{}
	if end < total {
		parent := s.historyRevisionSHA(index, end)
		parents = append(parents, map[string]string{"sha": parent, "url": base + "commits/" + parent})
	}
	tree := historyCommitTreeSHA(index)
	actor := map[string]string{"name": "CAO Simulator", "email": "simulator@example.invalid", "date": date}
	body, err := json.Marshal(map[string]any{
		"sha": sha, "url": base + "commits/" + sha, "html_url": "https://github.com/" + repository + "/commit/" + sha,
		"message": "Simulated workflow revision", "author": actor, "committer": actor, "parents": parents,
		"tree":         map[string]string{"sha": tree, "url": base + "trees/" + tree},
		"verification": map[string]any{"verified": false, "reason": "unsigned", "signature": nil, "payload": nil, "verified_at": nil},
	})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Git commit")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// Match tree identity to the synthetic snapshot served by the contents API.
// This is a fixture identity; Git tree and blob reads remain unsupported.
func historyCommitTreeSHA(index int) string {
	sum := sha256.Sum256([]byte("history-tree\x00" + historyWorkflowPath + "\x00" + historyWorkflowSource(index)))
	return hex.EncodeToString(sum[:20])
}
