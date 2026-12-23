package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type actionsConfigPage struct {
	TotalCount int              `json:"total_count"`
	Variables  []map[string]any `json:"variables"`
	Secrets    []map[string]any `json:"secrets"`
}

func actionsConfigTestScenario() Scenario {
	return Scenario{Name: "actions-config", Seed: 42, Repositories: 3,
		History: &History{Days: 1, RunsPerDay: 32, AsOf: "2026-10-01T12:00:00Z"}}
}

func TestActionsConfigDeterministicPerSeedAndRepository(t *testing.T) {
	scenario := actionsConfigTestScenario()
	if !reflect.DeepEqual(scenario.actionsConfigFor(1), scenario.actionsConfigFor(1)) {
		t.Fatal("same seed and repository must reproduce the configuration")
	}
	other := scenario
	other.Seed = 43
	different := 0
	for index := range 20 {
		if !reflect.DeepEqual(scenario.actionsConfigFor(index), other.actionsConfigFor(index)) {
			different++
		}
	}
	if different < 15 {
		t.Fatalf("a different seed changed only %d of 20 configurations", different)
	}
}

// TestActionsConfigMatchesPriors draws a large sample of repositories and
// checks the structural priors: write-mode mix, mode-consistent credentials,
// and the Poisson means of unrelated variables and secrets.
func TestActionsConfigMatchesPriors(t *testing.T) {
	scenario := actionsConfigTestScenario()
	const n = 20000
	extraVariables, extraSecrets := map[string]bool{}, map[string]bool{}
	for _, name := range actionsConfigExtraVariables {
		extraVariables[name] = true
	}
	for _, name := range actionsConfigExtraSecrets {
		extraSecrets[name] = true
	}
	modes := map[string]int{}
	var variableSum, secretSum, orgVariableSum, orgSecretSum float64
	for index := range n {
		config := scenario.actionsConfigFor(index)
		names := map[string]string{}
		for _, entry := range config.variables {
			names[entry.name] = entry.value
			if extraVariables[entry.name] {
				variableSum++
			}
		}
		secrets := map[string]bool{}
		for _, entry := range config.secrets {
			secrets[entry.name] = true
			if extraSecrets[entry.name] {
				secretSum++
			}
			if entry.value != "" {
				t.Fatal("secret metadata must never carry a value")
			}
		}
		orgVariableSum += float64(len(config.orgVariables))
		orgSecretSum += float64(len(config.orgSecrets))
		mode := names["GH_AW_GITHUB_AUTH_MODE"]
		modes[mode]++
		switch mode {
		case "app":
			if names["GH_AW_GITHUB_WRITE_APP_ID"] == "" || !secrets["GH_AW_GITHUB_WRITE_APP_PRIVATE_KEY"] {
				t.Fatalf("app mode without its credentials: %v %v", names, secrets)
			}
		case "pat":
			if !secrets["GH_AW_GITHUB_WRITE_PAT"] {
				t.Fatalf("pat mode without its token: %v", secrets)
			}
		case "workflow-token":
		default:
			t.Fatalf("unexpected auth mode %q", mode)
		}
	}
	near := func(label string, got, want, tolerance float64) {
		t.Helper()
		if math.Abs(got-want) > tolerance {
			t.Errorf("%s = %.3f, want %.3f ± %.3f", label, got, want, tolerance)
		}
	}
	near("app share", float64(modes["app"])/n, actionsConfigPApp, 0.015)
	near("pat share", float64(modes["pat"])/n, actionsConfigPPAT, 0.015)
	near("extra variables", variableSum/n, actionsConfigExtraVarMean, 0.04)
	near("extra secrets", secretSum/n, actionsConfigExtraSecMean, 0.05)
	// Organization draws exclude names already taken at repository scope, so
	// their mean sits slightly below the prior.
	near("organization variables", orgVariableSum/n, actionsConfigOrgVarMean, 0.08)
	near("organization secrets", orgSecretSum/n, actionsConfigOrgSecMean, 0.08)
}

func TestHistoryActionsConfigRoutes(t *testing.T) {
	scenario := actionsConfigTestScenario()
	api := newHistoryGitRefTestAPI(t, scenario)
	const repo = "/repos/simulator/repo-00001/actions/"
	get := func(path, etag string) (*http.Response, actionsConfigPage, string) {
		t.Helper()
		res := requestHistoryGitRef(t, api, http.MethodGet, "/api/v3"+repo+path, etag)
		var page actionsConfigPage
		if res.Code == http.StatusOK {
			if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
				t.Fatalf("%s: %v %s", path, err, res.Body)
			}
		}
		return res.Result(), page, res.Body.String()
	}
	config := scenario.actionsConfigFor(1)

	res, page, _ := get("variables?per_page=100", "")
	if res.StatusCode != http.StatusOK || res.Header.Get("ETag") == "" || res.Header.Get("X-RateLimit-Resource") != "core" ||
		page.TotalCount != len(config.variables) || len(page.Variables) != min(len(config.variables), actionsConfigVariableMax) {
		t.Fatalf("variables: %d %v %+v", res.StatusCode, res.Header, page)
	}
	for _, row := range page.Variables {
		if row["name"] == "" || row["value"] == "" || row["created_at"] == nil || row["updated_at"] == nil {
			t.Fatalf("variable row %v", row)
		}
	}
	etag := res.Header.Get("ETag")
	if cached, _, body := get("variables?per_page=100", etag); cached.StatusCode != http.StatusNotModified || body != "" {
		t.Fatalf("revalidation: %d %s", cached.StatusCode, body)
	}

	// Pagination is by variable page size with a next Link.
	first, firstPage, _ := get("variables?per_page=1", "")
	if len(config.variables) > 1 && (first.Header.Get("Link") == "" || len(firstPage.Variables) != 1 || firstPage.TotalCount != len(config.variables)) {
		t.Fatalf("per_page=1: %v %+v", first.Header, firstPage)
	}
	if _, last, _ := get("variables?per_page=1&page="+string(rune('0'+len(config.variables))), ""); len(last.Variables) != 1 || last.Variables[0]["name"] != config.variables[len(config.variables)-1].name {
		t.Fatalf("last page: %+v", last)
	}

	// Detail agrees with the list; secret metadata never exposes a value.
	name := config.variables[0].name
	detailRes, _, body := get("variables/"+name, "")
	if detailRes.StatusCode != http.StatusOK || !strings.Contains(body, `"value":"`+config.variables[0].value+`"`) {
		t.Fatalf("variable detail: %d %s", detailRes.StatusCode, body)
	}
	secretRes, secretPage, secretBody := get("secrets", "")
	if secretRes.StatusCode != http.StatusOK || secretPage.TotalCount != len(config.secrets) || strings.Contains(secretBody, `"value"`) {
		t.Fatalf("secrets: %d %s", secretRes.StatusCode, secretBody)
	}
	if detail, _, text := get("secrets/"+config.secrets[0].name, ""); detail.StatusCode != http.StatusOK || strings.Contains(text, `"value"`) {
		t.Fatalf("secret detail: %d %s", detail.StatusCode, text)
	}
	for _, inherited := range []string{"organization-variables", "organization-secrets"} {
		if got, _, text := get(inherited, ""); got.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d %s", inherited, got.StatusCode, text)
		}
	}

	// Explicit errors for unsupported operations and scopes.
	for path, want := range map[string]int{
		"variables?page=0": 400, "variables?per_page=101": 400, "variables?name=x": 400,
		"variables/MISSING_NAME": 404, "secrets/MISSING_NAME": 404, "organization-variables/X": 404, "variables/a/b": 404,
	} {
		if res, _, _ := get(path, ""); res.StatusCode != want || res.Header.Get("ETag") != "" {
			t.Errorf("%s: %d, want %d", path, res.StatusCode, want)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodDelete} {
		if res := requestHistoryGitRef(t, api, method, repo+"variables", ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
			t.Errorf("%s: %d %v", method, res.Code, res.Header())
		}
	}
	if res := requestHistoryGitRef(t, api, http.MethodGet, "/repos/simulator/repo-00099/actions/variables", ""); res.Code != http.StatusNotFound {
		t.Errorf("unknown repository: %d", res.Code)
	}

	// Another repository carries its own configuration and validator.
	other := requestHistoryGitRef(t, api, http.MethodGet, "/repos/simulator/repo-00002/actions/variables?per_page=100", etag)
	if reflect.DeepEqual(scenario.actionsConfigFor(1), scenario.actionsConfigFor(2)) {
		t.Skip("two repositories drew identical configurations")
	}
	if other.Code != http.StatusOK {
		t.Errorf("validator must be repository scoped: %d", other.Code)
	}
}
