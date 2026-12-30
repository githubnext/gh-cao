package simulator

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAppInstallationsPagination(t *testing.T) {
	scenario := Scenario{Name: "app-installations", Seed: 7, Repositories: 2}
	newAPI := func() *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	read := func(api *API, method, path, tag string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		req.Header.Set("Authorization", "Bearer app-jwt")
		if tag != "" {
			req.Header.Set("If-None-Match", tag)
		}
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		return res
	}
	rows := func(res *httptest.ResponseRecorder) []map[string]any {
		t.Helper()
		var list []map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
			t.Fatalf("not an array: %s (%v)", res.Body, err)
		}
		return list
	}

	api := newAPI()
	first := read(api, http.MethodGet, "/app/installations", "")
	if first.Code != http.StatusOK || first.Header().Get("Link") != "" || len(rows(first)) != 1 {
		t.Fatalf("first page: %d %v %s", first.Code, first.Header(), first.Body)
	}
	// An offset past the one installation is empty and links back, so a pager
	// that follows pages terminates instead of re-reading the installation.
	for _, path := range []string{"/app/installations?page=2", "/app/installations?per_page=1&page=2", "/api/v3/app/installations?page=3&per_page=100"} {
		res := read(api, http.MethodGet, path, "")
		if res.Code != http.StatusOK || len(rows(res)) != 0 || res.Body.String() != "[]" {
			t.Fatalf("%s: want an empty array, got %d %s", path, res.Code, res.Body)
		}
		if link := res.Header().Get("Link"); link == "" || !containsAll(link, `rel="prev"`, `rel="first"`, "page=1") {
			t.Fatalf("%s: missing prev/first links: %q", path, link)
		}
	}
	if link := read(api, http.MethodGet, "/app/installations?page=2&foo=bar", "").Header().Get("Link"); !containsAll(link, "foo=bar", "per_page=30") {
		t.Fatalf("links must preserve other parameters and the default page size: %q", link)
	}
	if res := read(api, http.MethodGet, "/app/installations?per_page=100", ""); len(rows(res)) != 1 {
		t.Fatalf("per_page=100: %s", res.Body)
	}

	// since compares with the installation update time.
	var installation struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal(first.Body.Bytes()[1:len(first.Body.Bytes())-1], &installation); err != nil {
		t.Fatal(err)
	}
	at := installation.UpdatedAt
	for since, want := range map[string]int{
		at.Add(-time.Hour).Format(time.RFC3339): 1, at.Format(time.RFC3339): 1, at.Add(time.Second).Format(time.RFC3339): 0,
	} {
		if got := len(rows(read(api, http.MethodGet, "/app/installations?since="+since, ""))); got != want {
			t.Fatalf("since=%s: got %d rows, want %d", since, got, want)
		}
	}
	if len(rows(read(api, http.MethodGet, "/app/installations?outdated=true", ""))) != 0 {
		t.Fatal("the fixture installation has current permissions")
	}
	if res := read(api, http.MethodGet, "/app/installations?since=yesterday", ""); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed since: got %d", res.Code)
	}
	for _, path := range []string{"/app/installations?page=0", "/app/installations?per_page=101", "/app/installations?per_page=x"} {
		if res := read(api, http.MethodGet, path, ""); res.Code != http.StatusBadRequest {
			t.Fatalf("%s: got %d, want 400", path, res.Code)
		}
	}
	if res := read(api, http.MethodPost, "/app/installations", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("non-GET must be refused: %d %v", res.Code, res.Header())
	}

	// The entity tag is stable across restarts, selects the page body and
	// revalidates without a body.
	tag := first.Header().Get("ETag")
	again := read(newAPI(), http.MethodGet, "/app/installations", `"stale"`)
	if tag == "" || again.Header().Get("ETag") != tag || again.Body.String() != first.Body.String() {
		t.Fatal("listing or ETag changed across restarts")
	}
	if cached := read(api, http.MethodGet, "/app/installations", tag); cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("revalidation: %d", cached.Code)
	}
	if empty := read(api, http.MethodGet, "/app/installations?page=2", ""); empty.Header().Get("ETag") == tag {
		t.Fatal("an empty page must not share the populated page's entity tag")
	}
}

func containsAll(value string, parts ...string) bool {
	for _, part := range parts {
		if !contains(value, part) {
			return false
		}
	}
	return true
}

func contains(value, part string) bool { return strings.Contains(value, part) }
