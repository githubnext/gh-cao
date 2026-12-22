package simulator

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// serveHistorySafeOutput exposes the object recorded in the usage artifact,
// including the deterministic human disposition some objects receive later.
func (s Scenario) serveHistorySafeOutput(writer http.ResponseWriter, request *http.Request, requestedRepository, category string, resource []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, exists := s.repositoryIndex(requestedRepository)
	files := category == "pulls" && len(resource) == 2 && resource[1] == "files"
	timeline := category == "issues" && len(resource) == 2 && resource[1] == "timeline"
	validResource := len(resource) == 1 || files || timeline
	if !exists || s.History == nil || !validResource || resource[0] == "" || (index == 1 && s.RemoveRepositories) {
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
	if files {
		s.serveHistoryPullFiles(writer, request, requestedRepository, run.ID)
		return
	}
	if timeline {
		s.serveHistoryIssueTimeline(writer, request, requestedRepository, index, offset, run)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writer.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Method Not Allowed"})
		return
	}
	publishedAt := historySafeOutputTime(requestedRepository, run, s.Seed, kind)
	body, err := json.Marshal(historySafeOutputObject(s.Seed, requestedRepository, category, kind, run.ID, publishedAt,
		s.historySafeOutputDisposition(run, kind, publishedAt)))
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

// historyDisposition is a human decision recorded after publication: an issue
// closed as completed or not planned, or a pull request merged.
type historyDisposition struct {
	at     time.Time
	reason string
	merged bool
}

// historySafeOutputDisposition deterministically decides whether a human has
// resolved a published object by the scenario AsOf time. Real repositories
// close or merge a share of agent-authored issues and pull requests within
// hours to days; objects without a decision stay open. Only a merge is modeled
// for pull requests, because the pulls REST object carries no closing actor,
// so a closed-without-merge pull request would carry no human resolution.
func (s Scenario) historySafeOutputDisposition(run HistoricalRun, kind string, publishedAt time.Time) *historyDisposition {
	if s.History == nil {
		return nil
	}
	asOf, err := time.Parse(time.RFC3339, s.History.AsOf)
	if err != nil {
		return nil
	}
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0xd15905, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.IntN(10) >= 4 {
		return nil
	}
	lag := time.Duration(20+rng.IntN(36*60-20)) * time.Minute
	reason := "completed"
	if kind == "create_issue" && rng.IntN(10) < 3 {
		reason = "not_planned"
	}
	at := publishedAt.Add(lag).Truncate(time.Millisecond)
	if at.After(asOf) {
		return nil
	}
	return &historyDisposition{at: at, reason: reason, merged: kind == "create_pull_request"}
}

func historySafeOutputObject(seed int64, repository, category, kind string, number int64, publishedAt time.Time, disposition *historyDisposition) map[string]any {
	repositoryURL := "https://api.github.com/repos/" + repository
	numberText := strconv.FormatInt(number, 10)
	object := map[string]any{
		"id": number, "number": number, "state": "open", "locked": false,
		"html_url":   historySafeOutputURL(repository, kind, number),
		"url":        repositoryURL + "/" + category + "/" + numberText,
		"created_at": publishedAt, "updated_at": publishedAt, "closed_at": nil,
	}
	human := map[string]any{"login": "simulator-maintainer", "type": "User"}
	if category == "pulls" {
		object["title"] = "Synthetic pull request"
		object["issue_url"] = repositoryURL + "/issues/" + numberText
		diff := historyPullDiffOf(seed, number)
		object["changed_files"], object["additions"], object["deletions"], object["commits"] =
			len(diff.Files), diff.TotalAdditions, diff.TotalDeletions, diff.Commits
		object["merged"] = false
		object["merged_at"], object["merged_by"], object["merge_commit_sha"] = nil, nil, nil
		if disposition != nil {
			object["state"], object["closed_at"], object["updated_at"] = "closed", disposition.at, disposition.at
			object["merged"], object["merged_at"], object["merged_by"] = true, disposition.at, human
		}
	} else {
		object["title"] = "Synthetic issue"
		object["repository_url"], object["state_reason"] = repositoryURL, nil
		if disposition != nil {
			object["state"], object["closed_at"], object["updated_at"] = "closed", disposition.at, disposition.at
			object["state_reason"], object["closed_by"] = disposition.reason, human
		}
	}
	return object
}
