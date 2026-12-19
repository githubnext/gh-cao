package simulator

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// serveHistoryRootContents exposes the existing Git snapshot as the default
// Contents API directory representation. The permission probe sends per_page=1;
// like GitHub's Contents resource, this listing does not paginate.
func (s Scenario) serveHistoryRootContents(writer http.ResponseWriter, request *http.Request, repository string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.historyGitRepository(repository)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	ref := request.URL.Query().Get("ref")
	switch ref {
	case "", historyDefaultBranch, "refs/heads/" + historyDefaultBranch:
		ref = historyDefaultBranch
	default:
		if !validHistoryRevisionSHA(ref) {
			writeNotFound(writer)
			return
		}
		if _, end := s.historyRevisionRange(index, 0, s.History.Days*s.History.RunsPerDay, ref); end == 0 {
			writeNotFound(writer)
			return
		}
	}

	// All fixture revisions share the same workflow snapshot and its directory
	// ancestors. Use the same subtree identity as the Git Trees endpoint.
	dir, _, _ := strings.Cut(historyWorkflowPath, "/")
	sha := historyGitSubtreeSHA(dir, historyWorkflowSource(index))
	base := "https://api.github.com/repos/" + repository
	self := base + "/contents/" + dir + "?ref=" + url.QueryEscape(ref)
	html := "https://github.com/" + repository + "/tree/" + url.PathEscape(ref) + "/" + dir
	git := base + "/git/trees/" + sha
	body, err := json.Marshal([]map[string]any{{
		"name": dir, "path": dir, "type": "dir", "sha": sha, "size": 0,
		"url": self, "html_url": html, "git_url": git, "download_url": nil,
		"_links": map[string]string{"self": self, "html": html, "git": git},
	}})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic repository contents")
		return
	}
	writeConditionalJSON(writer, request, body)
}
