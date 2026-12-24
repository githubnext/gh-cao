package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"
)

type accountResponse struct {
	Login       string `json:"login"`
	ID          int    `json:"id"`
	NodeID      string `json:"node_id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	PublicRepos int    `json:"public_repos"`
	PublicGists int    `json:"public_gists"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func TestAccountProfileDeterministic(t *testing.T) {
	scenario := Scenario{Name: "accounts", Seed: 7, Repositories: 3}
	for id := 1; id <= 50; id++ {
		first := scenario.accountProfileFor(id, false)
		if !reflect.DeepEqual(first, scenario.accountProfileFor(id, false)) {
			t.Fatalf("account %d is not reproducible", id)
		}
	}
	other := Scenario{Name: "accounts", Seed: 8, Repositories: 3}
	differs := false
	for id := 1; id <= 50 && !differs; id++ {
		differs = !reflect.DeepEqual(scenario.accountProfileFor(id, false), other.accountProfileFor(id, false))
	}
	if !differs {
		t.Fatal("profiles must vary with the scenario seed")
	}
}

// The prior is a zero-inflated log-normal with a shared activity latent;
// compare a large sample with its analytic quantiles.
func TestAccountProfileMatchesPrior(t *testing.T) {
	const n = 40000
	scenario := Scenario{Name: "accounts", Seed: 3, Repositories: 1}
	repos := make([]int, n)
	followers := make([]int, n)
	zero := 0
	var sumR, sumF, sumRR, sumFF, sumRF float64
	reference := scenario.accountReference()
	for i := range repos {
		profile := scenario.accountProfileFor(accountUserIDBase+i+1, false)
		repos[i], followers[i] = profile.publicRepos, profile.followers
		if repos[i] == 0 {
			zero++
		}
		if profile.updatedAt.Before(profile.createdAt) || profile.updatedAt.After(reference) {
			t.Fatalf("profile dates out of order: %+v", profile)
		}
		lr, lf := math.Log1p(float64(repos[i])), math.Log1p(float64(followers[i]))
		sumR, sumF, sumRR, sumFF, sumRF = sumR+lr, sumF+lf, sumRR+lr*lr, sumFF+lf*lf, sumRF+lr*lf
	}
	if share := float64(zero) / n; math.Abs(share-accountUserNoRepoP) > 0.15*accountUserNoRepoP {
		t.Errorf("no-repository share = %.4f, want %.2f", share, accountUserNoRepoP)
	}
	slices.Sort(repos)
	slices.Sort(followers)
	for _, q := range []float64{0.5, 0.95} {
		z := math.Sqrt2 * math.Erfinv(2*(q-accountUserNoRepoP)/(1-accountUserNoRepoP)-1)
		want := math.Exp(accountUserReposMu + accountUserReposSig*z)
		if got := float64(repos[int(q*n)]); math.Abs(got-want) > 0.15*want+0.5 {
			t.Errorf("public_repos p%.0f = %.0f, want %.1f ±15%%", q*100, got, want)
		}
		wantFollowers := math.Exp(accountUserFollowersMu + accountUserFollowersSig*math.Sqrt2*math.Erfinv(2*q-1))
		if got := float64(followers[int(q*n)]); math.Abs(got-wantFollowers) > 0.15*wantFollowers+0.5 {
			t.Errorf("followers p%.0f = %.0f, want %.1f ±15%%", q*100, got, wantFollowers)
		}
	}
	cov := sumRF/n - sumR/n*sumF/n
	corr := cov / math.Sqrt((sumRR/n-sumR*sumR/n/n)*(sumFF/n-sumF*sumF/n/n))
	if corr < 0.2 || corr > 0.6 {
		t.Errorf("repository/follower correlation = %.2f, want a positive shared-latent correlation", corr)
	}
}

func fetchAccount(t *testing.T, api *API, method, path, etag string) (*http.Response, accountResponse) {
	t.Helper()
	res := requestUserOrgs(t, api, method, path, "", etag)
	var body accountResponse
	if res.Code == http.StatusOK {
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
	}
	return res.Result(), body
}

func TestUserAccountRoute(t *testing.T) {
	scenario := Scenario{Name: "accounts", Seed: 5, Repositories: 4}
	api := newReleaseTestAPI(t, scenario)

	res, owner := fetchAccount(t, api, http.MethodGet, "/api/v3/users/simulator", "")
	if res.StatusCode != http.StatusOK || owner.Type != "Organization" || owner.ID != 1 || owner.Login != "simulator" ||
		owner.PublicRepos != 4 || owner.Following != 0 || owner.URL != "https://api.github.com/users/simulator" ||
		res.Header.Get("ETag") == "" || res.Header.Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("owner: %d %+v %v", res.StatusCode, owner, res.Header)
	}
	etag := res.Header.Get("ETag")
	if res, _ := fetchAccount(t, api, http.MethodGet, "/api/v3/users/SIMULATOR", etag); res.StatusCode != http.StatusNotModified {
		t.Fatalf("case-insensitive revalidation = %d", res.StatusCode)
	}

	res, person := fetchAccount(t, api, http.MethodGet, "/api/v3/users/Sim-User-0042", "")
	if res.StatusCode != http.StatusOK || person.Login != "sim-user-0042" || person.Type != "User" ||
		person.ID != accountUserIDBase+42 || person.NodeID == "" {
		t.Fatalf("person: %d %+v", res.StatusCode, person)
	}
	created, err1 := time.Parse(time.RFC3339, person.CreatedAt)
	updated, err2 := time.Parse(time.RFC3339, person.UpdatedAt)
	if err1 != nil || err2 != nil || updated.Before(created) {
		t.Fatalf("person dates: %+v", person)
	}
	_, again := fetchAccount(t, api, http.MethodGet, "/api/v3/users/sim-user-0042/", "")
	if again != person {
		t.Fatalf("profile must be stable: %+v vs %+v", again, person)
	}

	if res, org := fetchAccount(t, api, http.MethodGet, "/api/v3/users/sim-org-0001", ""); res.StatusCode != http.StatusOK ||
		org.Type != "Organization" || org.ID != 2 {
		t.Fatalf("membership organization: %d %+v", res.StatusCode, org)
	}

	for path, want := range map[string]int{
		"/api/v3/users/nobody":                    http.StatusNotFound,
		"/api/v3/users/sim-user-0000":             http.StatusNotFound,
		"/api/v3/users/sim-user-10000":            http.StatusNotFound,
		"/api/v3/users/sim-user-42":               http.StatusNotFound,
		"/api/v3/users/sim-org-9999":              http.StatusNotFound,
		"/api/v3/users/simulator/repos":           http.StatusNotFound,
		"/api/v3/users/":                          http.StatusNotFound,
		"/api/v3/users/simulator?per_page=1":      http.StatusBadRequest,
		"/api/v3/users/sim-user-0001?accept=text": http.StatusBadRequest,
	} {
		if res, _ := fetchAccount(t, api, http.MethodGet, path, ""); res.StatusCode != want {
			t.Errorf("%s = %d, want %d", path, res.StatusCode, want)
		}
	}
	res, _ = fetchAccount(t, api, http.MethodPost, "/api/v3/users/simulator", "")
	if res.StatusCode != http.StatusMethodNotAllowed || res.Header.Get("Allow") != http.MethodGet {
		t.Fatalf("POST = %d %v", res.StatusCode, res.Header)
	}
}
