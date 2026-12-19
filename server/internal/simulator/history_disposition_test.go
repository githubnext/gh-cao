package simulator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/mining"
)

// Real repositories resolve a share of agent-authored issues and pull requests.
// The simulator must publish that share deterministically, through the same REST
// objects the native lifecycle refresh reads, so adoption dispositions exist.
func TestHistorySafeOutputDispositionsAreDeterministicAndEvaluable(t *testing.T) {
	scenario := Scenario{Name: "disposition", Seed: 23, Repositories: 6,
		History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	asOf, _ := time.Parse(time.RFC3339, scenario.History.AsOf)
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	read := func(handler http.Handler, path string) []byte {
		t.Helper()
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v3"+path, nil))
		if res.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, res.Code)
		}
		return res.Body.Bytes()
	}
	type listed struct {
		Number int64 `json:"number"`
	}
	signals := map[string]int{}
	var published, disposed int
	for repository := range scenario.Repositories {
		name := scenario.historyRepositoryName(repository + 1)
		states := map[string]map[int64]bool{"open": {}, "closed": {}}
		for offset := range scenario.History.Days * scenario.History.RunsPerDay {
			run := scenario.HistoricalRun(repository, offset)
			kind := historySafeOutputKind(run, scenario.Seed)
			if kind == "" {
				continue
			}
			category := "issues"
			if kind == "create_pull_request" {
				category = "pulls"
			}
			path := fmt.Sprintf("/repos/%s/%s/%d", name, category, run.ID)
			body := read(api, path)
			if string(body) != string(read(fresh, path)) {
				t.Fatalf("%s differs between handlers with a fixed seed", path)
			}
			var object mining.Object
			if err := json.Unmarshal(body, &object); err != nil {
				t.Fatal(err)
			}
			var created struct {
				CreatedAt time.Time `json:"created_at"`
			}
			_ = json.Unmarshal(body, &created)
			published++
			outcome := mining.Outcome{Repository: name, Number: object.Number, PullRequest: kind == "create_pull_request",
				URL: object.URL, State: object.State, StateReason: object.StateReason, Merged: object.Merged,
				UpdatedAt: object.UpdatedAt, ObservedAt: asOf, Source: "github-api"}
			if object.State == "open" {
				states["open"][run.ID] = true
				if object.ClosedAt != nil || object.Merged || object.MergedAt != nil || object.MergedBy != nil || object.ClosedBy != nil {
					t.Fatalf("open object %d carries a disposition", run.ID)
				}
			} else {
				disposed++
				states["closed"][run.ID] = true
				if object.ClosedAt == nil || object.ClosedAt.Before(created.CreatedAt) || object.ClosedAt.After(asOf) ||
					!object.UpdatedAt.Equal(*object.ClosedAt) {
					t.Fatalf("closed object %d has inconsistent timestamps", run.ID)
				}
				if kind == "create_pull_request" {
					if !object.Merged || object.MergedAt == nil || object.MergedBy == nil || object.MergedBy.Type != "User" {
						t.Fatalf("closed pull request %d is not merged by a human", run.ID)
					}
					outcome.DispositionAt, outcome.CloseActor = object.MergedAt, object.MergedBy.Type
				} else {
					if object.ClosedBy == nil || object.ClosedBy.Type != "User" ||
						(object.StateReason != "completed" && object.StateReason != "not_planned") {
						t.Fatalf("closed issue %d lacks a human closing reason", run.ID)
					}
					outcome.DispositionAt, outcome.CloseActor = object.ClosedAt, object.ClosedBy.Type
				}
			}
			outputType := kind
			signals[outcome.EvaluateSafeOutput(outputType).Status+"/"+kind]++
		}
		for _, filter := range []string{"open", "closed"} {
			for _, category := range []string{"issues", "pulls"} {
				var rows []listed
				if err := json.Unmarshal(read(api, fmt.Sprintf("/repos/%s/%s?state=%s&per_page=100", name, category, filter)), &rows); err != nil {
					t.Fatal(err)
				}
				for _, row := range rows {
					if !states[filter][row.Number] {
						t.Fatalf("state=%s list contains %d, which detail reports otherwise", filter, row.Number)
					}
					delete(states[filter], row.Number)
				}
			}
		}
		for filter, remaining := range states {
			if len(remaining) != 0 {
				t.Fatalf("state=%s listings omitted %d objects", filter, len(remaining))
			}
		}
	}
	if share := float64(disposed) / float64(published); published < 300 || share < 0.3 || share > 0.5 {
		t.Fatalf("disposed share %.2f of %d publications, want about 0.4", share, published)
	}
	for _, want := range []string{"pending/create_issue", "accepted/create_issue", "rejected/create_issue",
		"pending/create_pull_request", "accepted/create_pull_request"} {
		if signals[want] == 0 {
			t.Errorf("no %s dispositions in %v", want, signals)
		}
	}
}
