package simulator

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (s Scenario) serveHistoryGitCommit(writer http.ResponseWriter, request *http.Request, repository string, parts []string) {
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
	sha := parts[0]
	if !validHistoryRevisionSHA(sha) {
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
	base := "https://api.github.com/repos/" + repository + "/git"
	commit := historyGitCommitMetadata(base, historyCommitTreeSHA(index), s.History.revisionDate(asOf, end))
	commit["sha"], commit["url"] = sha, base+"/commits/"+sha
	commit["html_url"] = "https://github.com/" + repository + "/commit/" + sha
	commit["parents"] = s.historyRevisionParents(index, end, base+"/commits/")
	body, err := json.Marshal(commit)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Git commit")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func historyGitCommitMetadata(gitBase, tree string, at time.Time) map[string]any {
	actor := map[string]string{"name": "CAO Simulator", "email": "simulator@example.invalid", "date": at.Format(time.RFC3339Nano)}
	return map[string]any{
		"message": "Simulated workflow revision", "author": actor, "committer": actor,
		"tree":         map[string]string{"sha": tree, "url": gitBase + "/trees/" + tree},
		"verification": map[string]any{"verified": false, "reason": "unsigned", "signature": nil, "payload": nil, "verified_at": nil},
	}
}

func (h History) revisionDate(asOf time.Time, end int) time.Time {
	return h.runTime(asOf, end-1).UTC()
}

func (s Scenario) historyRevisionParents(index, end int, commitsURL string) []map[string]string {
	if end >= s.History.Days*s.History.RunsPerDay {
		return []map[string]string{}
	}
	parent := s.historyRevisionSHA(index, end)
	return []map[string]string{{"sha": parent, "url": commitsURL + parent}}
}

// Reject malformed and abbreviated SHAs before searching the revision history.
func validHistoryRevisionSHA(sha string) bool {
	return len(sha) == 40 && strings.IndexFunc(sha, func(r rune) bool {
		return (r < '0' || r > '9') && (r < 'a' || r > 'f')
	}) == -1
}

// Git objects are scoped to the current coordinates of a historical repository.
func (s Scenario) historyGitRepository(repository string) (int, bool) {
	name, synthetic := strings.CutPrefix(repository, "simulator/repo-")
	if !synthetic || s.History == nil {
		return 0, false
	}
	index, err := s.historyRepository(strings.TrimSuffix(name, "-renamed"))
	return index, err == nil && repository == s.historyRepositoryName(index) && (index != 1 || !s.DeleteRepositories)
}
