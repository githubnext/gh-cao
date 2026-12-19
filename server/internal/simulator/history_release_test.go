package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const testCompilerReleasesPath = "/repos/github/gh-aw/releases"

func TestLatestReleaseReadAndRevalidation(t *testing.T) {
	scenario := Scenario{Name: "latest-release", Seed: 42, Repositories: 1}
	const path = testCompilerReleasesPath + "/latest"
	api := newReleaseTestAPI(t, scenario)
	first := requestRelease(t, api, http.MethodGet, "/api/v3"+path, "")
	if first.Code != http.StatusOK || first.Header().Get("Content-Type") != "application/json" ||
		first.Header().Get("X-RateLimit-Resource") != "core" || first.Header().Get("Link") != "" {
		t.Fatalf("latest release: status %d, headers %v, body %s", first.Code, first.Header(), first.Body)
	}
	var latest struct {
		TagName     string    `json:"tag_name"`
		Name        string    `json:"name"`
		HTMLURL     string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
		Draft       bool      `json:"draft"`
		Prerelease  bool      `json:"prerelease"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &latest); err != nil {
		t.Fatal(err)
	}
	if latest.TagName != HistoryLatestCompiler || latest.Name == "" || latest.PublishedAt.IsZero() || latest.Draft || latest.Prerelease ||
		latest.HTMLURL != "https://github.com/github/gh-aw/releases/tag/"+HistoryLatestCompiler {
		t.Fatalf("latest release does not match the stable compiler fixture: %+v", latest)
	}
	list := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"?per_page=100&page=1", "")
	var releases []map[string]any
	if err := json.Unmarshal(list.Body.Bytes(), &releases); list.Code != http.StatusOK || err != nil || len(releases) != 100 {
		t.Fatalf("release list page: %d %s", list.Code, list.Body)
	}
	for _, release := range releases {
		if release["prerelease"] == false {
			encoded, _ := json.Marshal(release)
			if !bytes.Equal(encoded, bytes.TrimSpace(first.Body.Bytes())) {
				t.Fatalf("first stable listed release does not match latest: %s vs %s", encoded, first.Body)
			}
			break
		}
	}

	tag := first.Header().Get("ETag")
	replay := newReleaseTestAPI(t, scenario)
	stale := requestRelease(t, replay, http.MethodGet, path, `"stale"`)
	if tag != strongETag(first.Body.Bytes()) || stale.Code != http.StatusOK || stale.Header().Get("ETag") != tag ||
		!bytes.Equal(stale.Body.Bytes(), first.Body.Bytes()) {
		t.Fatalf("release representation or validator changed on restart: %d %v %s", stale.Code, stale.Header(), stale.Body)
	}
	cached := requestRelease(t, replay, http.MethodGet, path, `"stale", W/`+tag)
	if cached.Code != http.StatusNotModified || cached.Body.Len() != 0 || cached.Header().Get("ETag") != tag ||
		cached.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("release revalidation: %d %v %s", cached.Code, cached.Header(), cached.Body)
	}

	for _, absent := range []string{"/repos/simulator/repo-00001/releases/latest", "/repos/simulator/missing/releases/latest", path + "/child"} {
		res := requestRelease(t, api, http.MethodGet, absent, "*")
		if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" || res.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s: expected JSON 404 without ETag, got %d %v %s", absent, res.Code, res.Header(), res.Body)
		}
	}
	denied := requestRelease(t, api, http.MethodPost, path, "*")
	if denied.Code != http.StatusMethodNotAllowed || denied.Header().Get("Allow") != http.MethodGet || denied.Header().Get("ETag") != "" {
		t.Fatalf("latest release is read-only: %d %v %s", denied.Code, denied.Header(), denied.Body)
	}
}

func TestLatestReleaseUsesScenarioMiddleware(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "release-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}})
	var tag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"/latest", tag)
		if res.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, res.Code, want, res.Body)
		}
		if i == 0 {
			tag = res.Header().Get("ETag")
		}
		if want == http.StatusNotModified && res.Header().Get("X-RateLimit-Remaining") != "0" {
			t.Fatalf("304 lost scenario quota headers: %v", res.Header())
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("release revalidation did not use shared quota: %+v", stats)
	}
}

func newReleaseTestAPI(t *testing.T, scenario Scenario) *API {
	t.Helper()
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func requestRelease(t *testing.T, api *API, method, path, etag string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func TestReleaseByTagReadAndRevalidation(t *testing.T) {
	scenario := Scenario{Name: "release-by-tag", Seed: 42, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	latest := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"/latest", "")
	path := testCompilerReleasesPath + "/tags/" + HistoryLatestCompiler
	first := requestRelease(t, api, http.MethodGet, "/api/v3"+path, "")
	if first.Code != http.StatusOK || first.Header().Get("Content-Type") != "application/json" ||
		first.Header().Get("X-RateLimit-Resource") != "core" || !bytes.Equal(first.Body.Bytes(), latest.Body.Bytes()) ||
		first.Header().Get("ETag") != latest.Header().Get("ETag") {
		t.Fatalf("tag release must match the latest stable release: %d %v %s", first.Code, first.Header(), first.Body)
	}
	cached := requestRelease(t, newReleaseTestAPI(t, scenario), http.MethodGet, path, `"stale", `+first.Header().Get("ETag"))
	if cached.Code != http.StatusNotModified || cached.Body.Len() != 0 || cached.Header().Get("ETag") != first.Header().Get("ETag") {
		t.Fatalf("tag release revalidation: %d %v %s", cached.Code, cached.Header(), cached.Body)
	}
	// Unlike the stable tag, these must not fall through to repository metadata.
	for _, absent := range []string{
		testCompilerReleasesPath + "/tags/v9.9.9",
		testCompilerReleasesPath + "/tags/latest",
		testCompilerReleasesPath + "/tags/" + HistoryLatestCompiler + "/child",
		"/repos/simulator/repo-00001/releases/tags/" + HistoryLatestCompiler,
		"/repos/simulator/missing/releases/tags/" + HistoryLatestCompiler,
	} {
		res := requestRelease(t, api, http.MethodGet, absent, "*")
		if res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" || res.Header().Get("Content-Type") != "application/json" ||
			!bytes.Contains(res.Body.Bytes(), []byte(`"Not Found"`)) {
			t.Errorf("%s: expected JSON 404 without ETag, got %d %v %s", absent, res.Code, res.Header(), res.Body)
		}
	}
	denied := requestRelease(t, api, http.MethodDelete, path, "")
	if denied.Code != http.StatusMethodNotAllowed || denied.Header().Get("Allow") != http.MethodGet || denied.Header().Get("ETag") != "" {
		t.Fatalf("tag release is read-only: %d %v %s", denied.Code, denied.Header(), denied.Body)
	}
}

func TestReleaseByTagUsesScenarioMiddleware(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "release-tag-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}})
	var tag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"/tags/"+HistoryLatestCompiler, tag)
		if res.Code != want {
			t.Fatalf("request %d: status %d, want %d: %s", i+1, res.Code, want, res.Body)
		}
		if i == 0 {
			tag = res.Header().Get("ETag")
		}
	}
	if stats := api.Stats(); stats != (APIStats{Requests: 4, Metered: 4, RateLimited: 1}) {
		t.Fatalf("tag release did not use shared quota: %+v", stats)
	}
}
