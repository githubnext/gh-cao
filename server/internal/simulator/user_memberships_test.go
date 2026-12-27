package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func decodeBody(t *testing.T, res *httptest.ResponseRecorder, into any) {
	t.Helper()
	if err := json.Unmarshal(res.Body.Bytes(), into); err != nil {
		t.Fatalf("%v: %s", err, res.Body)
	}
}

func TestAuthenticatedUserDeterministicAndConsistent(t *testing.T) {
	distinct := map[int]bool{}
	for seed := int64(1); seed <= 200; seed++ {
		if first := authenticatedAccountIndex(seed); authenticatedAccountIndex(seed) != first || first < 1 || first > accountUserMaxIndex {
			t.Fatalf("seed %d: index %d", seed, first)
		}
		distinct[authenticatedAccountIndex(seed)] = true
	}
	if len(distinct) < 100 {
		t.Fatalf("accounts must vary across seeds, got %d", len(distinct))
	}
	scenario := Scenario{Name: "auth-user", Seed: 11, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	res := requestUserOrgs(t, api, http.MethodGet, "/user", "Bearer token", "")
	if res.Code != http.StatusOK || res.Header().Get("ETag") == "" || res.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("%d %v %s", res.Code, res.Header(), res.Body)
	}
	var user map[string]any
	decodeBody(t, res, &user)
	login := authenticatedAccountLogin(scenario.Seed)
	if user["login"] != login || user["user_view_type"] != "private" || user["type"] != "User" {
		t.Fatalf("identity: %v", user)
	}
	for _, field := range []string{"total_private_repos", "owned_private_repos", "disk_usage", "collaborators", "private_gists", "plan", "two_factor_authentication", "public_repos", "followers"} {
		if _, ok := user[field]; !ok {
			t.Errorf("missing %s", field)
		}
	}
	// The public profile route agrees on the shared fields.
	var public map[string]any
	decodeBody(t, requestUserOrgs(t, api, http.MethodGet, "/users/"+login, "", ""), &public)
	for _, field := range []string{"id", "public_repos", "followers", "following", "created_at", "node_id"} {
		if fmt.Sprint(public[field]) != fmt.Sprint(user[field]) {
			t.Errorf("%s: /user %v vs /users %v", field, user[field], public[field])
		}
	}
	if owned, total := user["owned_private_repos"].(float64), user["total_private_repos"].(float64); owned > total {
		t.Errorf("owned %v exceeds total %v", owned, total)
	}
	if cached := requestUserOrgs(t, newReleaseTestAPI(t, scenario), http.MethodGet, "/user", "Bearer token", res.Header().Get("ETag")); cached.Code != http.StatusNotModified {
		t.Fatalf("revalidation: %d", cached.Code)
	}
}

func TestOrgMembershipMatchesOrganizationList(t *testing.T) {
	var seed int64
	for seed = 1; userOrganizationCount(seed) < 5; seed++ {
	}
	scenario := Scenario{Name: "org-membership", Seed: seed, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	total := userOrganizationCount(seed)
	roles := map[string]int{}
	for index := 0; index < total; index++ {
		login := userOrganizationLogin(index)
		res := requestUserOrgs(t, api, http.MethodGet, "/user/memberships/orgs/"+login, "Bearer token", "")
		var membership struct {
			URL, State, Role string
			Organization     struct{ Login string }
			User             struct{ Login string }
		}
		decodeBody(t, res, &membership)
		if res.Code != http.StatusOK || membership.State != "active" || membership.Organization.Login != login ||
			membership.User.Login != authenticatedAccountLogin(seed) || !strings.HasSuffix(membership.URL, "/memberships/"+membership.User.Login) {
			t.Fatalf("%s: %d %+v", login, res.Code, membership)
		}
		roles[membership.Role]++
		if index == 0 && membership.Role != "admin" {
			t.Fatalf("the repository owner must be administered: %+v", membership)
		}
	}
	if roles["member"]+roles["admin"] != total {
		t.Fatalf("roles %v", roles)
	}
	for _, path := range []string{
		fmt.Sprintf("/user/memberships/orgs/sim-org-%04d", total), // just past the list
		"/user/memberships/orgs/unknown", "/user/memberships/orgs/sim-org-0001/extra", "/user/memberships/orgs", "/user/memberships/repos/x",
	} {
		if res := requestUserOrgs(t, api, http.MethodGet, path, "Bearer token", ""); res.Code != http.StatusNotFound || res.Header().Get("ETag") != "" {
			t.Errorf("%s: %d", path, res.Code)
		}
	}
}

// Admin share over many seeds follows the Bernoulli prior.
func TestOrgMembershipAdminShareMatchesPrior(t *testing.T) {
	const n = 20000
	admins := 0
	for seed := int64(1); seed <= n; seed++ {
		s := Scenario{Seed: seed}
		if s.membershipRand(1, orgID("sim-org-0001"), authenticatedAccountIndex(seed), 0).Float64() < authUserAdminP {
			admins++
		}
	}
	if share := float64(admins) / n; math.Abs(share-authUserAdminP) > 0.15*authUserAdminP {
		t.Fatalf("admin share %.4f, want %.2f ±15%%", share, authUserAdminP)
	}
}

func TestTeamCountMatchesPrior(t *testing.T) {
	const n = 40000
	counts := make([]int, n)
	for i := range counts {
		s := Scenario{Seed: int64(i + 1)}
		counts[i] = s.teamCount("sim-org-0001")
		if again := s.teamCount("sim-org-0001"); again != counts[i] || counts[i] < 1 || counts[i] > teamCountMax {
			t.Fatalf("seed %d: %d then %d", i+1, counts[i], again)
		}
	}
	slices.Sort(counts)
	for _, q := range []float64{0.5, 0.95} {
		z := math.Sqrt2 * math.Erfinv(2*q-1)
		want, got := math.Exp(teamCountMu+teamCountSig*z), float64(counts[int(q*n)])
		if math.Abs(got-want) > 0.15*want+0.5 {
			t.Errorf("p%.0f = %.0f, want %.1f ±15%%", q*100, got, want)
		}
	}
}

func TestTeamMembershipLookup(t *testing.T) {
	scenario := Scenario{Name: "team-membership", Seed: 3, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	me := authenticatedAccountLogin(scenario.Seed)
	type result struct {
		URL, Role, State string
	}
	states, roles, members, probes := map[string]int{}, map[string]int{}, 0, 0
	for team := 1; team <= scenario.teamCount("simulator"); team++ {
		for person := 1; person <= 300; person++ {
			login := fmt.Sprintf("sim-user-%04d", person)
			res := requestUserOrgs(t, api, http.MethodGet, fmt.Sprintf("/orgs/simulator/teams/sim-team-%04d/memberships/%s", team, login), "Bearer token", "")
			probes++
			switch res.Code {
			case http.StatusNotFound:
			case http.StatusOK:
				var got result
				decodeBody(t, res, &got)
				states[got.State]++
				roles[got.Role]++
				members++
				if !strings.HasSuffix(got.URL, "/memberships/"+login) || res.Header().Get("ETag") == "" {
					t.Fatalf("%+v %v", got, res.Header())
				}
			default:
				t.Fatalf("%d %s", res.Code, res.Body)
			}
		}
	}
	// Roughly teamMemberP*otherOrgMemberP of arbitrary people belong to a team.
	if share, want := float64(members)/float64(probes), teamMemberP*otherOrgMemberP; math.Abs(share-want) > 0.3*want {
		t.Errorf("membership share %.3f, want %.3f ±30%%", share, want)
	}
	if states["active"] == 0 || roles["member"] == 0 {
		t.Errorf("states %v roles %v", states, roles)
	}
	// The authenticated user is always an organization member, so its teams exist for any listed organization.
	found := false
	for team := 1; team <= 200 && !found; team++ {
		res := requestUserOrgs(t, api, http.MethodGet, fmt.Sprintf("/orgs/simulator/teams/sim-team-%04d/memberships/%s", team, strings.ToUpper(me)), "Bearer token", "")
		found = res.Code == http.StatusOK
	}
	if !found {
		t.Errorf("authenticated user belongs to no team of the owner organization")
	}
	for _, path := range []string{
		"/orgs/simulator/teams/sim-team-0000/memberships/" + me, "/orgs/simulator/teams/sim-team-9999/memberships/" + me,
		"/orgs/simulator/teams/engineering/memberships/" + me, "/orgs/missing/teams/sim-team-0001/memberships/" + me,
		"/orgs/simulator/teams/sim-team-0001/memberships/nobody", "/orgs/simulator/teams/sim-team-0001/memberships/sim-org-0001",
		"/orgs/simulator/teams/sim-team-0001/memberships/" + me + "/x", "/orgs/simulator/teams/sim-team-0001/memberships/",
	} {
		if res := requestUserOrgs(t, api, http.MethodGet, path, "Bearer token", ""); res.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, res.Code)
		}
	}
}

func TestMembershipErrorsAndFaults(t *testing.T) {
	scenario := Scenario{Name: "membership-errors", Seed: 7, Repositories: 1}
	api := newReleaseTestAPI(t, scenario)
	for _, path := range []string{"/user", "/user/memberships/orgs/simulator", "/orgs/simulator/teams/sim-team-0001/memberships/sim-user-0001"} {
		if res := requestUserOrgs(t, api, http.MethodGet, path, "", ""); res.Code != http.StatusUnauthorized || !strings.Contains(res.Body.String(), "Requires authentication") {
			t.Errorf("%s unauthenticated: %d %s", path, res.Code, res.Body)
		}
		if res := requestUserOrgs(t, api, http.MethodGet, path+"?x=1", "Bearer token", ""); res.Code != http.StatusBadRequest {
			t.Errorf("%s query: %d", path, res.Code)
		}
		if res := requestUserOrgs(t, api, http.MethodDelete, path, "Bearer token", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
			t.Errorf("%s DELETE: %d %v", path, res.Code, res.Header())
		}
	}
	failing, err := NewAPIHandler(Scenario{Name: "membership-fault", Seed: 7, Repositories: 1, API: []APIWindow{{From: "0s", To: "1h", Mode: "unavailable"}}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/user", "/user/memberships/orgs/simulator"} {
		if res := requestUserOrgs(t, failing, http.MethodGet, path, "Bearer token", ""); res.Code != http.StatusServiceUnavailable {
			t.Errorf("%s must honor failure windows: %d", path, res.Code)
		}
	}
}
