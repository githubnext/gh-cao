package simulator

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// serveHistoryCommitList projects the existing seeded revision chain as REST
// commits; it neither draws new revisions nor rewrites the Git Data objects.
func (s Scenario) serveHistoryCommitList(writer http.ResponseWriter, request *http.Request, repository string) {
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
	h := s.History
	total := h.Days * h.RunsPerDay
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || !validCommitListQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported commit list query")
		return
	}
	start, end, page, valid := historyPageWithDefault(query, total, 30)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid commit pagination")
		return
	}
	since, sinceOK := commitListDate(query, "since")
	until, untilOK := commitListDate(query, "until")
	withSince, withUntil := query.Has("since"), query.Has("until")
	if !sinceOK || !untilOK || (withSince && withUntil && since.After(until)) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid commit time range")
		return
	}

	asOf, _ := time.Parse(time.RFC3339, h.AsOf)
	first := 0
	if withUntil {
		// A revision is dated at its oldest run, so begin with the span
		// containing the first run at or before the inclusive cutoff.
		first = sort.Search(total, func(offset int) bool { return !h.runTime(asOf, offset).After(until) })
	}
	if path := query.Get("path"); path != "" {
		// All revisions share one immutable tree. Only the root commit
		// introduced the fixture file and its enclosing directories.
		if path == historyWorkflowPath || strings.HasPrefix(historyWorkflowPath, path+"/") {
			first = max(first, total-1)
		} else {
			first = total
		}
	}

	rows := make([]map[string]any, 0, end-start)
	if start < end && first < total {
		base := "https://api.github.com/repos/" + repository
		tree := historyCommitTreeSHA(index)
		position := 0
		for span := range s.historyRevisions(index, first, total) {
			at := h.revisionDate(asOf, span.end)
			if withSince && at.Before(since) {
				break
			}
			if position == end {
				historyLink(writer, request, page)
				break
			}
			if position >= start {
				sha := s.historyRevisionSHA(index, span.start)
				gitURL := base + "/git/commits/" + sha
				commit := historyGitCommitMetadata(base+"/git", tree, at)
				commit["url"], commit["comment_count"] = gitURL, 0
				rows = append(rows, map[string]any{
					"sha": sha, "commit": commit, "url": base + "/commits/" + sha,
					"html_url":     "https://github.com/" + repository + "/commit/" + sha,
					"comments_url": base + "/commits/" + sha + "/comments",
					"author":       nil, "committer": nil, // no associated GitHub accounts
					"parents": s.historyRevisionParents(index, span.end, base+"/commits/"),
				})
			}
			position++
		}
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic commit list")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func validCommitListQuery(query url.Values) bool {
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return false
		}
		switch key {
		case "since", "until", "page", "per_page":
		case "path":
			if values[0] == "." || !fs.ValidPath(values[0]) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func commitListDate(query url.Values, key string) (time.Time, bool) {
	if value := query.Get(key); value != "" {
		at, err := time.Parse(time.RFC3339Nano, value)
		return at, err == nil
	}
	return time.Time{}, true
}
