package simulator

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Repository Actions configuration (variables and secret metadata) is a
// structural fixture, not a fit to mined workflow activity: gh aw logs carry no
// repository settings. Counts and the authentication-mode mix are rounded priors
// that mirror how gh-aw control repositories are configured in practice: every
// repository selects exactly one write-authentication mode, App mode adds a
// variable for the App ID and a secret for its private key, PAT mode adds a
// token secret, and a few unrelated names appear in either scope. Variable
// values are closed-vocabulary synthetic placeholders and secret values are
// never exposed, as on GitHub.
const (
	actionsConfigPApp          = 0.45 // P(write mode is a GitHub App)
	actionsConfigPPAT          = 0.30 // P(write mode is a PAT); the remainder uses the workflow token
	actionsConfigPSeparateRead = 0.40 // P(a separate read credential exists)
	actionsConfigExtraVarMean  = 1.0  // Poisson mean of additional repository variables
	actionsConfigExtraSecMean  = 1.2  // Poisson mean of additional repository secrets
	actionsConfigOrgVarMean    = 0.8  // Poisson mean of inherited organization variables
	actionsConfigOrgSecMean    = 0.8  // Poisson mean of inherited organization secrets
	actionsConfigMaxExtra      = 8
	actionsConfigVariableMax   = 30  // GitHub caps variable pages at 30
	actionsConfigVariableDef   = 10  // GitHub default variable page size
	actionsConfigSecretMax     = 100 // GitHub caps secret pages at 100
	actionsConfigSecretDef     = 30
)

var (
	actionsConfigExtraVariables = []string{
		"GH_AW_DEFAULT_ADMISSION_URL", "GH_AW_DEFAULT_ADMISSION_AUDIENCE", "GH_AW_DEFAULT_ADMISSION_ON_OUTAGE",
		"SIM_REGION", "SIM_RELEASE_CHANNEL", "SIM_TEAM_OWNER", "SIM_COST_CENTER", "SIM_DEPLOY_ENVIRONMENT",
	}
	actionsConfigExtraSecrets = []string{
		"COPILOT_GITHUB_TOKEN", "SIM_REGISTRY_TOKEN", "SIM_NOTIFY_WEBHOOK", "SIM_SIGNING_KEY",
		"SIM_DEPLOY_KEY", "SIM_TELEMETRY_KEY", "SIM_CACHE_TOKEN", "SIM_ARCHIVE_KEY",
	}
)

type actionsConfigEntry struct {
	name      string
	value     string
	createdAt time.Time
	updatedAt time.Time
}

type actionsConfig struct {
	variables, secrets, orgVariables, orgSecrets []actionsConfigEntry
}

func actionsConfigPoisson(rng *rand.Rand, mean float64) int {
	limit, product, count := math.Exp(-mean), rng.Float64(), 0
	for product > limit && count < actionsConfigMaxExtra {
		count++
		product *= rng.Float64()
	}
	return count
}

// actionsConfigPick draws count distinct names from pool without replacement.
func actionsConfigPick(rng *rand.Rand, pool []string, count int, taken map[string]bool) []string {
	remaining := make([]string, 0, len(pool))
	for _, name := range pool {
		if !taken[name] {
			remaining = append(remaining, name)
		}
	}
	count = min(count, len(remaining))
	picked := make([]string, 0, count)
	for range count {
		index := rng.IntN(len(remaining))
		picked = append(picked, remaining[index])
		taken[remaining[index]] = true
		remaining = append(remaining[:index], remaining[index+1:]...)
	}
	return picked
}

func actionsConfigValue(name string, rng *rand.Rand) string {
	switch name {
	case "GH_AW_GITHUB_AUTH_MODE":
		return "workflow-token"
	case "GH_AW_GITHUB_WRITE_APP_ID", "GH_AW_GITHUB_READ_APP_ID":
		return strconv.Itoa(1_000_000 + rng.IntN(9_000_000))
	case "GH_AW_DEFAULT_ADMISSION_URL":
		return "https://admission.sim.invalid/api/admission"
	case "GH_AW_DEFAULT_ADMISSION_AUDIENCE":
		return "api://sim-admission"
	case "GH_AW_DEFAULT_ADMISSION_ON_OUTAGE":
		return []string{"allow", "deny"}[rng.IntN(2)]
	case "SIM_REGION":
		return []string{"sim-east", "sim-west", "sim-north"}[rng.IntN(3)]
	case "SIM_RELEASE_CHANNEL":
		return []string{"stable", "preview"}[rng.IntN(2)]
	case "SIM_DEPLOY_ENVIRONMENT":
		return []string{"development", "staging", "production"}[rng.IntN(3)]
	default:
		return "sim-" + strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(name, "SIM_"), "_", "-"))
	}
}

// actionsConfigFor derives one repository's configuration from its own PCG
// stream, so enabling the routes leaves every other draw unchanged.
func (s Scenario) actionsConfigFor(index int) actionsConfig {
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x616374696f6e7363, uint64(index)^0x6f6e666967766172)) // #nosec G115,G404 -- reproducible simulation, not security.
	asOf := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if s.History != nil {
		if parsed, err := time.Parse(time.RFC3339, s.History.AsOf); err == nil {
			asOf = parsed
		}
	}
	stamp := func() (time.Time, time.Time) {
		created := asOf.Add(-time.Duration(30+rng.IntN(400)) * 24 * time.Hour).Truncate(time.Second)
		updated := created.Add(time.Duration(rng.Int64N(int64(asOf.Sub(created)))))
		return created, updated.Truncate(time.Second)
	}
	build := func(names []string, values bool) []actionsConfigEntry {
		entries := make([]actionsConfigEntry, 0, len(names))
		for _, name := range names {
			entry := actionsConfigEntry{name: name}
			if values {
				entry.value = actionsConfigValue(name, rng)
			}
			entry.createdAt, entry.updatedAt = stamp()
			entries = append(entries, entry)
		}
		sort.Slice(entries, func(a, b int) bool { return entries[a].name < entries[b].name })
		return entries
	}

	variables := []string{"GH_AW_GITHUB_AUTH_MODE"}
	secrets := []string{}
	mode := "workflow-token"
	separateRead := rng.Float64() < actionsConfigPSeparateRead
	switch draw := rng.Float64(); {
	case draw < actionsConfigPApp:
		mode = "app"
		variables = append(variables, "GH_AW_GITHUB_WRITE_APP_ID")
		secrets = append(secrets, "GH_AW_GITHUB_WRITE_APP_PRIVATE_KEY")
		if separateRead {
			variables = append(variables, "GH_AW_GITHUB_READ_APP_ID")
			secrets = append(secrets, "GH_AW_GITHUB_READ_APP_PRIVATE_KEY")
		}
	case draw < actionsConfigPApp+actionsConfigPPAT:
		mode = "pat"
		secrets = append(secrets, "GH_AW_GITHUB_WRITE_PAT")
		if separateRead {
			secrets = append(secrets, "GH_AW_GITHUB_READ_PAT")
		}
	}
	takenVariables := map[string]bool{}
	for _, name := range variables {
		takenVariables[name] = true
	}
	takenSecrets := map[string]bool{}
	for _, name := range secrets {
		takenSecrets[name] = true
	}
	variables = append(variables, actionsConfigPick(rng, actionsConfigExtraVariables, actionsConfigPoisson(rng, actionsConfigExtraVarMean), takenVariables)...)
	secrets = append(secrets, actionsConfigPick(rng, actionsConfigExtraSecrets, actionsConfigPoisson(rng, actionsConfigExtraSecMean), takenSecrets)...)
	orgVariables := actionsConfigPick(rng, actionsConfigExtraVariables, actionsConfigPoisson(rng, actionsConfigOrgVarMean), takenVariables)
	orgSecrets := actionsConfigPick(rng, actionsConfigExtraSecrets, actionsConfigPoisson(rng, actionsConfigOrgSecMean), takenSecrets)

	config := actionsConfig{
		variables: build(variables, true), secrets: build(secrets, false),
		orgVariables: build(orgVariables, true), orgSecrets: build(orgSecrets, false),
	}
	for index := range config.variables {
		if config.variables[index].name == "GH_AW_GITHUB_AUTH_MODE" {
			config.variables[index].value = mode
		}
	}
	return config
}

// serveHistoryActionsConfig serves the GET-only Actions configuration routes
// for scenario repositories: variables, variable detail, secret metadata,
// secret detail, and inherited organization variables and secrets. tail is the
// path after /actions/ and starts with the collection name.
func (s Scenario) serveHistoryActionsConfig(writer http.ResponseWriter, request *http.Request, repository string, tail []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.repositoryIndex(repository)
	if !ok {
		writeNotFound(writer)
		return
	}
	collection := tail[0]
	detail := len(tail) == 2 && tail[1] != ""
	switch {
	case len(tail) == 2 && tail[1] == "":
	case len(tail) > 2, detail && (collection == "organization-variables" || collection == "organization-secrets"):
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	config := s.actionsConfigFor(index)
	var entries []actionsConfigEntry
	key, withValue, maxSize, defaultSize := "variables", true, actionsConfigVariableMax, actionsConfigVariableDef
	switch collection {
	case "variables":
		entries = config.variables
	case "organization-variables":
		entries = config.orgVariables
	case "secrets":
		entries, key, withValue, maxSize, defaultSize = config.secrets, "secrets", false, actionsConfigSecretMax, actionsConfigSecretDef
	case "organization-secrets":
		entries, key, withValue, maxSize, defaultSize = config.orgSecrets, "secrets", false, actionsConfigSecretMax, actionsConfigSecretDef
	default:
		writeNotFound(writer)
		return
	}
	render := func(entry actionsConfigEntry) map[string]any {
		row := map[string]any{
			"name":       entry.name,
			"created_at": entry.createdAt.Format(time.RFC3339),
			"updated_at": entry.updatedAt.Format(time.RFC3339),
		}
		if withValue {
			row["value"] = entry.value
		}
		return row
	}
	var payload any
	if detail {
		for _, entry := range entries {
			if entry.name == tail[1] {
				payload = render(entry)
			}
		}
		if payload == nil {
			writeNotFound(writer)
			return
		}
	} else {
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil || !validReleaseListQuery(query) {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported Actions configuration query")
			return
		}
		// GitHub clamps oversized page sizes to the collection maximum.
		if size, err := strconv.Atoi(query.Get("per_page")); err == nil && size > maxSize && size <= 100 {
			query.Set("per_page", strconv.Itoa(maxSize))
		}
		start, end, page, valid := historyPageWithDefault(query, len(entries), defaultSize)
		if !valid {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid Actions configuration pagination")
			return
		}
		rows := make([]map[string]any, 0, end-start)
		for _, entry := range entries[start:end] {
			rows = append(rows, render(entry))
		}
		if end < len(entries) {
			historyLink(writer, request, page)
		}
		payload = map[string]any{"total_count": len(entries), key: rows}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Actions configuration")
		return
	}
	writeConditionalJSON(writer, request, body)
}
