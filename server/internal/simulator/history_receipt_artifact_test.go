package simulator

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestHistoryReceiptArtifactContract(t *testing.T) {
	const origin = "https://127.0.0.1:8443"
	const repo = "/repos/simulator/repo-00001-renamed"
	const storagePath = origin + historyArtifactStoragePrefix + "simulator/repo-00001-renamed/"
	scenario := Scenario{Name: "applied-receipt", Seed: 42, Repositories: 2, RenameRepositories: true,
		History: &History{Days: 2, RunsPerDay: 64, AsOf: "2026-12-01T00:00:00Z", ArtifactRetentionDays: 1}}
	api := newUsageArtifactAPI(t, scenario)
	restarted := newUsageArtifactAPI(t, scenario)
	redirectAPI, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	getStorage := func(target, etag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
		req.Header.Set("If-None-Match", etag)
		res := httptest.NewRecorder()
		storage.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("X-RateLimit-Resource") != "" {
			t.Fatalf("unexpected storage response: %d %v, want %d without quota", res.Code, res.Header(), want)
		}
		return res
	}

	seen := map[string]bool{}
	for i := range scenario.History.Days * scenario.History.RunsPerDay {
		run := scenario.HistoricalRun(0, i)
		kind := historySafeOutputKind(run, scenario.Seed)
		_, expired := scenario.History.historyArchiveExpiry(run)
		key := fmt.Sprintf("%s/%v", kind, expired)
		if seen[key] {
			continue
		}
		seen[key] = true
		list := fmt.Sprintf("%s/actions/runs/%d/artifacts", repo, run.ID)
		artifactID := historyReceiptIDBase + run.ID
		detail := fmt.Sprintf("%s/actions/artifacts/%d", repo, artifactID)
		if kind == "" {
			page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, list+"?name=safe-outputs-items", "", http.StatusOK))
			if page.Total != 0 || len(page.Artifacts) != 0 {
				t.Fatal("a run without a published object advertised a receipt")
			}
			requestUsageArtifact(t, api, http.MethodGet, detail, "", http.StatusNotFound)
			requestUsageArtifact(t, api, http.MethodGet, detail+"/zip", "", http.StatusNotFound)
			continue
		}
		first := requestUsageArtifact(t, api, http.MethodGet, "/api/v3"+list+"?per_page=1", "", http.StatusOK)
		page := readUsageArtifactPage(t, first)
		next, ok := strings.CutSuffix(strings.TrimPrefix(first.Header().Get("Link"), "<"), `>; rel="next"`)
		if page.Total != 2 || len(page.Artifacts) != 1 || page.Artifacts[0].Name != "usage" || !ok || !strings.Contains(next, "page=2&per_page=1") {
			t.Fatalf("first page = %+v; Link = %q", page, first.Header().Get("Link"))
		}
		second := requestUsageArtifact(t, api, http.MethodGet, next, "", http.StatusOK)
		listed := readUsageArtifactPage(t, second)
		if listed.Total != 2 || len(listed.Artifacts) != 1 || listed.Artifacts[0].ID != artifactID || second.Header().Get("Link") != "" {
			t.Fatalf("wrong second page: %+v", listed)
		}
		full := requestUsageArtifact(t, api, http.MethodGet, detail, "", http.StatusOK)
		metadata := readUsageArtifactDetail(t, full)
		if metadata.ID != artifactID || metadata.Name != historyReceiptName || metadata.Expired != expired || metadata.WorkflowRun.ID != run.ID ||
			metadata.WorkflowRun.SHA == "" || metadata.WorkflowRun.SHA != scenario.historyRunSHA(1, i) || metadata.Digest == "" || metadata.Size <= 0 {
			t.Fatalf("wrong receipt metadata: %+v", metadata)
		}
		var receiptPage struct {
			Total     int                   `json:"total_count"`
			Artifacts []usageArtifactDetail `json:"artifacts"`
		}
		filtered := list + "?per_page=1&name=safe-outputs-items"
		found := requestUsageArtifact(t, api, http.MethodGet, filtered, "", http.StatusOK)
		if err := json.Unmarshal(found.Body.Bytes(), &receiptPage); err != nil || receiptPage.Total != 1 ||
			len(receiptPage.Artifacts) != 1 || receiptPage.Artifacts[0] != metadata || found.Header().Get("Link") != "" || !bytes.Contains(second.Body.Bytes(), full.Body.Bytes()) {
			t.Fatalf("list and detail disagree: %s (%v)", found.Body, err)
		}
		for _, endpoint := range []string{filtered, detail} {
			original := requestUsageArtifact(t, api, http.MethodGet, endpoint, "", http.StatusOK)
			replay := requestUsageArtifact(t, restarted, http.MethodGet, endpoint, "", http.StatusOK)
			if etag := original.Header().Get("ETag"); etag == "" || replay.Header().Get("ETag") != etag || !bytes.Equal(replay.Body.Bytes(), original.Body.Bytes()) {
				t.Fatal("receipt metadata is not byte-stable across restarts")
			} else if cached := requestUsageArtifact(t, restarted, http.MethodGet, endpoint, "W/"+etag, http.StatusNotModified); cached.Body.Len() != 0 {
				t.Fatal("receipt metadata 304 has a body")
			}
		}
		destination := fmt.Sprintf("%s%d.zip", storagePath, artifactID)
		if expired {
			requestUsageArtifact(t, api, http.MethodGet, detail+"/zip", "*", http.StatusGone)
			requestUsageArtifact(t, redirectAPI, http.MethodGet, detail+"/zip", "*", http.StatusGone)
			getStorage(destination, "*", http.StatusGone)
			continue
		}
		archive := requestUsageArtifact(t, api, http.MethodGet, detail+"/zip", "", http.StatusOK)
		content := archive.Body.Bytes()
		if metadata.Size != len(content) || metadata.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256(content)) || archive.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatal("receipt ZIP does not match its advertised size/digest or lacks core quota")
		}
		etag := archive.Header().Get("ETag")
		if replay := requestUsageArtifact(t, restarted, http.MethodGet, detail+"/zip", "W/"+etag, http.StatusNotModified); etag == "" || replay.Body.Len() != 0 {
			t.Fatal("receipt ZIP 304 must preserve the strong validator and omit the body")
		}
		redirect := requestUsageArtifact(t, redirectAPI, http.MethodGet, detail+"/zip", "*", http.StatusFound)
		if redirect.Header().Get("Location") != destination || redirect.Header().Get("Cache-Control") != "no-store" || redirect.Header().Get("ETag") != "" {
			t.Fatalf("wrong receipt redirect: %v", redirect.Header())
		}
		blob := getStorage(destination, "", http.StatusOK)
		if !bytes.Equal(content, blob.Body.Bytes()) || blob.Header().Get("ETag") != etag || getStorage(destination, etag, http.StatusNotModified).Body.Len() != 0 {
			t.Fatal("receipt storage and direct response disagree")
		}
		for _, path := range []string{list, detail, detail + "/zip"} {
			if denied := requestUsageArtifact(t, api, http.MethodPost, path, "", http.StatusMethodNotAllowed); denied.Header().Get("Allow") != http.MethodGet {
				t.Fatal("receipt routes must reject mutations")
			}
		}
		for _, path := range []string{strings.Replace(detail, "00001-renamed", "00002", 1), strings.Replace(detail, "00001-renamed", "00001", 1), fmt.Sprintf("%s/actions/artifacts/0%d", repo, artifactID)} {
			requestUsageArtifact(t, api, http.MethodGet, path, "*", http.StatusNotFound)
		}
		withdrawn := scenario
		withdrawn.RemoveRepositories = true
		requestUsageArtifact(t, newUsageArtifactAPI(t, withdrawn), http.MethodGet, detail, "*", http.StatusNotFound)
		reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
		if err != nil || len(reader.File) != 1 || reader.File[0].Name != "safe-output-items.jsonl" || !reader.File[0].Mode().IsRegular() {
			t.Fatalf("invalid receipt archive: %v", err)
		}
		member, err := reader.File[0].Open()
		if err != nil {
			t.Fatal(err)
		}
		row, err := io.ReadAll(member)
		_ = member.Close()
		if err != nil || bytes.Count(row, []byte("\n")) != 1 {
			t.Fatalf("invalid receipt JSONL: %v", err)
		}
		usage := requestUsageArtifact(t, api, http.MethodGet, fmt.Sprintf("%s/actions/artifacts/%d/zip", repo, run.ID), "", http.StatusOK)
		var delivery json.RawMessage
		for line := range bytes.Lines(historyIssueTestSession(t, usage)) {
			var event struct {
				Type string          `json:"type"`
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type == "safe_output.result" {
				delivery = event.Data
				break
			}
		}
		if !bytes.Equal(bytes.TrimSpace(row), delivery) {
			t.Fatal("the receipt must describe the exact output published in the UAS")
		}
		var receipt struct {
			Type, URL, Repo, Status string
			Number                  int64
		}
		if err := json.Unmarshal(row, &receipt); err != nil || receipt.Type != kind || receipt.Status != "success" || receipt.Repo != scenario.historyRepositoryName(1) || receipt.Number != run.ID {
			t.Fatalf("invalid applied receipt: %+v (%v)", receipt, err)
		}
		objectPath := strings.Replace(strings.TrimPrefix(receipt.URL, "https://github.com/"), "/pull/", "/pulls/", 1)
		var object struct {
			URL    string `json:"html_url"`
			Number int64  `json:"number"`
		}
		response := requestUsageArtifact(t, api, http.MethodGet, "/repos/"+objectPath, "", http.StatusOK)
		if err := json.Unmarshal(response.Body.Bytes(), &object); err != nil || object.URL != receipt.URL || object.Number != receipt.Number {
			t.Fatalf("receipt did not resolve to the published object: %+v (%v)", object, err)
		}
	}
	for _, key := range []string{"/false", "create_issue/false", "create_pull_request/false", "create_issue/true"} {
		if !seen[key] {
			t.Fatalf("fixture did not exercise %s", key)
		}
	}
}

func TestHistoryReceiptArtifactCountDistribution(t *testing.T) {
	const runs = 4000
	scenario := Scenario{Name: "receipt-cohort", Seed: 17, Repositories: 2,
		History: &History{Days: 4, RunsPerDay: 500, AsOf: "2026-12-01T00:00:00Z"}}
	api := newUsageArtifactAPI(t, scenario)
	var successful []int
	published := 0
	for i := range runs {
		run := scenario.HistoricalRun(i/(runs/2), i%(runs/2))
		path := fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts?name=safe-outputs-items", repositoryName(i/(runs/2)), run.ID)
		page := readUsageArtifactPage(t, requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusOK))
		want := 0
		if historySafeOutputKind(run, scenario.Seed) != "" {
			want = 1
		}
		if page.Total != want || len(page.Artifacts) != want {
			t.Fatalf("run %d: receipt count %d, want %d", run.ID, page.Total, want)
		}
		if run.Conclusion != nil && *run.Conclusion == "success" {
			successful = append(successful, page.Total)
			published += page.Total
		}
	}
	slices.Sort(successful)
	n := len(successful)
	p := float64(published) / float64(n)
	p50, p95 := successful[(50*n-1)/100], successful[(95*n-1)/100]
	// Check preservation of the simulator's existing one-in-three publication
	// draw (not a fit to real receipt retention, for which no ZIPs were mined).
	if n < 1800 || p < .30 || p > .37 || p50 != 0 || p95 != 1 {
		t.Fatalf("receipt coverage shifted: %d/%d, p50=%d p95=%d", published, n, p50, p95)
	}
	t.Logf("successful synthetic runs n=%d, receipts=%d; p5/p25/p50/p75/p95: %d/%d/%d/%d/%d",
		n, published, successful[(5*n-1)/100], successful[(25*n-1)/100], p50, successful[(75*n-1)/100], p95)
}
