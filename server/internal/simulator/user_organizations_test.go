package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type listedOrganization struct {
	Login      string `json:"login"`
	ID         int    `json:"id"`
	NodeID     string `json:"node_id"`
	URL        string `json:"url"`
	ReposURL   string `json:"repos_url"`
	AvatarURL  string `json:"avatar_url"`
	MembersURL string `json:"members_url"`
}

func requestUserOrgs(t *testing.T, api *API, method, path, authorization, etag string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func TestUserOrganizationCountDeterministic(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		if first := userOrganizationCount(seed); userOrganizationCount(seed) != first {
			t.Fatalf("seed %d is not reproducible", seed)
		}
	}
	distinct := map[int]bool{}
	for seed := int64(1); seed <= 200; seed++ {
		distinct[userOrganizationCount(seed)] = true
	}
	if len(distinct) < 5 {
		t.Fatalf("organization counts must vary across seeds, got %d distinct", len(distinct))
	}
}

// The prior is a log-normal mixture over extra organizations; compare a large
// sample with its analytic cohort shares and quantiles.
func TestUserOrganizationCountMatchesPrior(t *testing.T) {
	const n = 40000
	counts := make([]int, n)
	heavy := 0
	for i := range counts {
		counts[i] = userOrganizationCount(int64(i + 1))
		if counts[i] > 60 {
			heavy++
		}
		if counts[i] < 1 || counts[i] > 1+userOrgMaxExtra {
			t.Fatalf("count %d out of range", counts[i])
		}
	}
	slices.Sort(counts)
	// Mixture quantile of the typical cohort: P(typical <= x) = q/(1-heavyP).
	typical := func(q float64) float64 {
		z := math.Sqrt2 * math.Erfinv(2*q/(1-userOrgHeavyP)-1)
		return 1 + math.Exp(userOrgTypicalMu+userOrgTypicalSig*z)
	}
	for _, q := range []float64{0.5, 0.95} {
		want, got := typical(q), float64(counts[int(q*n)])
		if math.Abs(got-want) > 0.15*want+0.5 {
			t.Errorf("p%.0f = %.0f, want %.1f ±15%%", q*100, got, want)
		}
	}
	// Heavy cohort exceeds 60 organizations with near certainty (z ≈ -2.0) and
	// ordinary accounts almost never do.
	if share := float64(heavy) / n; math.Abs(share-userOrgHeavyP) > 0.3*userOrgHeavyP {
		t.Errorf("heavy share = %.4f, want %.4f", share, userOrgHeavyP)
	}
}

func TestUserOrganizationsPageAndRevalidate(t *testing.T) {
	var seed int64
	for seed = 1; userOrganizationCount(seed) <= 100; seed++ {
	}
	scenario := Scenario{Name: "user-orgs", Seed: seed, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	total := userOrganizationCount(seed)

	var got []listedOrganization
	path := "/api/v3/user/orgs?per_page=100"
	pages := 0
	for path != "" {
		res := requestUserOrgs(t, api, http.MethodGet, path, "Bearer token", "")
		if res.Code != http.StatusOK || res.Header().Get("ETag") == "" || res.Header().Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("page %d: %d %v %s", pages+1, res.Code, res.Header(), res.Body)
		}
		var page []listedOrganization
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
	if pages < 2 || len(got) != total {
		t.Fatalf("paged %d organizations over %d pages, want %d", len(got), pages, total)
	}
	seen := map[string]bool{}
	for i, org := range got {
		if seen[org.Login] || org.ID < 1 || org.URL != "https://api.github.com/orgs/"+org.Login || org.NodeID == "" ||
			!strings.HasSuffix(org.ReposURL, "/repos") || org.AvatarURL == "" || org.MembersURL == "" {
			t.Fatalf("organization %d = %+v", i, org)
		}
		seen[org.Login] = true
	}
	if got[0].Login != "simulator" || got[0].ID != 1 {
		t.Fatalf("the repository owner must be first: %+v", got[0])
	}
	if !reflect.DeepEqual(got[1], listedOrganization{
		Login: "sim-org-0001", ID: 2, NodeID: got[1].NodeID, URL: "https://api.github.com/orgs/sim-org-0001",
		ReposURL: "https://api.github.com/orgs/sim-org-0001/repos", AvatarURL: got[1].AvatarURL, MembersURL: got[1].MembersURL,
	}) {
		t.Fatalf("second organization: %+v", got[1])
	}

	first := requestUserOrgs(t, api, http.MethodGet, "/user/orgs", "Bearer token", "")
	var defaults []listedOrganization
	if err := json.Unmarshal(first.Body.Bytes(), &defaults); err != nil || len(defaults) != 30 || first.Header().Get("Link") == "" {
		t.Fatalf("default page: %d %d %v", first.Code, len(defaults), first.Header())
	}
	etag := first.Header().Get("ETag")
	if cached := requestUserOrgs(t, newReleaseTestAPI(t, scenario), http.MethodGet, "/user/orgs", "Bearer token", `"x", `+etag); cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("revalidation: %d %s", cached.Code, cached.Body)
	}
	if last := requestUserOrgs(t, api, http.MethodGet, "/user/orgs?per_page=100&page=99", "Bearer token", ""); strings.TrimSpace(last.Body.String()) != "[]" || last.Header().Get("Link") != "" {
		t.Fatalf("page beyond the end: %d %v %s", last.Code, last.Header(), last.Body)
	}
}

func TestUserOrganizationsErrors(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "user-orgs-errors", Seed: 7, Repositories: 1})
	res := requestUserOrgs(t, api, http.MethodGet, "/user/orgs", "", "")
	if res.Code != http.StatusUnauthorized || res.Header().Get("ETag") != "" || !strings.Contains(res.Body.String(), "Requires authentication") {
		t.Fatalf("unauthenticated: %d %v %s", res.Code, res.Header(), res.Body)
	}
	for _, bad := range []string{"?page=0", "?per_page=101", "?per_page=x", "?type=member"} {
		if res := requestUserOrgs(t, api, http.MethodGet, "/user/orgs"+bad, "Bearer token", ""); res.Code != http.StatusBadRequest || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v", bad, res.Code, res.Header())
		}
	}
	if res := requestUserOrgs(t, api, http.MethodPost, "/user/orgs", "Bearer token", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Errorf("organization list is read-only: %d %v", res.Code, res.Header())
	}
}

func TestUserOrganizationsHonorScenarioFaults(t *testing.T) {
	scenario := Scenario{Name: "user-orgs-fault", Seed: 7, Repositories: 1, API: []APIWindow{{From: "0s", To: "1h", Mode: "unavailable"}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res := requestUserOrgs(t, api, http.MethodGet, "/user/orgs", "Bearer token", ""); res.Code != http.StatusServiceUnavailable {
		t.Fatalf("a failing window must apply to the organization list: %d", res.Code)
	}
}
