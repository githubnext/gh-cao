package simulator

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSyntheticHistoryUsageArchive(t *testing.T) {
	scenario := Scenario{Name: "uas-archive", Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var previous []byte
	for range 2 {
		response := httptest.NewRecorder()
		api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"http://127.0.0.1/api/v3/repos/simulator/repo-00002/actions/artifacts/2/zip", nil))
		if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/zip" ||
			response.Header().Get("X-RateLimit-Remaining") == "" {
			t.Fatalf("artifact download: status=%d headers=%v", response.Code, response.Header())
		}
		content := response.Body.Bytes()
		if previous != nil && !bytes.Equal(previous, content) {
			t.Fatal("synthetic UAS ZIP must be deterministic")
		}
		previous = bytes.Clone(content)
		archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
		if err != nil {
			t.Fatal(err)
		}
		if len(archive.File) != 3 || archive.File[0].Name != "aw_info.json" || archive.File[1].Name != "aw_session.jsonl" || archive.File[2].Name != "github_rate_limits.jsonl" {
			t.Fatal("usage ZIP must contain only exact-attempt identity, the UAS and GitHub API accounting")
		}
	}
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		"http://127.0.0.1/repos/simulator/repo-00001/actions/artifacts/2/zip", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("another repository's artifact must not be downloadable: %d", response.Code)
	}
}

func TestSyntheticHistoryPaginatesAndRestrictsSevenDays(t *testing.T) {
	asOf := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	scenario := Scenario{
		Name: "enterprise-history", Repositories: 50_000,
		History: &History{Days: 14, RunsPerDay: 1, AsOf: asOf.Format(time.RFC3339)},
	}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []int{1, 500} {
		response := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"http://127.0.0.1/api/v3/installation/repositories?page="+strconv.Itoa(page)+"&per_page=100", nil)
		api.ServeHTTP(response, request)
		var body struct {
			Total        int `json:"total_count"`
			Repositories []struct {
				FullName string `json:"full_name"`
			} `json:"repositories"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if response.Code != http.StatusOK || len(body.Repositories) != 100 || body.Total != 50_000 {
			t.Fatalf("enterprise repository page %d = %+v", page, body)
		}
		if page == 1 && !strings.Contains(response.Header().Get("Link"), "page=2") {
			t.Fatal("repository enumeration lost the next-page link")
		}
		if page == 500 && (body.Repositories[99].FullName != "simulator/repo-50000" || response.Header().Get("Link") != "") {
			t.Fatal("final enterprise repository page is incorrect")
		}
	}
	created := asOf.Add(-7*24*time.Hour+time.Second).Format(time.RFC3339) + ".." + asOf.Format(time.RFC3339)
	total := 0
	for page := 1; page <= 4; page++ {
		response := httptest.NewRecorder()
		path := "http://127.0.0.1/api/v3/repos/simulator/repo-50000/actions/runs?per_page=2&page=" +
			strconv.Itoa(page) + "&created=" + url.QueryEscape(created)
		api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		var body struct {
			Total int             `json:"total_count"`
			Runs  []HistoricalRun `json:"workflow_runs"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if response.Code != http.StatusOK || body.Total != 7 {
			t.Fatal("synthetic API did not apply the seven-day created filter")
		}
		for _, run := range body.Runs {
			if run.CreatedAt.Before(asOf.Add(-7*24*time.Hour)) || run.ID != scenario.HistoricalRun(49_999, total).ID {
				t.Fatal("paginated history returned a run outside the horizon or in the wrong order")
			}
			total++
		}
	}
	if total != 7 {
		t.Fatalf("windowed historical runs = %d, want 7", total)
	}
}

func TestSyntheticHistoryServesNativeCollectionEndpoints(t *testing.T) {
	asOf := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	scenario := Scenario{Name: "native-history", Repositories: 2,
		History: &History{Days: 3, RunsPerDay: 1, AsOf: asOf.Format(time.RFC3339)}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, target any) {
		t.Helper()
		response := httptest.NewRecorder()
		api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", path, response.Code, response.Body.String())
		}
		if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
			t.Fatal(err)
		}
	}
	var workflows struct {
		Workflows []struct {
			ID   int64  `json:"id"`
			Path string `json:"path"`
		} `json:"workflows"`
	}
	get("/repos/simulator/repo-00002/actions/workflows?per_page=100&page=1", &workflows)
	if len(workflows.Workflows) != 1 || !strings.HasSuffix(workflows.Workflows[0].Path, ".lock.yml") {
		t.Fatalf("native workflows = %+v", workflows)
	}
	type nativeRun struct {
		ID         int64     `json:"id"`
		Attempt    int       `json:"run_attempt"`
		Event      string    `json:"event"`
		Path       string    `json:"path"`
		CreatedAt  time.Time `json:"created_at"`
		StartedAt  time.Time `json:"run_started_at"`
		HTMLURL    string    `json:"html_url"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	var runs struct {
		Runs []nativeRun `json:"workflow_runs"`
	}
	since := url.QueryEscape(">=" + asOf.Add(-36*time.Hour).Format(time.RFC3339))
	get(fmt.Sprintf("/repos/simulator/repo-00002/actions/workflows/%d/runs?per_page=100&page=1&created=%s", workflows.Workflows[0].ID, since), &runs)
	if len(runs.Runs) != 2 {
		t.Fatalf("native runs since lower bound = %d, want 2", len(runs.Runs))
	}
	run := runs.Runs[0]
	if run.Path != workflows.Workflows[0].Path || run.Repository.FullName != "simulator/repo-00002" || run.ID != scenario.HistoricalRun(1, 0).ID {
		t.Fatalf("native run identity = %+v", run)
	}
	if run.Event != "schedule" {
		t.Fatalf("native run must carry its GitHub trigger event: %+v", run)
	}
	if run.StartedAt.IsZero() || !run.StartedAt.Equal(run.CreatedAt) ||
		run.HTMLURL != fmt.Sprintf("https://github.com/simulator/repo-00002/actions/runs/%d", run.ID) {
		t.Fatalf("native run must carry run_started_at and html_url like the GitHub API: %+v", run)
	}
	var attempt nativeRun
	get(fmt.Sprintf("/repos/simulator/repo-00002/actions/runs/%d/attempts/%d", run.ID, run.Attempt), &attempt)
	if attempt != run {
		t.Fatalf("native attempt = %+v, want %+v", attempt, run)
	}
	var artifacts struct {
		Artifacts []any `json:"artifacts"`
	}
	get(fmt.Sprintf("/repos/simulator/repo-00002/actions/runs/%d/artifacts?per_page=100&page=1&name=usage", run.ID), &artifacts)
	var jobs struct {
		Jobs []struct {
			ID         int64   `json:"id"`
			RunID      int64   `json:"run_id"`
			Name       string  `json:"name"`
			Conclusion *string `json:"conclusion"`
		} `json:"jobs"`
	}
	get(fmt.Sprintf("/repos/simulator/repo-00002/actions/runs/%d/attempts/1/jobs?per_page=100&page=1", run.ID), &jobs)
	if len(artifacts.Artifacts) != 1 || len(jobs.Jobs) != 1 || jobs.Jobs[0].Name != "agent" ||
		jobs.Jobs[0].RunID != run.ID || jobs.Jobs[0].ID != run.ID {
		t.Fatalf("native history must expose one usage artifact and the agent job: %+v", jobs.Jobs)
	}
	if want := scenario.HistoricalRun(1, 0).Conclusion; (jobs.Jobs[0].Conclusion == nil) != (want == nil) ||
		(want != nil && *jobs.Jobs[0].Conclusion != *want) {
		t.Fatalf("job conclusion %v must follow run conclusion %v", jobs.Jobs[0].Conclusion, want)
	}
}

func TestSyntheticLakeIsDeterministicAndManifested(t *testing.T) {
	scenario := Scenario{
		Name: "lake", Repositories: 2,
		History: &History{Days: 14, RunsPerDay: 2, AsOf: "2026-10-01T12:00:00Z"},
	}
	var previous []byte
	for attempt := 0; attempt < 2; attempt++ {
		directory := t.TempDir()
		result, err := scenario.WriteLake(t.Context(), directory, 7)
		if err != nil {
			t.Fatal(err)
		}
		if result.Runs != 28 || result.Repositories != 2 {
			t.Fatalf("synthetic lake counts = %+v", result)
		}
		content, err := os.ReadFile(filepath.Join(directory, "gh-aw-logs-runs/synthetic.jsonl")) // #nosec G304 -- generated file in the test's temporary lake.
		if err != nil {
			t.Fatal(err)
		}
		if attempt != 0 && string(content) != string(previous) {
			t.Fatal("synthetic canonical evidence is not deterministic")
		}
		previous = content
		manifest, err := os.ReadFile(filepath.Join(directory, "payload-hashes.json")) // #nosec G304 -- generated manifest in the test's temporary lake.
		if err != nil {
			t.Fatal(err)
		}
		var hashes map[string]string
		if err := json.Unmarshal(manifest, &hashes); err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(content)
		if hashes["gh-aw-logs-runs/synthetic.jsonl"] != hex.EncodeToString(hash[:]) {
			t.Fatal("synthetic evidence manifest has an invalid hash")
		}
	}
}

func TestSyntheticHistoryServesCompilerVersionEvidence(t *testing.T) {
	scenario := Scenario{Name: "compiler-evidence", Repositories: 3,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, target any) {
		t.Helper()
		response := httptest.NewRecorder()
		api.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", path, response.Code, response.Body.String())
		}
		if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
			t.Fatal(err)
		}
	}
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	get("/repos/github/gh-aw/releases?per_page=100&page=1", &releases)
	stable := ""
	for _, release := range releases {
		if !release.Draft && !release.Prerelease {
			stable = release.Tag
			break
		}
	}
	if len(releases) != 100 || stable != HistoryLatestCompiler {
		t.Fatalf("gh-aw releases = %d entries, newest stable %q", len(releases), stable)
	}
	want := []string{HistoryLatestCompiler, historyStaleCompiler, HistoryLatestCompiler}
	shas := map[string]bool{}
	for index, version := range want {
		name := fmt.Sprintf("simulator/repo-%05d", index+1)
		var repository struct {
			DefaultBranch string `json:"default_branch"`
		}
		get("/repos/"+name, &repository)
		var commit struct {
			SHA string `json:"sha"`
		}
		get("/repos/"+name+"/commits/"+repository.DefaultBranch, &commit)
		if len(commit.SHA) != 40 || shas[commit.SHA] {
			t.Fatalf("%s head revision %q must be a unique 40-character SHA", name, commit.SHA)
		}
		shas[commit.SHA] = true
		var content struct {
			Type     string `json:"type"`
			Encoding string `json:"encoding"`
			Content  string `json:"content"`
		}
		get("/repos/"+name+"/contents/"+historyWorkflowPath+"?ref="+commit.SHA, &content)
		decoded, err := base64.StdEncoding.DecodeString(content.Content)
		if err != nil || content.Type != "file" || content.Encoding != "base64" ||
			!strings.Contains(string(decoded), `"compiler_version":"`+version+`"`) {
			t.Fatalf("%s lock file = %+v %q (%v), want compiler %s", name, content, decoded, err, version)
		}
	}
}
