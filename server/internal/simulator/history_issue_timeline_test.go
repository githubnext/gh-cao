package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"
)

type historyTimelineRow struct {
	ID        int64     `json:"id"`
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	Actor     struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"actor"`
	StateReason string `json:"state_reason"`
	Label       *struct {
		Name string `json:"name"`
	} `json:"label"`
	Assignee *struct {
		Login string `json:"login"`
	} `json:"assignee"`
	Source *struct {
		Issue struct {
			Number      int64           `json:"number"`
			PullRequest json.RawMessage `json:"pull_request"`
			URL         string          `json:"repository_url"`
		} `json:"issue"`
	} `json:"source"`
}

func historyTimelineScenario(runs int) Scenario {
	return Scenario{Name: "issue-timeline", Seed: 29, Repositories: 1,
		History: &History{Days: 1, RunsPerDay: runs, AsOf: "2026-12-01T00:00:00Z"}}
}

func TestHistoryIssueTimelineIsDeterministicAndConsistent(t *testing.T) {
	scenario := historyTimelineScenario(400)
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(method, path, tag string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v3"+path, nil)
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		return res
	}
	root := "/repos/simulator/repo-00001"
	asOf, _ := time.Parse(time.RFC3339, scenario.History.AsOf)
	kinds := map[string]int{}
	checked := 0
	for offset := range scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		kind := historySafeOutputKind(run, scenario.Seed)
		path := fmt.Sprintf("%s/issues/%d/timeline", root, run.ID)
		res := get(http.MethodGet, path, "")
		if kind != "create_issue" {
			if res.Code != http.StatusNotFound {
				t.Fatalf("run %d of kind %q has timeline status %d", run.ID, kind, res.Code)
			}
			continue
		}
		var rows []historyTimelineRow
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &rows) != nil || len(rows) == 0 {
			t.Fatalf("issue timeline = %d %s", res.Code, res.Body)
		}
		checked++
		if again := get(http.MethodGet, path, `"other"`); !bytes.Equal(again.Body.Bytes(), res.Body.Bytes()) {
			t.Fatal("timeline changed on replay")
		}
		tag := res.Header().Get("ETag")
		if replay := get(http.MethodGet, path, tag); tag == "" || replay.Code != http.StatusNotModified || replay.Body.Len() != 0 {
			t.Fatalf("conditional timeline read = %d", replay.Code)
		}
		issue := get(http.MethodGet, fmt.Sprintf("%s/issues/%d", root, run.ID), "")
		var detail struct {
			CreatedAt   time.Time  `json:"created_at"`
			ClosedAt    *time.Time `json:"closed_at"`
			StateReason *string    `json:"state_reason"`
		}
		if err := json.Unmarshal(issue.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		if rows[0].Event != "labeled" || rows[0].Label == nil || rows[0].Label.Name != historyTimelineLabel || !rows[0].CreatedAt.After(detail.CreatedAt) {
			t.Fatalf("first event must label the published issue: %+v", rows[0])
		}
		if !slices.IsSortedFunc(rows, func(a, b historyTimelineRow) int { return a.CreatedAt.Compare(b.CreatedAt) }) {
			t.Fatal("timeline is not chronological")
		}
		last := rows[len(rows)-1]
		if (detail.ClosedAt != nil) != (last.Event == "closed") {
			t.Fatalf("closed event disagrees with the issue: closed_at=%v last=%+v", detail.ClosedAt, last)
		}
		if detail.ClosedAt != nil && (!last.CreatedAt.Equal(*detail.ClosedAt) || last.StateReason != *detail.StateReason) {
			t.Fatalf("closed event %+v differs from issue %+v", last, detail)
		}
		for _, row := range rows {
			kinds[row.Event]++
			if row.CreatedAt.After(asOf) || row.Actor.Login == "" {
				t.Fatalf("event outside observed history or without actor: %+v", row)
			}
			if row.Event == "assigned" && (row.Assignee == nil || row.Assignee.Login != "Copilot") {
				t.Fatalf("assignment is not to the coding agent: %+v", row)
			}
			if row.Event == "cross-referenced" {
				number := row.Source.Issue.Number
				pull := get(http.MethodGet, fmt.Sprintf("%s/pulls/%d", root, number), "")
				if pull.Code != http.StatusOK || len(row.Source.Issue.PullRequest) == 0 {
					t.Fatalf("cross-reference targets no synthetic pull request %d: %d", number, pull.Code)
				}
			}
		}
	}
	if checked == 0 || kinds["labeled"] != checked || kinds["assigned"] == 0 || kinds["copilot_work_started"] != kinds["assigned"] {
		t.Fatalf("unexpected coverage over %d issues: %v", checked, kinds)
	}
	t.Logf("issues=%d events=%v", checked, kinds)
}

func TestHistoryIssueTimelineContract(t *testing.T) {
	scenario := historyTimelineScenario(300)
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v3"+path, nil)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		return res
	}
	var run HistoricalRun
	for offset := range scenario.History.RunsPerDay {
		run = scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) == "create_issue" {
			if full := do(http.MethodGet, fmt.Sprintf("/repos/simulator/repo-00001/issues/%d/timeline", run.ID)); full.Code == http.StatusOK &&
				bytes.Count(full.Body.Bytes(), []byte(`"event"`)) >= 3 {
				break
			}
		}
	}
	path := fmt.Sprintf("/repos/simulator/repo-00001/issues/%d/timeline", run.ID)
	var all []historyTimelineRow
	if err := json.Unmarshal(do(http.MethodGet, path).Body.Bytes(), &all); err != nil || len(all) < 3 {
		t.Fatalf("need a multi-event timeline: %v %d", err, len(all))
	}
	first := do(http.MethodGet, path+"?per_page=2")
	var page []historyTimelineRow
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil || len(page) != 2 || first.Header().Get("Link") == "" ||
		first.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("first page = %d %v %s", first.Code, first.Header(), first.Body)
	}
	second := do(http.MethodGet, path+"?per_page=2&page=2")
	var rest []historyTimelineRow
	if err := json.Unmarshal(second.Body.Bytes(), &rest); err != nil || rest[0].ID != all[2].ID {
		t.Fatalf("second page does not continue the first: %v %s", err, second.Body)
	}
	for _, bad := range []string{"?per_page=0", "?per_page=101", "?page=0", "?page=x", "?unknown=1", "?per_page="} {
		if res := do(http.MethodGet, path+bad); res.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", bad, res.Code)
		}
	}
	if res := do(http.MethodPost, path); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("mutation = %d %v", res.Code, res.Header())
	}
	for _, missing := range []string{
		"/repos/simulator/repo-00002/issues/" + strconv.FormatInt(run.ID, 10) + "/timeline",
		"/repos/simulator/repo-00001/issues/0/timeline",
		"/repos/simulator/repo-00001/pulls/" + strconv.FormatInt(run.ID, 10) + "/timeline",
		path + "/extra",
	} {
		if res := do(http.MethodGet, missing); res.Code != http.StatusNotFound {
			t.Fatalf("%s = %d, want 404", missing, res.Code)
		}
	}
}

func TestHistoryIssueTimelineMatchesFittedPrior(t *testing.T) {
	scenario := historyTimelineScenario(6000)
	scenario.defaults()
	asOf, _ := time.Parse(time.RFC3339, scenario.History.AsOf)
	issues, assigned := 0, 0
	for offset := range scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) != "create_issue" {
			continue
		}
		issues++
		published := run.CreatedAt.Add(time.Hour)
		events := scenario.historyIssueTimeline("simulator/repo-00001", 1, offset, run, published, nil, asOf.Add(24*time.Hour))
		if slices.ContainsFunc(events, func(event historyTimelineEvent) bool { return event.Event == "assigned" }) {
			assigned++
		}
		if again := scenario.historyIssueTimeline("simulator/repo-00001", 1, offset, run, published, nil, asOf.Add(24*time.Hour)); !slices.Equal(again, events) {
			t.Fatalf("run %d timeline is not reproducible", run.ID)
		}
	}
	// The binomial standard error of the share over ~700 issues is about 1.6 points.
	if share := float64(assigned) / float64(issues); issues < 500 || math.Abs(share-historyTimelineAssignShare) > 0.06 {
		t.Fatalf("assigned share = %.3f over %d issues, want %.2f", share, issues, historyTimelineAssignShare)
	}
	for _, lag := range []struct{ median, sigma float64 }{
		{historyTimelineAssignMedianSeconds, historyTimelineAssignSigma},
		{historyTimelineStartMedianSeconds, historyTimelineStartSigma},
		{historyTimelineFinishMedianSeconds, historyTimelineFinishSigma},
	} {
		rng := rand.New(rand.NewPCG(1, 2)) // #nosec G115,G404 -- reproducible simulation, not security.
		sample := make([]float64, 20000)
		for i := range sample {
			sample[i] = historyTimelineLag(rng, lag.median, lag.sigma).Seconds()
		}
		slices.Sort(sample)
		p50, p95 := sample[len(sample)/2], sample[len(sample)*95/100]
		wantP95 := lag.median * math.Exp(1.6449*lag.sigma)
		if math.Abs(p50/lag.median-1) > 0.15 || math.Abs(p95/wantP95-1) > 0.15 {
			t.Fatalf("lag quantiles p50/p95 = %.1f/%.1f, want %.1f/%.1f", p50, p95, lag.median, wantP95)
		}
	}
}
