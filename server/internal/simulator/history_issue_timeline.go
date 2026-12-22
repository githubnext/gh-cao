package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"
)

// Prior model for the timeline of a synthetic safe-output issue. The mined
// gh-aw run artifacts record safe-output deliveries but no issue timelines, so
// these parameters are an UNFITTED prior, not a fitted result: the 2026-12-22
// window holds only five create_issue results and one assign_to_agent result in
// 50 sessions, too few to fit a share or a lag. They keep each delay heavy
// tailed (log-normal) and keep the Copilot hand-off a minority path. Refit when
// real timeline evidence exists.
const (
	// Share of published issues that are assigned to the Copilot coding agent.
	historyTimelineAssignShare = 0.25
	// Lag from publication to the assignment event, median seconds and sigma.
	historyTimelineAssignMedianSeconds = 6.0
	historyTimelineAssignSigma         = 0.7
	// Lag from assignment to the coding agent starting work.
	historyTimelineStartMedianSeconds = 25.0
	historyTimelineStartSigma         = 0.6
	// Duration of the coding agent's work after it opens its pull request.
	historyTimelineFinishMedianSeconds = 420.0
	historyTimelineFinishSigma         = 0.8
	// A later synthetic pull request counts as the coding agent's draft only
	// if it appears within this window after work started.
	historyTimelinePullWindow = 6 * time.Hour
	// Later runs of the same repository scanned for that pull request.
	historyTimelinePullScan = 120
	historyTimelineLabel    = "agentic-workflows"
)

// historyTimelineEvent is one entry of GET /issues/{number}/timeline.
type historyTimelineEvent struct {
	At      time.Time
	Event   string
	Actor   string // "bot", "copilot" or "human"
	Reason  string // closed state_reason
	PullNum int64  // cross-referenced source pull request
}

func historyTimelineLag(rng *rand.Rand, median, sigma float64) time.Duration {
	seconds := median * math.Exp(sigma*rng.NormFloat64())
	return time.Duration(math.Max(seconds, 0.001) * float64(time.Second)).Truncate(time.Millisecond)
}

// historyIssueTimeline derives the chronological events of one published
// issue. Every event lies after publication and at or before asOf; the closing
// decision, when present, is the last event. A separate PRNG stream keeps every
// other draw of the scenario unchanged.
func (s Scenario) historyIssueTimeline(repository string, index, offset int, run HistoricalRun, publishedAt time.Time,
	disposition *historyDisposition, asOf time.Time) []historyTimelineEvent {
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x74696d656c696e65, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	events := []historyTimelineEvent{{At: publishedAt.Add(time.Duration(200+rng.IntN(1800)) * time.Millisecond), Event: "labeled", Actor: "bot"}}
	assigned := rng.Float64() < historyTimelineAssignShare
	assignLag := historyTimelineLag(rng, historyTimelineAssignMedianSeconds, historyTimelineAssignSigma)
	startLag := historyTimelineLag(rng, historyTimelineStartMedianSeconds, historyTimelineStartSigma)
	finishLag := historyTimelineLag(rng, historyTimelineFinishMedianSeconds, historyTimelineFinishSigma)
	if assigned {
		assignedAt := publishedAt.Add(assignLag)
		startedAt := assignedAt.Add(startLag)
		events = append(events,
			historyTimelineEvent{At: assignedAt, Event: "assigned", Actor: "bot"},
			historyTimelineEvent{At: startedAt, Event: "copilot_work_started", Actor: "copilot"})
		if number, openedAt, ok := s.historyTimelinePull(repository, index, offset, startedAt); ok {
			events = append(events,
				historyTimelineEvent{At: openedAt, Event: "cross-referenced", Actor: "copilot", PullNum: number},
				historyTimelineEvent{At: openedAt.Add(finishLag), Event: "copilot_work_finished", Actor: "copilot"})
		}
	}
	if disposition != nil {
		// Work that outlives the human decision is not reported afterwards.
		events = slices.DeleteFunc(events, func(event historyTimelineEvent) bool { return !event.At.Before(disposition.at) })
		events = append(events, historyTimelineEvent{At: disposition.at, Event: "closed", Actor: "human", Reason: disposition.reason})
	}
	events = slices.DeleteFunc(events, func(event historyTimelineEvent) bool { return event.At.After(asOf) })
	slices.SortStableFunc(events, func(a, b historyTimelineEvent) int { return a.At.Compare(b.At) })
	return events
}

// historyTimelinePull finds the first synthetic pull request of the same
// repository published within the window after the coding agent started.
// Larger offsets are earlier runs, so later runs have smaller offsets.
func (s Scenario) historyTimelinePull(repository string, index, offset int, startedAt time.Time) (int64, time.Time, bool) {
	for next := offset - 1; next >= max(0, offset-historyTimelinePullScan); next-- {
		candidate := s.HistoricalRun(index-1, next)
		if historySafeOutputKind(candidate, s.Seed) != "create_pull_request" {
			continue
		}
		openedAt := historySafeOutputTime(repository, candidate, s.Seed, "create_pull_request")
		if openedAt.After(startedAt) && openedAt.Sub(startedAt) <= historyTimelinePullWindow {
			return candidate.ID, openedAt, true
		}
	}
	return 0, time.Time{}, false
}

func historyTimelineActor(kind string) map[string]any {
	login, id, actorType := "simulator-maintainer", int64(7000001), "User"
	switch kind {
	case "bot":
		login, id, actorType = "github-actions[bot]", 41898282, "Bot"
	case "copilot":
		login, id, actorType = "Copilot", 198982749, "Bot"
	}
	return map[string]any{"login": login, "id": id, "node_id": "U_" + strconv.FormatInt(id, 36), "type": actorType, "site_admin": false,
		"url": "https://api.github.com/users/" + login, "html_url": "https://github.com/" + login}
}

var historyTimelineNodePrefix = map[string]string{"labeled": "LE", "assigned": "AE", "closed": "CE",
	"copilot_work_started": "CWS", "copilot_work_finished": "CWF"}

func historyTimelineObject(seed int64, repository string, issue int64, index int, event historyTimelineEvent) map[string]any {
	repositoryURL := "https://api.github.com/repos/" + repository
	id := int64(rand.New(rand.NewPCG(uint64(seed)^0x6576656e74, uint64(issue)<<8|uint64(index))).Uint64() >> 12) // #nosec G115,G404 -- reproducible simulation, not security.
	object := map[string]any{"event": event.Event, "created_at": event.At, "actor": historyTimelineActor(event.Actor)}
	if event.Event != "cross-referenced" {
		object["id"], object["node_id"] = id, fmt.Sprintf("%s_%x", historyTimelineNodePrefix[event.Event], id)
		object["url"] = fmt.Sprintf("%s/issues/events/%d", repositoryURL, id)
		object["commit_id"], object["commit_url"] = nil, nil
		object["performed_via_github_app"] = nil
	}
	switch event.Event {
	case "labeled":
		object["label"] = map[string]any{"name": historyTimelineLabel, "color": "ededed"}
	case "assigned":
		object["assignee"], object["assigner"] = historyTimelineActor("copilot"), historyTimelineActor("bot")
	case "closed":
		object["state_reason"] = event.Reason
	case "cross-referenced":
		number := strconv.FormatInt(event.PullNum, 10)
		object["updated_at"] = event.At
		object["source"] = map[string]any{"type": "issue", "issue": map[string]any{
			"id": event.PullNum, "number": event.PullNum, "title": "Synthetic pull request", "state": "open",
			"repository_url": repositoryURL, "url": repositoryURL + "/issues/" + number,
			"html_url": historySafeOutputURL(repository, "create_pull_request", event.PullNum),
			"pull_request": map[string]any{"url": repositoryURL + "/pulls/" + number,
				"html_url": historySafeOutputURL(repository, "create_pull_request", event.PullNum)},
			"created_at": event.At, "updated_at": event.At,
		}}
	}
	return object
}

// serveHistoryIssueTimeline lists the events of an existing synthetic issue
// with GitHub's page and per_page parameters (default 30, maximum 100).
func (s Scenario) serveHistoryIssueTimeline(writer http.ResponseWriter, request *http.Request, repository string, index, offset int, run HistoricalRun) {
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	asOf, parseErr := time.Parse(time.RFC3339, s.History.AsOf)
	query, err := url.ParseQuery(request.URL.RawQuery)
	valid := err == nil && parseErr == nil
	for key, values := range query {
		if (key != "page" && key != "per_page") || len(values) != 1 || values[0] == "" {
			valid = false
		}
	}
	events := []historyTimelineEvent(nil)
	if valid {
		publishedAt := historySafeOutputTime(repository, run, s.Seed, "create_issue")
		events = s.historyIssueTimeline(repository, index, offset, run, publishedAt,
			s.historySafeOutputDisposition(run, "create_issue", publishedAt), asOf)
	}
	start, end, page, ok := historyPageWithDefault(query, len(events), 30)
	if !valid || !ok {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported synthetic issue timeline query")
		return
	}
	objects := make([]map[string]any, 0, end-start)
	for position, event := range events[start:end] {
		objects = append(objects, historyTimelineObject(s.Seed, repository, run.ID, start+position, event))
	}
	if end < len(events) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(objects)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic issue timeline")
		return
	}
	writeConditionalJSON(writer, request, body)
}
