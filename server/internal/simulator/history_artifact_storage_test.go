package simulator

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

const syntheticArtifactEndpoint = "/repos/simulator/repo-00001/actions/artifacts/1/zip"

func TestHistoryArtifactRedirectContract(t *testing.T) {
	const origin = "https://127.0.0.1:8443"
	const destination = origin + "/synthetic-artifacts/simulator/repo-00001/1.zip"
	scenario := Scenario{Name: "artifact-redirect", Seed: 42, Repositories: 2,
		History:   &History{Days: 2, RunsPerDay: 1, AsOf: "2026-12-01T00:00:00Z", ArtifactRetentionDays: 1},
		API:       []APIWindow{{From: "0s", To: "1h", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1h"}}
	api, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	// Even an external Host header and validators supplied to the API cannot
	// change the configured destination or turn a 302 into a cached ZIP.
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v3"+syntheticArtifactEndpoint, nil)
	request.Host = "not-a-simulator.invalid"
	request.Header.Set("If-None-Match", "*")
	redirect := httptest.NewRecorder()
	api.ServeHTTP(redirect, request)
	if redirect.Code != http.StatusFound || redirect.Body.Len() != 0 || redirect.Header().Get("Location") != destination ||
		redirect.Header().Get("Cache-Control") != "no-store" || redirect.Header().Get("ETag") != "" || redirect.Header().Get("X-RateLimit-Remaining") != "2" {
		t.Fatalf("unexpected redirect: %d %v (%d bytes)", redirect.Code, redirect.Header(), redirect.Body.Len())
	}
	requestUsageArtifact(t, api, http.MethodGet, syntheticArtifactEndpoint, "", http.StatusServiceUnavailable)
	requestUsageArtifact(t, api, http.MethodGet, "/repos/simulator/repo-00001/actions/artifacts/2/zip", "", http.StatusGone)
	requestUsageArtifact(t, api, http.MethodGet, syntheticArtifactEndpoint, "", http.StatusForbidden)

	getStorage := func(method, target, validator string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
		req.Header.Set("If-None-Match", validator)
		res := httptest.NewRecorder()
		storage.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("X-RateLimit-Resource") != "" || res.Header().Get("Location") != "" {
			t.Fatalf("storage %s: got %d %v, want %d without GitHub quota or redirect", target, res.Code, res.Header(), want)
		}
		return res
	}
	first := getStorage(http.MethodGet, destination, "", http.StatusOK)
	etag := first.Header().Get("ETag")
	if etag == "" || first.Header().Get("Content-Type") != "application/zip" || first.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unexpected ZIP headers: %v", first.Header())
	}
	cached := getStorage(http.MethodGet, destination, `"unrelated", W/`+etag, http.StatusNotModified)
	if cached.Body.Len() != 0 || cached.Header().Get("ETag") != etag {
		t.Fatal("conditional ZIP response must retain the validator without a body")
	}
	if res := getStorage(http.MethodPost, destination, "", http.StatusMethodNotAllowed); res.Header().Get("Allow") != http.MethodGet {
		t.Fatal("storage only supports GET")
	}
	getStorage(http.MethodGet, origin+"/synthetic-artifacts/simulator/repo-00001/2.zip", "*", http.StatusGone)
	for _, target := range []string{
		origin + "/synthetic-artifacts/simulator/repo-00002/1.zip", // artifact belongs to repo 1
		origin + "/synthetic-artifacts/simulator/repo-00001/01.zip",
		origin + syntheticArtifactEndpoint,
		"http://127.0.0.1:8443/synthetic-artifacts/simulator/repo-00001/1.zip",
		"https://127.0.0.1:8444/synthetic-artifacts/simulator/repo-00001/1.zip",
	} {
		getStorage(http.MethodGet, target, "*", http.StatusNotFound)
	}
	if stats := api.Stats(); stats.Metered != 4 || stats.RateLimited != 1 {
		t.Fatalf("storage requests changed API counters: %+v", stats)
	}
	for _, invalid := range []string{"", "http://127.0.0.1:8443", "https://127.0.0.1", "https://127.0.0.1:0",
		"https://localhost:8443", "https://example.invalid:8443", origin + "/path", origin + "?q=1", origin + "#fragment"} {
		if _, _, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, invalid); err == nil {
			t.Fatalf("accepted unsupported storage origin %q", invalid)
		}
	}
}

type artifactTestTransport func(*http.Request) (*http.Response, error)

func (f artifactTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestHistoryArtifactRedirectNativeCollector(t *testing.T) {
	scenario := Scenario{Name: "artifact-redirect-native", Seed: 42, Repositories: 1,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-12-01T00:00:00Z"}}
	blob := httptest.NewUnstartedServer(nil)
	t.Cleanup(blob.Close)
	origin := "https://" + blob.Listener.Addr().String()
	api, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	blob.Config.Handler = storage
	blob.StartTLS()
	github := httptest.NewServer(api)
	t.Cleanup(github.Close)
	local, err := NewLocalTransport(github.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.CloseIdleConnections)
	var storageRequests int
	transport := artifactTestTransport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Scheme + "://" + r.URL.Host {
		case github.URL:
			return local.RoundTrip(r)
		case origin:
			storageRequests++
			if r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" || r.Header.Get("X-GitHub-Api-Version") != "" {
				return nil, errors.New("storage request forwarded API headers or followed a redirect automatically")
			}
			return blob.Client().Transport.RoundTrip(r)
		default:
			return nil, errors.New("unexpected synthetic download origin")
		}
	})
	provider := collectnative.GitHub{BaseURL: github.URL + "/api/v3", HTTP: &http.Client{Transport: transport},
		Tokens: simulatorTraceTokens{}, Quota: simulatorTraceQuota(t), App: "native-test"}
	direct, err := NewTraceService(scenario)
	if err != nil {
		t.Fatal(err)
	}
	ref := collectnative.TraceReference{Identity: collectnative.Identity{Repository: repositoryName(0), InstallationID: 7, Attempt: 1, RunID: 1}, Key: "1", Source: "usage"}
	want, err := direct.DownloadTrace(t.Context(), ref)
	if err != nil {
		t.Fatal(err)
	}
	got, err := provider.DownloadTrace(t.Context(), ref)
	if err != nil || api.Stats().Requests != 1 || storageRequests != 1 || got.Reference != want.Reference ||
		!maps.EqualFunc(got.Files, want.Files, bytes.Equal) {
		t.Fatalf("redirected trace disagrees with in-process trace: %d storage requests, error=%v", storageRequests, err)
	}
}

func TestHistoryArtifactRedirectPreservesZIPSizeCohort(t *testing.T) {
	const count = 600
	const origin = "https://127.0.0.1:8443"
	scenario := Scenario{Name: "artifact-redirect-cohort", Seed: 42, Repositories: 3,
		History: &History{Days: 2, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	direct := newUsageArtifactAPI(t, scenario)
	api, storage, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	restarted, _, err := NewAPIHandlerWithArtifactRedirects(scenario, 1, origin)
	if err != nil {
		t.Fatal(err)
	}
	before, after := make([]int, 0, count), make([]int, 0, count)
	for i := range count {
		path := fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", repositoryName(i/200), i+1)
		zip := requestUsageArtifact(t, direct, http.MethodGet, path, "", http.StatusOK)
		res := requestUsageArtifact(t, api, http.MethodGet, path, "", http.StatusFound)
		dest := res.Header().Get("Location")
		if repeated := requestUsageArtifact(t, restarted, http.MethodGet, path, "", http.StatusFound); repeated.Header().Get("Location") != dest {
			t.Fatal("redirect changed across restarts for the same synthetic artifact")
		}
		blob := httptest.NewRecorder()
		storage.ServeHTTP(blob, httptest.NewRequestWithContext(t.Context(), http.MethodGet, dest, nil))
		if blob.Code != http.StatusOK || !bytes.Equal(zip.Body.Bytes(), blob.Body.Bytes()) {
			t.Fatalf("artifact %d: redirect changed the generated archive (storage status %d)", i+1, blob.Code)
		}
		before, after = append(before, zip.Body.Len()), append(after, blob.Body.Len())
	}
	slices.Sort(before)
	slices.Sort(after)
	for _, p := range []int{5, 25, 50, 75, 95} {
		index := (count*p+99)/100 - 1 // nearest rank
		t.Logf("ZIP bytes p%d: before=%d after=%d (n=%d)", p, before[index], after[index], count)
	}
}
