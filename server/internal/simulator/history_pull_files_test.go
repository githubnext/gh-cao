package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

type historyPullFilesFixture struct {
	scenario Scenario
	api      *API
	repo     string
	number   int64
	diff     historyPullDiff
}

func newHistoryPullFilesFixture(t *testing.T) historyPullFilesFixture {
	t.Helper()
	scenario := Scenario{Name: "pull-files", Seed: 23, Repositories: 1,
		History: &History{Days: 5, RunsPerDay: 400, AsOf: "2026-12-08T00:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	fixture := historyPullFilesFixture{scenario: scenario, api: api, repo: scenario.historyRepositoryName(1)}
	for offset := range scenario.History.Days * scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, offset)
		if historySafeOutputKind(run, scenario.Seed) != "create_pull_request" {
			continue
		}
		if diff := historyPullDiffOf(scenario.Seed, run.ID); len(diff.Files) > len(fixture.diff.Files) {
			fixture.number, fixture.diff = run.ID, diff
		}
	}
	if len(fixture.diff.Files) < 25 {
		t.Fatalf("fixture needs a multi-page pull request, got %d files", len(fixture.diff.Files))
	}
	return fixture
}

func (f historyPullFilesFixture) get(t *testing.T, method, path, validator string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v3"+path, nil)
	req.Header.Set("If-None-Match", validator)
	res := httptest.NewRecorder()
	f.api.ServeHTTP(res, req)
	return res
}

func TestHistoryPullFilesPagesAgreeWithPullDetail(t *testing.T) {
	f := newHistoryPullFilesFixture(t)
	root := fmt.Sprintf("/repos/%s/pulls/%d", f.repo, f.number)
	res := f.get(t, http.MethodGet, root, "")
	if res.Code != http.StatusOK {
		t.Fatalf("pull detail: %d", res.Code)
	}
	var detail struct {
		ChangedFiles int `json:"changed_files"`
		Additions    int `json:"additions"`
		Deletions    int `json:"deletions"`
		Commits      int `json:"commits"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.ChangedFiles != len(f.diff.Files) || detail.Commits < 1 {
		t.Fatalf("detail does not describe the diff: %+v", detail)
	}
	type file struct {
		SHA, Filename, Status, Patch  string
		PreviousFilename              string `json:"previous_filename"`
		Additions, Deletions, Changes int
		BlobURL                       string `json:"blob_url"`
	}
	var listed []file
	var additions, deletions, pages int
	for page := 1; ; page++ {
		res := f.get(t, http.MethodGet, fmt.Sprintf("%s/files?per_page=10&page=%d", root, page), "")
		if res.Code != http.StatusOK || res.Header().Get("ETag") == "" {
			t.Fatalf("page %d: %d %v", page, res.Code, res.Header())
		}
		var batch []map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &batch); err != nil {
			t.Fatal(err)
		}
		var typed []file
		if err := json.Unmarshal(res.Body.Bytes(), &typed); err != nil {
			t.Fatal(err)
		}
		more := strings.Contains(res.Header().Get("Link"), `rel="next"`)
		if more != (len(listed)+len(typed) < len(f.diff.Files)) || len(typed) > 10 {
			t.Fatalf("page %d has %d files, link %q", page, len(typed), res.Header().Get("Link"))
		}
		for index, item := range typed {
			if item.Changes != item.Additions+item.Deletions || len(item.SHA) != 40 || !strings.Contains(item.BlobURL, "/blob/") ||
				(item.Status == "renamed") != (item.PreviousFilename != "") ||
				(item.Patch != "") != (item.Changes > 0 && item.Changes <= historyPullPatchMaxChanges) {
				t.Fatalf("invalid file %+v (%v)", item, batch[index])
			}
			additions += item.Additions
			deletions += item.Deletions
		}
		listed = append(listed, typed...)
		pages++
		if !more {
			break
		}
	}
	names := make([]string, len(listed))
	for index, item := range listed {
		names[index] = item.Filename
	}
	if len(listed) != detail.ChangedFiles || additions != detail.Additions || deletions != detail.Deletions || pages < 3 ||
		!slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Fatalf("pages disagree with detail: %d files, +%d -%d over %d pages, want %+v", len(listed), additions, deletions, pages, detail)
	}
	if res := f.get(t, http.MethodGet, fmt.Sprintf("%s/files?per_page=100&page=%d", root, 1+len(listed)), ""); res.Code != http.StatusOK || res.Body.String() != "[]" {
		t.Fatalf("page past the end: %d %q", res.Code, res.Body.String())
	}
	if res := f.get(t, http.MethodGet, root+"/files", ""); res.Code != http.StatusOK || len(res.Body.Bytes()) == 0 ||
		(len(listed) > 30) != strings.Contains(res.Header().Get("Link"), `rel="next"`) {
		t.Fatalf("default page size is 30: %d %v", res.Code, res.Header())
	}
}

func TestHistoryPullFilesContractAndErrors(t *testing.T) {
	f := newHistoryPullFilesFixture(t)
	path := fmt.Sprintf("/repos/%s/pulls/%d/files?per_page=100", f.repo, f.number)
	first := f.get(t, http.MethodGet, path, "")
	tag := first.Header().Get("ETag")
	restarted, err := NewAPIHandler(f.scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	f.api = restarted
	replay := f.get(t, http.MethodGet, path, `"unrelated"`)
	if tag == "" || replay.Header().Get("ETag") != tag || replay.Body.String() != first.Body.String() {
		t.Fatal("file list must be identical after a restart")
	}
	if res := f.get(t, http.MethodGet, path, tag); res.Code != http.StatusNotModified || res.Body.Len() != 0 {
		t.Fatalf("conditional read: %d", res.Code)
	}
	for _, bad := range []string{"per_page=0", "per_page=101", "page=0", "page=x", "state=open", "per_page=5&per_page=6", "page="} {
		res := f.get(t, http.MethodGet, fmt.Sprintf("/repos/%s/pulls/%d/files?%s", f.repo, f.number, bad), "")
		if res.Code != http.StatusBadRequest || res.Header().Get("ETag") != "" {
			t.Fatalf("query %q: %d", bad, res.Code)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		if res := f.get(t, method, path, ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
			t.Fatalf("%s: %d %v", method, res.Code, res.Header())
		}
	}
	for _, missing := range []string{
		fmt.Sprintf("/repos/%s/pulls/%d/files", "simulator/repo-00002", f.number),
		fmt.Sprintf("/repos/%s/issues/%d/files", f.repo, f.number),
		fmt.Sprintf("/repos/%s/pulls/%d/files", f.repo, f.number+1),
		fmt.Sprintf("/repos/%s/pulls/0%d/files", f.repo, f.number),
		fmt.Sprintf("/repos/%s/pulls/%d/files/extra", f.repo, f.number),
	} {
		if res := f.get(t, http.MethodGet, missing, "*"); res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
			t.Fatalf("%s: %d", missing, res.Code)
		}
	}
	// The next-page link preserves per_page.
	if link := f.get(t, http.MethodGet, fmt.Sprintf("/repos/%s/pulls/%d/files?per_page=5", f.repo, f.number), "").Header().Get("Link"); !strings.Contains(link, "per_page=5") || !strings.Contains(link, "page=2") {
		t.Fatalf("link %q", link)
	}
}

func TestHistoryPullFilesUsesScenarioFaultsAndQuota(t *testing.T) {
	scenario := Scenario{Name: "pull-files-faults", Seed: 17, Repositories: 1,
		History:   &History{Days: 1, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"},
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 2, Window: "1m"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/repos/simulator/repo-00001/pulls/%d/files", historyPullFixtureRun(t, scenario).ID)
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusForbidden} {
		res := httptest.NewRecorder()
		api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if res.Code != status || (res.Header().Get("ETag") != "") != (status == http.StatusOK) {
			t.Fatalf("files fault window/limit returned %d %v, want %d", res.Code, res.Header(), status)
		}
	}
}

func TestHistoryPullDiffIsReproducibleWithAnIndependentStream(t *testing.T) {
	a, b := historyPullDiffOf(7, 1234), historyPullDiffOf(7, 1234)
	if len(a.Files) == 0 || !slices.Equal(a.Files, b.Files) || a.HeadSHA != b.HeadSHA || a.Commits != b.Commits {
		t.Fatal("diff must be a pure function of seed and number")
	}
	different := 0
	for number := int64(1); number <= 50; number++ {
		if len(historyPullDiffOf(7, number).Files) != len(historyPullDiffOf(8, number).Files) {
			different++
		}
	}
	if different < 10 {
		t.Fatalf("seed barely changes the diff: %d/50", different)
	}
}

// The file count follows a rounded log-normal prior (median 3.5, sigma 1);
// compare the sample with its analytic quantiles within 15%.
func TestHistoryPullFileCountMatchesPrior(t *testing.T) {
	const samples = 40_000
	counts := make([]float64, samples)
	var status = map[string]int{}
	var files int
	var sizeCorr struct{ n, x, y, xx, yy, xy float64 }
	for index := range counts {
		diff := historyPullDiffOf(11, int64(index+1))
		counts[index] = float64(len(diff.Files))
		if len(diff.Files) == 0 || len(diff.Files) > historyPullFilesMax || diff.Commits < 1 {
			t.Fatalf("invalid diff: %d files, %d commits", len(diff.Files), diff.Commits)
		}
		var lines float64
		for _, file := range diff.Files {
			status[file.Status]++
			files++
			lines += float64(file.Additions + file.Deletions)
		}
		x, y := math.Log(counts[index]), math.Log(1+lines/counts[index])
		sizeCorr.n++
		sizeCorr.x += x
		sizeCorr.y += y
		sizeCorr.xx += x * x
		sizeCorr.yy += y * y
		sizeCorr.xy += x * y
	}
	slices.Sort(counts)
	for _, q := range []struct{ p, z float64 }{{0.05, -1.6449}, {0.50, 0}, {0.95, 1.6449}} {
		want := math.Max(1, math.Floor(math.Exp(historyPullFilesMu+historyPullFilesSigma*q.z)+0.5))
		got := counts[int(q.p*samples)]
		t.Logf("p%02.0f files: simulated %.0f, prior %.0f", q.p*100, got, want)
		if q.p == 0.5 {
			want = math.Exp(historyPullFilesMu) // an integer median is 3 or 4 around 3.5
		}
		if math.Abs(got-want) > 0.15*want && math.Abs(got-want) > 0.51 {
			t.Fatalf("p%.0f files %.0f outside 15%% of %.1f", q.p*100, got, want)
		}
	}
	for name, want := range map[string]float64{"added": 0.25, "removed": 0.05, "renamed": 0.05, "modified": 0.65} {
		if share := float64(status[name]) / float64(files); math.Abs(share-want) > 0.15*want {
			t.Fatalf("%s share %.3f, want %.2f", name, share, want)
		}
	}
	cov := sizeCorr.xy/sizeCorr.n - sizeCorr.x/sizeCorr.n*sizeCorr.y/sizeCorr.n
	corr := cov / math.Sqrt((sizeCorr.xx/sizeCorr.n-math.Pow(sizeCorr.x/sizeCorr.n, 2))*(sizeCorr.yy/sizeCorr.n-math.Pow(sizeCorr.y/sizeCorr.n, 2)))
	t.Logf("corr(log files, log lines per file) = %.3f", corr)
	if corr > -0.1 {
		t.Fatalf("files and lines per file must share the latent size draw, corr %.3f", corr)
	}
}
