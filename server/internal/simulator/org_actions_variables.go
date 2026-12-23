package simulator

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Organization Actions variables are a structural fixture, not a fit to mined
// workflow activity: gh aw logs carry no organization settings. The rounded
// priors mirror how gh-aw fleets are configured in practice: an organization
// that rolls out the admission server sets its URL (and usually its audience)
// once at organization scope so every repository inherits it, and a few
// unrelated names appear beside them. Values are closed-vocabulary synthetic
// placeholders. The list is independent of the per-repository inherited
// "organization-variables" draws, which are not unioned across repositories.
const (
	orgVariablesPAdmission = 0.60 // P(organization sets the admission server URL)
	orgVariablesPAudience  = 0.90 // P(audience is set | URL is set)
	orgVariablesPOutage    = 0.50 // P(outage policy is set | URL is set)
	orgVariablesExtraMean  = 1.5  // Poisson mean of additional organization variables
	orgVariablesPPrivate   = 0.15 // P(visibility is private repositories only); the rest are all
)

type orgVariable struct {
	name       string
	value      string
	visibility string
	createdAt  time.Time
	updatedAt  time.Time
}

func orgVariablePool() []string {
	pool := []string{}
	for _, name := range actionsConfigExtraVariables {
		if strings.HasPrefix(name, "SIM_") {
			pool = append(pool, name)
		}
	}
	return pool
}

// orgIndex returns the synthetic organization's index: 0 for the repository
// owner, otherwise the user-membership index.
func (s Scenario) orgIndex(org string) (int, bool) {
	owner, known := s.orgIsKnown(org)
	if !known {
		return 0, false
	}
	if owner {
		return 0, true
	}
	var index int
	_, _ = fmt.Sscanf(org, "sim-org-%04d", &index)
	return index, true
}

// orgVariablesFor derives one organization's variables from its own PCG
// stream, so enabling the route leaves every other draw unchanged.
func (s Scenario) orgVariablesFor(index int) []orgVariable {
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x6f72677661726961, uint64(index)^0x626c65736c697374)) // #nosec G115,G404 -- reproducible simulation, not security.
	asOf := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if s.History != nil {
		if parsed, err := time.Parse(time.RFC3339, s.History.AsOf); err == nil {
			asOf = parsed
		}
	}
	names := []string{}
	if rng.Float64() < orgVariablesPAdmission {
		names = append(names, "GH_AW_DEFAULT_ADMISSION_URL")
		if rng.Float64() < orgVariablesPAudience {
			names = append(names, "GH_AW_DEFAULT_ADMISSION_AUDIENCE")
		}
		if rng.Float64() < orgVariablesPOutage {
			names = append(names, "GH_AW_DEFAULT_ADMISSION_ON_OUTAGE")
		}
	}
	taken := map[string]bool{}
	for _, name := range names {
		taken[name] = true
	}
	names = append(names, actionsConfigPick(rng, orgVariablePool(), actionsConfigPoisson(rng, orgVariablesExtraMean), taken)...)
	sort.Strings(names)
	variables := make([]orgVariable, 0, len(names))
	for _, name := range names {
		created := asOf.Add(-time.Duration(30+rng.IntN(400)) * 24 * time.Hour).Truncate(time.Second)
		updated := created.Add(time.Duration(rng.Int64N(int64(asOf.Sub(created))))).Truncate(time.Second)
		visibility := "all"
		if rng.Float64() < orgVariablesPPrivate {
			visibility = "private"
		}
		variables = append(variables, orgVariable{
			name: name, value: actionsConfigValue(name, rng), visibility: visibility, createdAt: created, updatedAt: updated,
		})
	}
	return variables
}

// serveOrgVariables serves the GET-only organization Actions variable routes:
// GET /orgs/{org}/actions/variables (total_count, variables, per_page up to 30
// with a default of 10, page, a next Link and an entity tag) and
// GET /orgs/{org}/actions/variables/{name}. tail is the path after
// /orgs/{org}/actions/variables. Unknown organizations and names answer 404,
// unsupported queries answer 400, and creation, update and deletion answer 405
// rather than silently succeeding.
func (s Scenario) serveOrgVariables(writer http.ResponseWriter, request *http.Request, org string, tail []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, known := s.orgIndex(org)
	if !known || len(tail) > 1 {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	variables := s.orgVariablesFor(index)
	render := func(variable orgVariable) map[string]any {
		return map[string]any{
			"name": variable.name, "value": variable.value, "visibility": variable.visibility,
			"created_at": variable.createdAt.Format(time.RFC3339), "updated_at": variable.updatedAt.Format(time.RFC3339),
		}
	}
	var payload any
	if len(tail) == 1 {
		for _, variable := range variables {
			if variable.name == tail[0] {
				payload = render(variable)
			}
		}
		if payload == nil {
			writeNotFound(writer)
			return
		}
	} else {
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil || !validReleaseListQuery(query) {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported organization variable query")
			return
		}
		// GitHub clamps oversized page sizes to the collection maximum.
		if size, err := strconv.Atoi(query.Get("per_page")); err == nil && size > actionsConfigVariableMax && size <= 100 {
			query.Set("per_page", strconv.Itoa(actionsConfigVariableMax))
		}
		start, end, page, valid := historyPageWithDefault(query, len(variables), actionsConfigVariableDef)
		if !valid {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid organization variable pagination")
			return
		}
		rows := make([]map[string]any, 0, end-start)
		for _, variable := range variables[start:end] {
			rows = append(rows, render(variable))
		}
		if end < len(variables) {
			historyLink(writer, request, page)
		}
		payload = map[string]any{"total_count": len(variables), "variables": rows}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic organization variable")
		return
	}
	writeConditionalJSON(writer, request, body)
}
