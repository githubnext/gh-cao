package simulator

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/workqueue/declaration"
	"github.com/githubnext/gh-cao/server/workqueue"
)

func requestHistoryContents(t *testing.T, api *API, path, accept string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	return response
}

func TestHistoryWorkQueueEvidenceMatchesNativeInventoryReaders(t *testing.T) {
	scenario := Scenario{Name: "work-queue", Seed: 42, Repositories: 4,
		History: &History{Days: 1, RunsPerDay: 8, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryGitRefTestAPI(t, scenario)
	const raw = "application/vnd.github.raw+json"
	// repo-00001 observes a ledger, repo-00002 does not declare a queue, repo-00003
	// declares one without publishing the branch and repo-00004 does not declare.
	for index, want := range map[string]struct{ declared, ledger bool }{
		"00001": {true, true}, "00002": {false, false}, "00003": {true, false}, "00004": {false, false},
	} {
		repo := "/repos/simulator/repo-" + index
		config := requestHistoryContents(t, api, repo+"/contents/"+declaration.Path+"?ref=main", "")
		var file struct {
			Type, Encoding, Content string
		}
		if err := json.Unmarshal(config.Body.Bytes(), &file); err != nil || config.Code != http.StatusOK || file.Type != "file" || file.Encoding != "base64" {
			t.Fatalf("%s aw.json: %d %s", index, config.Code, config.Body)
		}
		decoded, err := base64.StdEncoding.DecodeString(file.Content)
		if err != nil {
			t.Fatal(err)
		}
		settings, err := declaration.Read(decoded)
		if err != nil || (settings != "") != want.declared {
			t.Fatalf("%s declaration %q, %v; want declared=%v", index, settings, err, want.declared)
		}
		ledger := requestHistoryContents(t, api, repo+"/contents"+workqueue.Endpoint[len("/contents"):], raw)
		if !want.ledger {
			if ledger.Code != http.StatusNotFound {
				t.Fatalf("%s ledger status %d, want 404", index, ledger.Code)
			}
			continue
		}
		activity, err := workqueue.Read("simulator/repo-"+index, ledger.Body.Bytes())
		if ledger.Code != http.StatusOK || err != nil || activity.Items < historyWorkQueueMinItems ||
			activity.Claims == 0 || activity.Finished == 0 || activity.Timed != activity.Finished {
			t.Fatalf("%s ledger: %d %+v %v", index, ledger.Code, activity, err)
		}
		if ledger.Header().Get("ETag") == "" {
			t.Fatal("ledger must revalidate")
		}
		replay := newHistoryGitRefTestAPI(t, scenario)
		if again := requestHistoryContents(t, replay, repo+"/contents"+workqueue.Endpoint[len("/contents"):], raw); !bytes.Equal(again.Body.Bytes(), ledger.Body.Bytes()) {
			t.Fatal("ledger is not deterministic for a seed")
		}
	}
	if other := requestHistoryContents(t, api, "/repos/simulator/repo-00001/contents/work-queue.jsonl?ref=main", raw); other.Code != http.StatusNotFound {
		t.Fatalf("ledger must live only on the work-queue branch: %d", other.Code)
	}
	if bad := requestHistoryContents(t, api, "/repos/simulator/repo-00001/contents/"+declaration.Path+"?ref=other", ""); bad.Code != http.StatusNotFound {
		t.Fatalf("unknown ref: %d", bad.Code)
	}
}

func TestHistoryWorkQueueLedgerIsValidForEverySeed(t *testing.T) {
	for seed := int64(0); seed < 500; seed++ {
		scenario := Scenario{Seed: seed, Repositories: 1, History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"}}
		if _, err := workqueue.Read("simulator/repo-00001", scenario.historyWorkQueueLedgerBytes(1)); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}
