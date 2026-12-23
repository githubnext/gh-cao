package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

type listedOrgRepository struct {
	ID        int       `json:"id"`
	NodeID    string    `json:"node_id"`
	Name      string    `json:"name"`
	FullName  string    `json:"full_name"`
	Private   bool      `json:"private"`
	Fork      bool      `json:"fork"`
	Archived  bool      `json:"archived"`
	CreatedAt time.Time `json:"created_at"`
	Owner     struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"owner"`
}

func fetchOrgRepositories(t *testing.T, api *API, path string) (*httptest.ResponseRecorder, []listedOrgRepository) {
	t.Helper()
	res := requestUserOrgs(t, api, http.MethodGet, path, "", "")
	var rows []listedOrgRepository
	if res.Code == http.StatusOK {
		if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil {
			t.Fatal(err)
		}
	}
	return res, rows
}

func TestOrgRepositoryCreatedAtDeterministicAndMonotone(t *testing.T) {
	scenario := Scenario{Name: "org-repos", Seed: 11, Repositories: 3000, History: &History{Days: 1, RunsPerDay: 1, AsOf: "2025-06-01T00:00:00Z"}}
	other := scenario
	other.Seed = 12
	var previous time.Time
	differs := false
	for index := 1; index <= scenario.Repositories; index++ {
		created := scenario.orgRepositoryCreatedAt(index)
		if !created.Equal(scenario.orgRepositoryCreatedAt(index)) {
			t.Fatalf("repository %d is not reproducible", index)
		}
		if created.Before(previous) {
			t.Fatalf("repository %d created %v before its predecessor %v", index, created, previous)
		}
		previous = created
		differs = differs || !created.Equal(other.orgRepositoryCreatedAt(index))
	}
	if !differs {
		t.Fatal("creation times must vary across seeds")
	}
}

// Poisson creation conditioned on the repository count is uniform over the
// creation window, so ages must match the window's uniform quantiles.
func TestOrgRepositoryAgesMatchUniformWindow(t *testing.T) {
	const n = 20000
	scenario := Scenario{Name: "org-repo-ages", Seed: 5, Repositories: n, History: &History{Days: 1, RunsPerDay: 1, AsOf: "2025-06-01T00:00:00Z"}}
	asOf := orgRepoAsOf(scenario)
	ages := make([]float64, n)
	for index := 1; index <= n; index++ {
		ages[index-1] = asOf.Sub(scenario.orgRepositoryCreatedAt(index)).Hours() / 24
	}
	slices.Sort(ages)
	lo, hi := orgRepoWindowEnd.Hours()/24, orgRepoWindowStart.Hours()/24
	for _, q := range []float64{0.5, 0.95} {
		want, got := hi-q*(hi-lo), ages[int((1-q)*n)]
		if math.Abs(got-want) > 0.15*want {
			t.Errorf("age quantile %.2f = %.1f days, want %.1f ±15%%", q, got, want)
		}
	}
	if ages[0] < lo-1 || ages[n-1] > hi+1 {
		t.Errorf("ages %.1f..%.1f outside the %.0f..%.0f day window", ages[0], ages[n-1], lo, hi)
	}
}

func TestOrgRepositoriesPageSortAndRevalidate(t *testing.T) {
	scenario := Scenario{Name: "org-repos-list", Seed: 3, Repositories: 75, History: &History{Days: 1, RunsPerDay: 1, AsOf: "2025-06-01T00:00:00Z"}}
	api := newReleaseTestAPI(t, scenario)

	var got []listedOrgRepository
	path := "/api/v3/orgs/simulator/repos?type=all&per_page=100"
	res, rows := fetchOrgRepositories(t, api, path)
	if res.Code != http.StatusOK {
		t.Fatalf("%d", res.Code)
	}
	got = rows
	if len(got) != 75 || res.Header().Get("Link") != "" || res.Header().Get("ETag") == "" || res.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("one page: %d rows %v", len(got), res.Header())
	}
	// Default order is newest first; every row matches the repository detail.
	for i, row := range got {
		if row.Owner.Login != "simulator" || row.Owner.Type != "Organization" || row.Private || row.Fork || row.NodeID == "" ||
			row.FullName != repositoryName(row.ID-1) || row.Name != strings.TrimPrefix(row.FullName, "simulator/") {
			t.Fatalf("row %d = %+v", i, row)
		}
		if i > 0 && row.CreatedAt.After(got[i-1].CreatedAt) {
			t.Fatalf("default order is created desc: row %d", i)
		}
	}
	if got[0].ID != 75 || got[74].ID != 1 {
		t.Fatalf("created desc ids %d..%d", got[0].ID, got[74].ID)
	}
	detail := requestUserOrgs(t, api, http.MethodGet, "/repos/"+got[3].FullName, "", "")
	var metadata struct {
		ID       int    `json:"id"`
		FullName string `json:"full_name"`
	}
	if err := json.Unmarshal(detail.Body.Bytes(), &metadata); err != nil || metadata.ID != got[3].ID || metadata.FullName != got[3].FullName {
		t.Fatalf("detail mismatch: %v %+v", err, metadata)
	}

	// Paging with Link covers the whole list once.
	var paged []int
	path = "/api/v3/orgs/simulator/repos?per_page=30&sort=full_name"
	for path != "" {
		res, rows := fetchOrgRepositories(t, api, path)
		if res.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, res.Code)
		}
		for _, row := range rows {
			paged = append(paged, row.ID)
		}
		path = ""
		if link := res.Header().Get("Link"); link != "" {
			next, ok := strings.CutSuffix(strings.TrimPrefix(link, "<"), `>; rel="next"`)
			parsed, err := url.Parse(next)
			if !ok || err != nil || !strings.HasPrefix(parsed.Path, "/api/v3/") || parsed.Query().Get("sort") != "full_name" {
				t.Fatalf("next link %q", link)
			}
			path = parsed.RequestURI()
		}
	}
	if len(paged) != 75 || paged[0] != 1 || paged[74] != 75 {
		t.Fatalf("full_name asc paging: %v", paged)
	}
	if _, asc := fetchOrgRepositories(t, api, "/orgs/simulator/repos?sort=created&direction=asc&per_page=2"); asc[0].ID != 1 || asc[1].ID != 2 {
		t.Fatalf("created asc: %+v", asc)
	}

	first := requestUserOrgs(t, api, http.MethodGet, "/orgs/simulator/repos?per_page=100", "", "")
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	if cached := requestUserOrgs(t, newReleaseTestAPI(t, scenario), http.MethodGet, "/orgs/simulator/repos?per_page=100", "", `"x", `+etag); cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("revalidation: %d %s", cached.Code, cached.Body)
	}
	for _, kind := range []string{"private", "forks"} {
		if _, none := fetchOrgRepositories(t, api, "/orgs/simulator/repos?type="+kind); len(none) != 0 {
			t.Errorf("type=%s selects nothing, got %d", kind, len(none))
		}
	}
	if _, none := fetchOrgRepositories(t, api, "/orgs/simulator/repos?per_page=100&page=9"); none != nil && len(none) != 0 {
		t.Errorf("page beyond the end: %d", len(none))
	}
}

func TestOrgRepositoriesErrorsAndScope(t *testing.T) {
	scenario := Scenario{Name: "org-repos-errors", Seed: 9, Repositories: 5, DeleteRepositories: true}
	api := newReleaseTestAPI(t, scenario)
	if _, rows := fetchOrgRepositories(t, api, "/orgs/simulator/repos?sort=full_name"); len(rows) != 4 || rows[0].ID != 2 {
		t.Fatalf("a deleted repository must disappear from the listing: %+v", rows)
	}
	if res, _ := fetchOrgRepositories(t, api, "/orgs/not-a-synthetic-org/repos"); res.Code != http.StatusNotFound {
		t.Errorf("unknown organization: %d", res.Code)
	}
	var member string
	for index := 1; index < 1000; index++ {
		if _, known := scenario.orgIsKnown(userOrganizationLogin(index)); known {
			member = userOrganizationLogin(index)
			break
		}
	}
	if member == "" {
		t.Fatal("expected a synthetic member organization")
	}
	if res, rows := fetchOrgRepositories(t, api, "/orgs/"+member+"/repos"); res.Code != http.StatusOK || len(rows) != 0 {
		t.Errorf("member organization without repositories: %d %v", res.Code, rows)
	}
	if res, _ := fetchOrgRepositories(t, api, fmt.Sprintf("/orgs/sim-org-%04d/repos", userOrganizationCount(9)+1)); res.Code != http.StatusNotFound {
		t.Errorf("organization beyond the membership list: %d", res.Code)
	}
	for _, bad := range []string{"?page=0", "?per_page=101", "?per_page=x", "?bogus=1", "?page=1&page=2"} {
		if res, _ := fetchOrgRepositories(t, api, "/orgs/simulator/repos"+bad); res.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, res.Code)
		}
	}
	for _, bad := range []string{"?type=secret", "?sort=stars", "?direction=up"} {
		if res, _ := fetchOrgRepositories(t, api, "/orgs/simulator/repos"+bad); res.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d", bad, res.Code)
		}
	}
	if res := requestUserOrgs(t, api, http.MethodPost, "/orgs/simulator/repos", "Bearer token", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Errorf("organization repository creation is unsupported: %d %v", res.Code, res.Header())
	}
}

func TestOrgRepositoriesHonorScenarioFaults(t *testing.T) {
	scenario := Scenario{Name: "org-repos-fault", Seed: 7, Repositories: 3, API: []APIWindow{{From: "0s", To: "1h", Mode: "unavailable"}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res := requestUserOrgs(t, api, http.MethodGet, "/orgs/simulator/repos", "", ""); res.Code != http.StatusServiceUnavailable {
		t.Fatalf("a failing window must apply to the organization repository list: %d", res.Code)
	}
}
