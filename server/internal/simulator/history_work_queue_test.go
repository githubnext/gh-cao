package simulator

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
	workqueueresolver "github.com/githubnext/gh-cao/server/internal/workqueue"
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

// historyGitDataSource serves the work-queue explorer's Git Data API reads from
// the simulator, as the GitHub App client does against GitHub.
type historyGitDataSource struct {
	t   *testing.T
	api *API
}

func (g historyGitDataSource) get(ctx context.Context, repository, endpoint, accept string, into any) (int, []byte) {
	g.t.Helper()
	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/repos/"+repository+"/git/"+endpoint, nil)
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	response := httptest.NewRecorder()
	g.api.ServeHTTP(response, request)
	if into != nil && response.Code == http.StatusOK {
		if err := json.Unmarshal(response.Body.Bytes(), into); err != nil {
			g.t.Fatal(err)
		}
	}
	return response.Code, response.Body.Bytes()
}

func (g historyGitDataSource) ResolveRef(ctx context.Context, _ int64, repository, ref, _ string) (string, githubapp.APIResponse, error) {
	var reference struct{ Object struct{ SHA string } }
	status, _ := g.get(ctx, repository, "ref/"+ref, "", &reference)
	if status == http.StatusNotFound {
		return "", githubapp.APIResponse{StatusCode: status}, githubapp.ErrNotFound
	}
	return reference.Object.SHA, githubapp.APIResponse{StatusCode: status}, nil
}

func (g historyGitDataSource) Tree(ctx context.Context, _ int64, repository, oid string) ([]githubapp.GitTreeEntry, githubapp.APIResponse, error) {
	var tree testGitTree
	status, _ := g.get(ctx, repository, "trees/"+oid+"?recursive=1", "", &tree)
	if status != http.StatusOK {
		return nil, githubapp.APIResponse{StatusCode: status}, githubapp.ErrNotFound
	}
	entries := make([]githubapp.GitTreeEntry, 0, len(tree.Entries))
	for _, entry := range tree.Entries {
		size := 0
		if entry.Size != nil {
			size = *entry.Size
		}
		entries = append(entries, githubapp.GitTreeEntry{Path: entry.Path, OID: entry.SHA, Mode: entry.Mode, Type: entry.Type, Size: int64(size)})
	}
	return entries, githubapp.APIResponse{StatusCode: status}, nil
}

func (g historyGitDataSource) Blob(ctx context.Context, _ int64, repository, oid string) ([]byte, githubapp.APIResponse, error) {
	status, body := g.get(ctx, repository, "blobs/"+oid, "application/vnd.github.raw", nil)
	if status != http.StatusOK {
		return nil, githubapp.APIResponse{StatusCode: status}, githubapp.ErrNotFound
	}
	return body, githubapp.APIResponse{StatusCode: status}, nil
}

type historyUnlimitedReads struct{}

func (historyUnlimitedReads) Reserve(context.Context, int64) error { return nil }
func (historyUnlimitedReads) Observe(_ context.Context, _ int64, _ githubapp.APIResponse, err error) error {
	return err
}

// The work-queue explorer reads aw.json and the work-queue branch through the
// Git Data API rather than the Contents API the inventory uses. Both must
// describe the same declarations and ledger, so the explorer shows what the
// fleet totals count.
func TestHistoryWorkQueueExplorerReadsDeclarationsThroughGitData(t *testing.T) {
	scenario := Scenario{Name: "work-queue-git-data", Seed: 42, Repositories: 4,
		History: &History{Days: 1, RunsPerDay: 8, AsOf: "2026-10-01T12:00:00Z"}}
	api := newHistoryGitRefTestAPI(t, scenario)
	resolver := &workqueueresolver.Resolver{
		InstallationFor:   func(context.Context, string) (int64, error) { return 1, nil },
		Source:            historyGitDataSource{t: t, api: api},
		Budget:            historyUnlimitedReads{},
		ControlRepository: "simulator/repo-00001",
	}
	for index, want := range map[string]struct{ declared, ledger bool }{
		"00001": {true, true}, "00002": {false, false}, "00003": {true, false}, "00004": {false, false},
	} {
		repository := "simulator/repo-" + index
		snapshot, err := resolver.Read(t.Context(), repository)
		if err != nil {
			t.Fatalf("%s: %v", index, err)
		}
		if !want.declared {
			if snapshot != nil {
				t.Fatalf("%s declares no queue but the explorer returned %+v", index, snapshot)
			}
			continue
		}
		if snapshot == nil || snapshot.Repository != repository || snapshot.Declaration == "" {
			t.Fatalf("%s declares a queue but the explorer returned %+v", index, snapshot)
		}
		if (snapshot.Ledger != nil) != want.ledger {
			t.Fatalf("%s ledger published = %v, want %v", index, snapshot.Ledger != nil, want.ledger)
		}
		if !want.ledger {
			continue
		}
		index, _ := strconv.Atoi(index)
		if snapshot.Ledger.Content != string(scenario.historyWorkQueueLedgerBytes(index)) || len(snapshot.Ledger.Commit) != 40 {
			t.Fatalf("ledger differs from the Contents API ledger: %+v", snapshot.Ledger)
		}
		if _, err := workqueue.Read(repository, []byte(snapshot.Ledger.Content)); err != nil {
			t.Fatal(err)
		}
	}
}
