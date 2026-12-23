package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func orgVariablesTestScenario() Scenario {
	return Scenario{Name: "org-variables", Seed: 42, Repositories: 3,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
}

func TestOrgVariablesDeterministicPerSeedAndOrganization(t *testing.T) {
	scenario := orgVariablesTestScenario()
	if !reflect.DeepEqual(scenario.orgVariablesFor(0), scenario.orgVariablesFor(0)) {
		t.Fatal("same seed and organization must reproduce the variables")
	}
	other := scenario
	other.Seed = 43
	different := 0
	for index := range 20 {
		if !reflect.DeepEqual(scenario.orgVariablesFor(index), other.orgVariablesFor(index)) {
			different++
		}
	}
	if different < 15 {
		t.Fatalf("a different seed changed only %d of 20 organizations", different)
	}
}

// TestOrgVariablesMatchPriors draws a large sample of organizations and checks
// the admission-rollout shares and the Poisson mean of unrelated variables.
func TestOrgVariablesMatchPriors(t *testing.T) {
	scenario := orgVariablesTestScenario()
	const n = 20000
	var urls, audiences, outages, privates, total, extras float64
	for index := range n {
		variables := scenario.orgVariablesFor(index)
		seen := map[string]bool{}
		hasURL := false
		for _, variable := range variables {
			if seen[variable.name] || variable.value == "" || variable.updatedAt.Before(variable.createdAt) {
				t.Fatalf("invalid variable %+v", variable)
			}
			seen[variable.name] = true
			total++
			switch variable.name {
			case "GH_AW_DEFAULT_ADMISSION_URL":
				urls++
				hasURL = true
			case "GH_AW_DEFAULT_ADMISSION_AUDIENCE":
				audiences++
			case "GH_AW_DEFAULT_ADMISSION_ON_OUTAGE":
				outages++
			default:
				extras++
			}
			if variable.visibility == "private" {
				privates++
			}
		}
		if !hasURL && (seen["GH_AW_DEFAULT_ADMISSION_AUDIENCE"] || seen["GH_AW_DEFAULT_ADMISSION_ON_OUTAGE"]) {
			t.Fatalf("organization %d sets admission details without a URL", index)
		}
	}
	near := func(name string, got, want, tolerance float64) {
		t.Helper()
		if math.Abs(got-want) > tolerance*want {
			t.Errorf("%s = %.3f, want %.3f ± %.0f%%", name, got, want, tolerance*100)
		}
	}
	near("admission URL share", urls/n, orgVariablesPAdmission, 0.05)
	near("audience share", audiences/urls, orgVariablesPAudience, 0.05)
	near("outage share", outages/urls, orgVariablesPOutage, 0.05)
	near("extra variables per organization", extras/n, orgVariablesExtraMean, 0.05)
	near("private visibility share", privates/total, orgVariablesPPrivate, 0.1)
}

type orgVariablesPage struct {
	TotalCount int              `json:"total_count"`
	Variables  []map[string]any `json:"variables"`
}

func TestOrgVariablesRoutes(t *testing.T) {
	scenario := orgVariablesTestScenario()
	// Pick a seed whose owner organization has several variables so paging is exercised.
	for scenario.Seed = 1; len(scenario.orgVariablesFor(0)) < 3; scenario.Seed++ {
	}
	api := newHistoryGitRefTestAPI(t, scenario)
	variables := scenario.orgVariablesFor(0)
	get := func(path, etag string) (*http.Response, orgVariablesPage, string) {
		t.Helper()
		res := requestHistoryGitRef(t, api, http.MethodGet, "/api/v3"+path, etag)
		var page orgVariablesPage
		if res.Code == http.StatusOK && !strings.Contains(path, "variables/") {
			if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
				t.Fatalf("%s: %v %s", path, err, res.Body)
			}
		}
		return res.Result(), page, res.Body.String()
	}

	res, page, _ := get("/orgs/simulator/actions/variables?per_page=100", "")
	if res.StatusCode != http.StatusOK || res.Header.Get("ETag") == "" || res.Header.Get("X-RateLimit-Resource") != "core" ||
		page.TotalCount != len(variables) || len(page.Variables) != len(variables) {
		t.Fatalf("list: %d %v %+v", res.StatusCode, res.Header, page)
	}
	for position, row := range page.Variables {
		if row["name"] != variables[position].name || row["value"] != variables[position].value ||
			(row["visibility"] != "all" && row["visibility"] != "private") || row["created_at"] == nil || row["updated_at"] == nil {
			t.Fatalf("row %v", row)
		}
	}
	if cached, _, body := get("/orgs/simulator/actions/variables?per_page=100", res.Header.Get("ETag")); cached.StatusCode != http.StatusNotModified || body != "" {
		t.Fatalf("revalidation: %d %s", cached.StatusCode, body)
	}
	if res, page, _ := get("/orgs/simulator/actions/variables", ""); res.StatusCode != http.StatusOK || len(page.Variables) != min(len(variables), actionsConfigVariableDef) {
		t.Fatalf("default page size: %d %d", res.StatusCode, len(page.Variables))
	}
	first, firstPage, _ := get("/orgs/simulator/actions/variables?per_page=1", "")
	if first.Header.Get("Link") == "" || len(firstPage.Variables) != 1 || firstPage.TotalCount != len(variables) {
		t.Fatalf("per_page=1: %v %+v", first.Header, firstPage)
	}
	if _, last, _ := get("/orgs/simulator/actions/variables?per_page=1&page="+string(rune('0'+len(variables))), ""); len(last.Variables) != 1 || last.Variables[0]["name"] != variables[len(variables)-1].name {
		t.Fatalf("last page: %+v", last)
	}

	detail, _, body := get("/orgs/simulator/actions/variables/"+variables[0].name, "")
	if detail.StatusCode != http.StatusOK || !strings.Contains(body, `"value":"`+variables[0].value+`"`) || !strings.Contains(body, `"visibility":"`+variables[0].visibility+`"`) {
		t.Fatalf("detail: %d %s", detail.StatusCode, body)
	}

	// Explicit errors for unsupported operations and scopes.
	for path, want := range map[string]int{
		"/orgs/simulator/actions/variables?page=0": 400, "/orgs/simulator/actions/variables?per_page=101": 400,
		"/orgs/simulator/actions/variables?name=x": 400, "/orgs/simulator/actions/variables/MISSING_NAME": 404,
		"/orgs/simulator/actions/variables/a/b": 404, "/orgs/missing-org/actions/variables": 404,
		"/orgs/sim-org-9999/actions/variables": 404,
	} {
		if res, _, _ := get(path, ""); res.StatusCode != want || res.Header.Get("ETag") != "" {
			t.Errorf("%s: %d, want %d", path, res.StatusCode, want)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodDelete} {
		if res := requestHistoryGitRef(t, api, method, "/orgs/simulator/actions/variables", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
			t.Errorf("%s: %d %v", method, res.Code, res.Header())
		}
	}
}

func TestOrgVariablesHonorScenarioFaults(t *testing.T) {
	scenario := Scenario{Name: "org-variables-fault", Seed: 7, Repositories: 3, API: []APIWindow{{From: "0s", To: "1h", Mode: "unavailable"}}}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res := requestUserOrgs(t, api, http.MethodGet, "/orgs/simulator/actions/variables", "", ""); res.Code != http.StatusServiceUnavailable {
		t.Fatalf("a failing window must apply to organization variables: %d", res.Code)
	}
}
