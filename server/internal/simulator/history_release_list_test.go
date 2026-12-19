package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type listedRelease struct {
	Tag         string    `json:"tag_name"`
	PublishedAt time.Time `json:"published_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
}

func TestCompilerReleaseHistoryDeterministicAndOrdered(t *testing.T) {
	first := compilerReleaseHistory(42)
	if !reflect.DeepEqual(first, compilerReleaseHistory(42)) {
		t.Fatal("release history is not reproducible for a fixed seed")
	}
	if reflect.DeepEqual(first, compilerReleaseHistory(43)) {
		t.Fatal("release history ignores the scenario seed")
	}
	seen := map[string]bool{}
	for i, release := range first {
		if seen[release.tag] {
			t.Fatalf("duplicate tag %s", release.tag)
		}
		seen[release.tag] = true
		if i > 0 && !release.publishedAt.Before(first[i-1].publishedAt) {
			t.Fatalf("release %d is not strictly older than its predecessor", i)
		}
	}
	if !seen[HistoryLatestCompiler] || !seen[historyStaleCompiler] {
		t.Fatal("history must list the stable fixture release and the lagging compiler release")
	}
	// "latest" is the newest stable, so it follows any pending candidates and nothing stable precedes it.
	for _, release := range first {
		if !release.prerelease {
			if release.tag != HistoryLatestCompiler || !release.publishedAt.Equal(historyCompilerPublishedAt) {
				t.Fatalf("first stable release = %+v", release)
			}
			break
		}
	}
}

func TestCompilerReleaseHistoryDistributions(t *testing.T) {
	const seeds = 4000
	var counts, gaps []float64
	noLead := 0
	for seed := int64(1); seed <= seeds; seed++ {
		history := compilerReleaseHistory(seed)
		counts = append(counts, float64(len(history)))
		if !history[0].prerelease {
			noLead++
		}
		if seed <= 200 {
			for i := 1; i < len(history); i++ {
				gaps = append(gaps, history[i-1].publishedAt.Sub(history[i].publishedAt).Hours()/24)
			}
		}
	}
	within := func(name string, got, want, tolerance float64) {
		t.Helper()
		if math.Abs(got-want) > tolerance*want {
			t.Errorf("%s = %.3f, want %.3f ±%.0f%%", name, got, want, tolerance*100)
		}
	}
	sort.Float64s(counts)
	sort.Float64s(gaps)
	quantile := func(sorted []float64, q float64) float64 { return sorted[int(q*float64(len(sorted)-1))] }
	// Release counts are clamped log-normal(ln 180, 0.35); gaps are log-normal(ln 0.9, 1.1) clamped at five minutes.
	within("count p50", quantile(counts, 0.5), releaseCountMedian+3, 0.1) // rc entries ride on top of the draw
	within("count p5", quantile(counts, 0.05), releaseCountMedian*math.Exp(-1.645*releaseCountSigma), 0.2)
	within("count p95", quantile(counts, 0.95), releaseCountMedian*math.Exp(1.645*releaseCountSigma)+3, 0.15)
	within("gap p50", quantile(gaps, 0.5), releaseGapMedianDays, 0.15)
	within("gap p95", quantile(gaps, 0.95), releaseGapMedianDays*math.Exp(1.645*releaseGapSigma), 0.15)
	within("no-lead share", float64(noLead)/seeds, releaseLeadNoneP, 0.05)
}

func TestReleaseListPagesAndRevalidates(t *testing.T) {
	scenario := Scenario{Name: "release-list", Seed: 42, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	want := compilerReleaseHistory(scenario.Seed)

	var tags []string
	path := "/api/v3" + testCompilerReleasesPath + "?per_page=100&page=1"
	pages := 0
	for path != "" {
		res := requestRelease(t, api, http.MethodGet, path, "")
		if res.Code != http.StatusOK || res.Header().Get("ETag") == "" || res.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("page %d: %d %v %s", pages+1, res.Code, res.Header(), res.Body)
		}
		var page []listedRelease
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		for _, release := range page {
			if release.Draft || release.Prerelease != strings.Contains(release.Tag, "-") {
				t.Fatalf("inconsistent release flags: %+v", release)
			}
			tags = append(tags, release.Tag)
		}
		path = ""
		if link := res.Header().Get("Link"); link != "" {
			next, ok := strings.CutSuffix(strings.TrimPrefix(link, "<"), `>; rel="next"`)
			parsed, err := url.Parse(next)
			if !ok || err != nil || !strings.HasPrefix(parsed.Path, "/api/v3/") {
				t.Fatalf("next link %q", link)
			}
			path = parsed.RequestURI()
		}
		pages++
	}
	if pages < 2 || len(tags) != len(want) {
		t.Fatalf("paged %d releases over %d pages, want %d", len(tags), pages, len(want))
	}
	if i := slices.Index(tags, HistoryLatestCompiler); i < 0 || i >= 300 {
		t.Fatalf("stable release at %d is outside the three pages the inventory reads", i)
	}

	// Default page size is 30, as on GitHub, and a page beyond the end is empty.
	var defaults []listedRelease
	res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath, "")
	if err := json.Unmarshal(res.Body.Bytes(), &defaults); err != nil || len(defaults) != 30 || res.Header().Get("Link") == "" {
		t.Fatalf("default page: %d %d %v", res.Code, len(defaults), res.Header())
	}
	last := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"?per_page=100&page=99", "")
	if last.Code != http.StatusOK || strings.TrimSpace(last.Body.String()) != "[]" || last.Header().Get("Link") != "" {
		t.Fatalf("page beyond the end: %d %v %s", last.Code, last.Header(), last.Body)
	}

	tag := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"?per_page=100&page=1", "").Header().Get("ETag")
	cached := requestRelease(t, newReleaseTestAPI(t, scenario), http.MethodGet, testCompilerReleasesPath+"?per_page=100&page=1", `"x", `+tag)
	if cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("release list revalidation: %d %s", cached.Code, cached.Body)
	}
	for _, bad := range []string{"?page=0", "?per_page=101", "?per_page=x", "?state=open"} {
		if res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+bad, ""); res.Code != http.StatusBadRequest || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v", bad, res.Code, res.Header())
		}
	}
	if res := requestRelease(t, api, http.MethodPost, testCompilerReleasesPath, ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Errorf("release list is read-only: %d %v", res.Code, res.Header())
	}
	// Repositories other than the compiler publish no releases.
	if res := requestRelease(t, api, http.MethodGet, "/repos/simulator/repo-00001/releases", ""); strings.TrimSpace(res.Body.String()) != "[]" {
		t.Errorf("scenario repository releases: %d %s", res.Code, res.Body)
	}
}

func TestReleaseByTagServesListedPrereleases(t *testing.T) {
	scenario := Scenario{Name: "release-tag-history", Seed: 7, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	for _, release := range compilerReleaseHistory(scenario.Seed)[:40] {
		res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"/tags/"+release.tag, "")
		var got listedRelease
		if err := json.Unmarshal(res.Body.Bytes(), &got); res.Code != http.StatusOK || err != nil ||
			got.Tag != release.tag || got.Prerelease != release.prerelease {
			t.Fatalf("%s: %d %s", release.tag, res.Code, res.Body)
		}
	}
	if res := requestRelease(t, api, http.MethodGet, testCompilerReleasesPath+"/tags/v9.9.9", ""); res.Code != http.StatusNotFound {
		t.Fatalf("unlisted tag: %d", res.Code)
	}
}
