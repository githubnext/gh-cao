package simulator

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"time"
)

// Placement of workflow GitHub API accounting on the run timeline and its
// mirror in the unified session (github_api.rate_limit events), fitted to 37
// completed Copilot attempts (35 success, 2 failure; 1,826 events) from one
// public gh-aw upstream, created 2026-12-19T05:27Z to 2026-12-20T07:00Z.
//
//   - The first call follows the run start by 59/60/66/69/74/94/125 s
//     (min/p5/p25/p50/p75/p95/max) and the last rate-limit snapshot precedes
//     the run's last update by 8.4/8.6/10.4/12.5/15.1/17.9/18.7 s. The agent
//     session starts about 205 s after the run does, so the first burst is
//     not at session start and the closing cluster is not at session end.
//   - Every event mirrors one artifact row (data and ordering, with provenance
//     path and index), and 44 of 45 sessions carry one further core response
//     row for the job listing made after the artifact was written: log-normal
//     delay (median 2.53 s, sigma 0.17) and 1/2/3/4/5/6/7 quota units at
//     5/25/2/5/5/1/1 of 44.
//   - The session interleaves the events with its own in time order: the head
//     before the session starts, the closing cluster after it ends.
var (
	githubUsageHeadQuantilesMillis = [7]int{59_100, 60_400, 66_200, 69_100, 74_000, 93_800, 125_100}
	githubUsageTailQuantilesMillis = [7]int{8_400, 8_600, 10_400, 12_500, 15_100, 17_900, 18_700}
)

const (
	githubUsageFinalPresent = 44.0 / 45
	githubUsageFinalMedianS = 2.53
	githubUsageFinalSigma   = 0.17
)

var githubUsageFinalUnits = [...]struct{ units, weight int }{{1, 5}, {2, 25}, {3, 2}, {4, 5}, {5, 5}, {6, 1}, {7, 1}}

// githubUsageTimeline is the attempt's accounting rows as written to the
// usage artifact, plus the optional later job listing seen only in the UAS.
type githubUsageTimeline struct {
	entries []githubUsageEntry
	final   *githubUsageEntry
}

// historyGitHubUsageTimeline places the accounting on the run timeline. Runs
// without a conclusion have no session and keep the session-anchored window.
func historyGitHubUsageTimeline(run HistoricalRun, seed int64, times historySessionTiming) githubUsageTimeline {
	if run.Conclusion == nil {
		return githubUsageTimeline{entries: historyGitHubUsageEntries(run, seed, times.start, times.end)}
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x3b7d19f, uint64(run.ID)<<2|uint64(run.Attempt&3))) // #nosec G115,G404 -- reproducible simulation, not security.
	head := run.startedAt().UTC().Add(time.Duration(historyClockQuantile(rng.Float64(), githubUsageHeadQuantilesMillis)) * time.Millisecond)
	// The calls precede the agent session and, with it, the run's remaining overhead.
	head = minTime(head, times.start.Add(-time.Second))
	head = maxTime(head, run.startedAt().UTC())
	last := times.completion.UTC().Add(-time.Duration(historyClockQuantile(rng.Float64(), githubUsageTailQuantilesMillis)) * time.Millisecond)
	last = maxTime(last, maxTime(times.end.UTC(), head.Add(time.Second)))

	// The closing cluster's length does not depend on its anchor; one probe
	// measures it so the last snapshot lands on the fitted instant.
	entries := historyGitHubUsageEntries(run, seed, head, last)
	entries = historyGitHubUsageEntries(run, seed, head, last.Add(-entries[len(entries)-1].at.Sub(last)))
	timeline := githubUsageTimeline{entries: entries}

	final := rand.New(rand.NewPCG(uint64(seed)^0x5c3e9b1, uint64(run.ID)<<2|uint64(run.Attempt&3))) // #nosec G115,G404 -- reproducible simulation, not security.
	if final.Float64() < githubUsageFinalPresent {
		previous := entries[len(entries)-1]
		var core githubUsageRow
		for i := len(entries) - 1; i >= 0; i-- {
			if entries[i].row.Resource == "core" {
				core = entries[i].row
				break
			}
		}
		units := githubUsageFinalUnits[0].units
		pick := final.IntN(44)
		for _, option := range githubUsageFinalUnits {
			if pick < option.weight {
				units = option.units
				break
			}
			pick -= option.weight
		}
		delay := time.Duration(githubUsageFinalMedianS * math.Exp(githubUsageFinalSigma*final.NormFloat64()) * float64(time.Second)).Round(time.Millisecond)
		// A run that ends with its session leaves no room after the closing
		// cluster; the listing is then made at the run's last update, never
		// after the run completed.
		at := minTime(previous.at.Add(delay), times.completion.UTC())
		row := githubUsageRow{Timestamp: at.UTC().Format("2006-01-02T15:04:05.000Z"), Source: "response_headers", Operation: opJobsAttempt,
			CredentialSource: "unknown", Resource: "core", Limit: githubUsageCoreLimit, Used: min(core.Used+units, githubUsageCoreLimit), Reset: core.Reset}
		row.Remaining = row.Limit - row.Used
		timeline.final = &githubUsageEntry{at: at, late: true, row: row}
	}
	return timeline
}

const opJobsAttempt = "actions.listJobsForWorkflowRunAttempt"

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// githubUsageEventData is the github_api.rate_limit payload: the artifact row
// without its timestamp.
type githubUsageEventData struct {
	CredentialSource string `json:"credentialSource,omitempty"`
	Limit            int    `json:"limit"`
	Operation        string `json:"operation"`
	Remaining        int    `json:"remaining"`
	Reset            string `json:"reset"`
	Resource         string `json:"resource"`
	Source           string `json:"source"`
	Used             int    `json:"used"`
}

type githubUsageEventProvenance struct {
	Component   string `json:"component"`
	Index       int    `json:"index"`
	Path        string `json:"path"`
	Phase       string `json:"phase"`
	TimestampMs int64  `json:"timestampMs"`
}

// githubUsageCursor merges the timeline's rows into a session in time order.
type githubUsageCursor struct {
	timeline githubUsageTimeline
	next     int
}

func (t githubUsageTimeline) cursor() *githubUsageCursor { return &githubUsageCursor{timeline: t} }

func (c *githubUsageCursor) entry(index int) (githubUsageEntry, bool) {
	if index < len(c.timeline.entries) {
		return c.timeline.entries[index], true
	}
	if index == len(c.timeline.entries) && c.timeline.final != nil {
		return *c.timeline.final, true
	}
	return githubUsageEntry{}, false
}

// appendThrough appends one github_api.rate_limit event for each pending row
// no later than until, in file order, so each carries its artifact line as
// provenance index. The session's own events keep their order around them.
func (c *githubUsageCursor) appendThrough(out []byte, until time.Time) ([]byte, error) {
	for {
		entry, ok := c.entry(c.next)
		// The later job listing follows every session event at its instant,
		// so it is only merged once the session has moved past it.
		if !ok || entry.at.After(until) || (entry.late && entry.at.Equal(until)) {
			return out, nil
		}
		row := entry.row
		data, err := json.Marshal(githubUsageEventData{CredentialSource: row.CredentialSource, Limit: row.Limit, Operation: row.Operation,
			Remaining: row.Remaining, Reset: row.Reset, Resource: row.Resource, Source: row.Source, Used: row.Used})
		if err != nil {
			return out, err
		}
		provenance, err := json.Marshal(githubUsageEventProvenance{Component: "github_api", Index: c.next, Path: historyGitHubUsageMember, Phase: "workflow", TimestampMs: entry.at.UnixMilli()})
		if err != nil {
			return out, err
		}
		out = append(out, `{"type":"github_api.rate_limit","provenance":`...)
		out = append(out, provenance...)
		out = append(out, `,"timestamp":"`...)
		out = append(out, row.Timestamp...)
		out = append(out, `","data":`...)
		out = append(out, data...)
		out = append(out, '}', '\n')
		c.next++
	}
}
