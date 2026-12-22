package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

const testCompilerTagsPath = "/repos/github/gh-aw/tags"

type listedTag struct {
	Name       string `json:"name"`
	ZipballURL string `json:"zipball_url"`
	TarballURL string `json:"tarball_url"`
	NodeID     string `json:"node_id"`
	Commit     struct {
		SHA string `json:"sha"`
		URL string `json:"url"`
	} `json:"commit"`
}

func TestCompilerTagHistoryDeterministicAndConsistent(t *testing.T) {
	first := compilerTagHistory(42)
	if !reflect.DeepEqual(first, compilerTagHistory(42)) || reflect.DeepEqual(first, compilerTagHistory(43)) {
		t.Fatal("tag history must be reproducible for a seed and vary across seeds")
	}
	releases := map[string]bool{}
	for _, release := range compilerReleaseHistory(42) {
		releases[release.tag] = true
	}
	seen, listed := map[string]bool{}, 0
	for _, tag := range first {
		if seen[tag.name] || len(tag.commit) != 40 {
			t.Fatalf("duplicate tag or bad commit: %+v", tag)
		}
		seen[tag.name] = true
		if releases[tag.name] {
			listed++
		}
	}
	if listed != len(releases) {
		t.Fatalf("every release needs a tag: %d of %d", listed, len(releases))
	}
	// Release tags keep release order, newest first.
	var order []string
	for _, tag := range first {
		if releases[tag.name] {
			order = append(order, tag.name)
		}
	}
	for i, release := range compilerReleaseHistory(42) {
		if order[i] != release.tag {
			t.Fatalf("tag order diverges from releases at %d", i)
		}
	}
}

func TestCompilerTagOnlyShare(t *testing.T) {
	extra, total := 0, 0
	for seed := int64(1); seed <= 2000; seed++ {
		tags := compilerTagHistory(seed)
		releases := len(compilerReleaseHistory(seed))
		extra += len(tags) - releases
		total += releases
	}
	if got := float64(extra) / float64(total); math.Abs(got-tagOnlyP) > 0.15*tagOnlyP {
		t.Fatalf("tag-only share = %.4f, want %.4f ±15%%", got, tagOnlyP)
	}
}

func TestTagListPagesAndRevalidates(t *testing.T) {
	scenario := Scenario{Name: "tag-list", Seed: 42, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	want := compilerTagHistory(scenario.Seed)

	var got []listedTag
	path := "/api/v3" + testCompilerTagsPath + "?per_page=100&page=1"
	pages := 0
	for path != "" {
		res := requestRelease(t, api, http.MethodGet, path, "")
		if res.Code != http.StatusOK || res.Header().Get("ETag") == "" || res.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("page %d: %d %v %s", pages+1, res.Code, res.Header(), res.Body)
		}
		var page []listedTag
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		got = append(got, page...)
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
	if pages < 2 || len(got) != len(want) {
		t.Fatalf("paged %d tags over %d pages, want %d", len(got), pages, len(want))
	}
	for i, tag := range got {
		if tag.Name != want[i].name || tag.Commit.SHA != want[i].commit || !strings.HasSuffix(tag.Commit.URL, "/commits/"+tag.Commit.SHA) ||
			!strings.HasSuffix(tag.TarballURL, "/tarball/refs/tags/"+tag.Name) || tag.NodeID == "" {
			t.Fatalf("tag %d = %+v, want %+v", i, tag, want[i])
		}
	}

	var defaults []listedTag
	res := requestRelease(t, api, http.MethodGet, testCompilerTagsPath, "")
	if err := json.Unmarshal(res.Body.Bytes(), &defaults); err != nil || len(defaults) != 30 || res.Header().Get("Link") == "" {
		t.Fatalf("default page: %d %d %v", res.Code, len(defaults), res.Header())
	}
	etag := res.Header().Get("ETag")
	if cached := requestRelease(t, newReleaseTestAPI(t, scenario), http.MethodGet, testCompilerTagsPath, `"x", `+etag); cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("tag list revalidation: %d %s", cached.Code, cached.Body)
	}
	if last := requestRelease(t, api, http.MethodGet, testCompilerTagsPath+"?per_page=100&page=99", ""); strings.TrimSpace(last.Body.String()) != "[]" || last.Header().Get("Link") != "" {
		t.Fatalf("page beyond the end: %d %v %s", last.Code, last.Header(), last.Body)
	}
	for _, bad := range []string{"?page=0", "?per_page=101", "?per_page=x", "?ref=main"} {
		if res := requestRelease(t, api, http.MethodGet, testCompilerTagsPath+bad, ""); res.Code != http.StatusBadRequest || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v", bad, res.Code, res.Header())
		}
	}
	if res := requestRelease(t, api, http.MethodPost, testCompilerTagsPath, ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Errorf("tag list is read-only: %d %v", res.Code, res.Header())
	}
	if res := requestRelease(t, api, http.MethodGet, "/repos/simulator/repo-00001/tags", ""); strings.TrimSpace(res.Body.String()) != "[]" {
		t.Errorf("scenario repository tags: %d %s", res.Code, res.Body)
	}
}
