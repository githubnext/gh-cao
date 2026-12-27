package simulator

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The Dependabot alert lifecycle is a structural fixture, not a fit to mined
// workflow activity: gh-aw logs carry no Dependabot alerts. The parameters below
// are rounded priors for a busy tool repository with Go, npm, pip and Actions
// manifests (a few advisories per month, each often affecting several manifests,
// most resolved by an update within days, a minority dismissed or auto-dismissed,
// a tail that stays open). They are checked only for reproducibility and for
// matching their own stated families. Alert timestamps are anchored at the fixed
// synthetic fixture clock so no alert is ever newer than the collection time.
const (
	dependabotRepositoryID    = 912001 // synthetic repository id behind the numeric pagination alias
	alertCountMedian          = 160.0  // log-normal median number of alerts
	alertCountSigma           = 0.45
	alertMinCount             = 101 // more than one 100-entry page, so cursors are exercised
	alertMaxCount             = 500
	alertClusterGapMedianDays = 2.0 // log-normal median spacing between advisory clusters
	alertClusterGapSigma      = 1.2
	alertClusterContinueP     = 0.45 // geometric continuation of manifests affected by one advisory
	alertClusterMax           = 8
	alertWithinClusterMeanSec = 25.0 // exponential spacing between alerts of one advisory
	alertNeverResolvedP       = 0.12 // P(alert stays open however long the history)
	alertResolutionClusterRho = 0.6  // loading of the shared per-advisory latent on resolution time
	alertEPSSMedian           = 0.0009
	alertEPSSSigma            = 1.6
	alertDefaultPageSize      = 30
	alertMaxPageSize          = 100
)

// Categorical priors, listed in sampling order.
var (
	alertSeverities     = []string{"low", "medium", "high", "critical"}
	alertSeverityP      = []float64{0.17, 0.45, 0.28, 0.10}
	alertSeverityTTR    = map[string]float64{"low": 1.8, "medium": 1.0, "high": 0.6, "critical": 0.4} // resolution-time multiplier
	alertEcosystems     = []string{"npm", "go", "pip", "actions"}
	alertEcosystemP     = []float64{0.55, 0.25, 0.10, 0.10}
	alertResolutions    = []string{"fixed", "dismissed", "auto_dismissed"}
	alertResolutionP    = []float64{0.72, 0.16, 0.12}
	alertResolutionDays = map[string][2]float64{ // log-normal median days and sigma
		"fixed": {5, 1.3}, "dismissed": {18, 1.4}, "auto_dismissed": {1.5, 1.0},
	}
	alertDismissReasons  = []string{"fix_started", "inaccurate", "no_bandwidth", "not_used", "tolerable_risk"}
	alertDismissReasonP  = []float64{0.15, 0.10, 0.15, 0.20, 0.40}
	alertCVSSRange       = map[string][2]float64{"low": {0.1, 3.9}, "medium": {4.0, 6.9}, "high": {7.0, 8.9}, "critical": {9.0, 10.0}}
	alertCWEs            = []string{"CWE-20", "CWE-22", "CWE-79", "CWE-400", "CWE-416", "CWE-476", "CWE-770", "CWE-1333"}
	alertGHSAAlphabet    = "23456789cfghjmpqrvwx"
	alertManifests       = map[string][]string{"npm": {"package-lock.json", "docs/package-lock.json"}, "go": {"go.mod"}, "pip": {"requirements.txt"}, "actions": {".github/workflows/ci.yml"}}
	alertSupportedParams = []string{"state", "severity", "ecosystem", "package", "manifest", "scope", "sort", "direction", "per_page", "before", "after"}
)

type dependabotAlert struct {
	number        int
	created       time.Time
	ended         time.Time // zero while open
	state         string
	severity      string
	ecosystem     string
	pkg           string
	manifest      string
	scope         string
	ghsa, cve     string
	cwe           string
	score         float64
	epss, epssPct float64
	published     time.Time
	dismissReason string
	patched       string
}

func (a dependabotAlert) updated() time.Time {
	if !a.ended.IsZero() {
		return a.ended
	}
	return a.created
}

func categorical(rng *rand.Rand, values []string, weights []float64) string {
	u := rng.Float64()
	for i, w := range weights {
		if u < w {
			return values[i]
		}
		u -= w
	}
	return values[len(values)-1]
}

func ghsaID(rng *rand.Rand) string {
	part := func() string {
		out := make([]byte, 4)
		for i := range out {
			out[i] = alertGHSAAlphabet[rng.IntN(len(alertGHSAAlphabet))]
		}
		return string(out)
	}
	return "GHSA-" + part() + "-" + part() + "-" + part()
}

// compilerDependabotAlerts returns the github/gh-aw alerts in creation order
// (oldest first, numbered from one). It uses its own PCG stream, so enabling it
// leaves every other draw unchanged. Advisories arrive in clusters whose
// alerts share an ecosystem, package, severity and a resolution-time latent.
func compilerDependabotAlerts(seed int64) []dependabotAlert {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x64657062616c6572, 0x616c65727473)) // #nosec G115,G404 -- reproducible simulation, not security.
	count := int(math.Round(alertCountMedian * math.Exp(alertCountSigma*rng.NormFloat64())))
	count = min(max(count, alertMinCount), alertMaxCount)

	anchor := historyCompilerPublishedAt
	alerts := make([]dependabotAlert, 0, count+alertClusterMax)
	at := anchor
	for len(alerts) < count {
		gapDays := alertClusterGapMedianDays * math.Exp(alertClusterGapSigma*rng.NormFloat64())
		at = at.Add(-time.Duration(gapDays * float64(24*time.Hour)))
		size := 1
		for size < alertClusterMax && rng.Float64() < alertClusterContinueP {
			size++
		}
		ecosystem := categorical(rng, alertEcosystems, alertEcosystemP)
		severity := categorical(rng, alertSeverities, alertSeverityP)
		clusterLatent := rng.NormFloat64()
		pkgIndex := rng.IntN(60)
		ghsa := ghsaID(rng)
		cve := ""
		if rng.Float64() >= 0.1 {
			cve = fmt.Sprintf("CVE-%d-%d", 2024+rng.IntN(3), 1000+rng.IntN(60000))
		}
		bounds := alertCVSSRange[severity]
		score := math.Round((bounds[0]+rng.Float64()*(bounds[1]-bounds[0]))*10) / 10
		epssZ := rng.NormFloat64()
		epss := min(alertEPSSMedian*math.Exp(alertEPSSSigma*epssZ), 1)
		epssPct := 0.5 * math.Erfc(-epssZ/math.Sqrt2)
		published := at.Add(-time.Duration(math.Exp(2.0+1.2*rng.NormFloat64()) * float64(time.Hour)))
		cwe := alertCWEs[rng.IntN(len(alertCWEs))]
		created := at
		for i := 0; i < size; i++ {
			if i > 0 {
				created = created.Add(time.Duration(rng.ExpFloat64() * alertWithinClusterMeanSec * float64(time.Second)))
			}
			alert := dependabotAlert{
				created: created.Truncate(time.Second), severity: severity, ecosystem: ecosystem,
				pkg:      fmt.Sprintf("synthetic-%s-package-%02d", ecosystem, pkgIndex),
				manifest: alertManifests[ecosystem][rng.IntN(len(alertManifests[ecosystem]))],
				ghsa:     ghsa, cve: cve, cwe: cwe, score: score, epss: epss, epssPct: epssPct, published: published.Truncate(time.Second),
				scope:   "runtime",
				patched: fmt.Sprintf("%d.%d.%d", 1+rng.IntN(4), rng.IntN(20), rng.IntN(10)),
			}
			if ecosystem != "actions" && rng.Float64() < 0.3 {
				alert.scope = "development"
			}
			alert.state = "open"
			if rng.Float64() >= alertNeverResolvedP {
				kind := categorical(rng, alertResolutions, alertResolutionP)
				params := alertResolutionDays[kind]
				latent := alertResolutionClusterRho*clusterLatent + math.Sqrt(1-alertResolutionClusterRho*alertResolutionClusterRho)*rng.NormFloat64()
				days := params[0] * alertSeverityTTR[severity] * math.Exp(params[1]*latent)
				ended := created.Add(max(time.Duration(days*float64(24*time.Hour)), time.Minute)).Truncate(time.Second)
				if !ended.After(anchor) {
					alert.state, alert.ended = kind, ended
					if kind == "dismissed" {
						alert.dismissReason = categorical(rng, alertDismissReasons, alertDismissReasonP)
					}
				}
			}
			alerts = append(alerts, alert)
		}
	}
	// Alerts were drawn newest cluster first; number them in creation order.
	slices.Reverse(alerts)
	sort.SliceStable(alerts, func(i, j int) bool { return alerts[i].created.Before(alerts[j].created) })
	for i := range alerts {
		alerts[i].number = i + 1
	}
	return alerts
}

func (a dependabotAlert) body() map[string]any {
	api := "https://api.github.com/repos/" + historyCompilerRepository + "/dependabot/alerts/" + strconv.Itoa(a.number)
	stamp := func(t time.Time) any {
		if t.IsZero() {
			return nil
		}
		return t.UTC().Format(time.RFC3339)
	}
	var fixedAt, dismissedAt, autoDismissedAt any
	var dismissedBy, dismissedReason, dismissedComment any
	switch a.state {
	case "fixed":
		fixedAt = stamp(a.ended)
	case "dismissed":
		dismissedAt = stamp(a.ended)
		dismissedBy = map[string]any{"login": "synthetic-maintainer", "id": 1, "type": "User", "site_admin": false}
		dismissedReason = a.dismissReason
		dismissedComment = "Synthetic dismissal."
	case "auto_dismissed":
		autoDismissedAt = stamp(a.ended)
	}
	pkg := map[string]any{"ecosystem": a.ecosystem, "name": a.pkg}
	vulnerability := map[string]any{
		"package": pkg, "severity": a.severity,
		"vulnerable_version_range": "< " + a.patched,
		"first_patched_version":    map[string]any{"identifier": a.patched},
	}
	vector := "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:N"
	identifiers := []map[string]any{{"type": "GHSA", "value": a.ghsa}}
	var cve any
	if a.cve != "" {
		cve = a.cve
		identifiers = append(identifiers, map[string]any{"type": "CVE", "value": a.cve})
	}
	return map[string]any{
		"number": a.number, "state": a.state,
		"dependency": map[string]any{"package": pkg, "manifest_path": a.manifest, "scope": a.scope},
		"security_advisory": map[string]any{
			"ghsa_id": a.ghsa, "cve_id": cve, "summary": "Synthetic advisory for " + a.pkg,
			"description": "Synthetic advisory description.", "vulnerabilities": []any{vulnerability},
			"severity": a.severity,
			"cvss":     map[string]any{"score": a.score, "vector_string": vector},
			"cvss_severities": map[string]any{
				"cvss_v3": map[string]any{"score": a.score, "vector_string": vector},
				"cvss_v4": map[string]any{"score": 0.0, "vector_string": nil},
			},
			"epss":         map[string]any{"percentage": a.epss, "percentile": a.epssPct},
			"cwes":         []map[string]any{{"cwe_id": a.cwe, "name": "Synthetic weakness " + a.cwe}},
			"identifiers":  identifiers,
			"references":   []map[string]any{{"url": "https://github.com/advisories/" + a.ghsa}},
			"published_at": stamp(a.published), "updated_at": stamp(a.published), "withdrawn_at": nil,
		},
		"security_vulnerability": vulnerability,
		"url":                    api, "html_url": "https://github.com/" + historyCompilerRepository + "/security/dependabot/" + strconv.Itoa(a.number),
		"created_at": stamp(a.created), "updated_at": stamp(a.updated()),
		"dismissed_at": dismissedAt, "dismissed_by": dismissedBy, "dismissed_reason": dismissedReason,
		"dismissed_comment": dismissedComment, "fixed_at": fixedAt, "auto_dismissed_at": autoDismissedAt,
	}
}

type dependabotAlertQuery struct {
	states, severities, ecosystems, packages, manifests map[string]bool
	scope, sort, direction                              string
	size                                                int
	after, before                                       string
}

func csvSet(value string, allowed []string) (map[string]bool, bool) {
	set := map[string]bool{}
	for _, item := range strings.Split(value, ",") {
		if item == "" || (allowed != nil && !slices.Contains(allowed, item)) {
			return nil, false
		}
		set[item] = true
	}
	return set, true
}

// parseDependabotAlertQuery rejects every unsupported or malformed parameter
// instead of ignoring it, as GitHub answers 422 for invalid selections.
func parseDependabotAlertQuery(query url.Values) (dependabotAlertQuery, string) {
	parsed := dependabotAlertQuery{sort: "created", direction: "desc", size: alertDefaultPageSize}
	for key, values := range query {
		if !slices.Contains(alertSupportedParams, key) {
			return parsed, "Unsupported parameter: " + key
		}
		if len(values) != 1 || values[0] == "" {
			return parsed, "Invalid parameter: " + key
		}
	}
	var ok bool
	for _, field := range []struct {
		name    string
		set     *map[string]bool
		allowed []string
	}{
		{"state", &parsed.states, []string{"open", "fixed", "dismissed", "auto_dismissed"}},
		{"severity", &parsed.severities, alertSeverities},
		{"ecosystem", &parsed.ecosystems, nil},
		{"package", &parsed.packages, nil},
		{"manifest", &parsed.manifests, nil},
	} {
		if value := query.Get(field.name); value != "" {
			if *field.set, ok = csvSet(value, field.allowed); !ok {
				return parsed, "Invalid parameter: " + field.name
			}
		}
	}
	if value := query.Get("scope"); value != "" {
		if value != "runtime" && value != "development" {
			return parsed, "Invalid parameter: scope"
		}
		parsed.scope = value
	}
	if value := query.Get("sort"); value != "" {
		if value != "created" && value != "updated" && value != "epss_percentage" {
			return parsed, "Invalid parameter: sort"
		}
		parsed.sort = value
	}
	if value := query.Get("direction"); value != "" {
		if value != "asc" && value != "desc" {
			return parsed, "Invalid parameter: direction"
		}
		parsed.direction = value
	}
	if value := query.Get("per_page"); value != "" {
		size, err := strconv.Atoi(value)
		if err != nil || size < 1 || size > alertMaxPageSize {
			return parsed, "Invalid parameter: per_page"
		}
		parsed.size = size
	}
	parsed.after, parsed.before = query.Get("after"), query.Get("before")
	if parsed.after != "" && parsed.before != "" {
		return parsed, "after and before cannot be combined"
	}
	return parsed, ""
}

func (q dependabotAlertQuery) matches(a dependabotAlert) bool {
	return (q.states == nil || q.states[a.state]) && (q.severities == nil || q.severities[a.severity]) &&
		(q.ecosystems == nil || q.ecosystems[a.ecosystem]) && (q.packages == nil || q.packages[a.pkg]) &&
		(q.manifests == nil || q.manifests[a.manifest]) && (q.scope == "" || q.scope == a.scope)
}

// order returns the alerts in the requested sort order; ties break on number so
// the order is total and cursors are stable.
func (q dependabotAlertQuery) order(alerts []dependabotAlert) []dependabotAlert {
	ordered := slices.Clone(alerts)
	key := func(a dependabotAlert) float64 {
		switch q.sort {
		case "updated":
			return float64(a.updated().Unix())
		case "epss_percentage":
			return a.epss
		}
		return float64(a.created.Unix())
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		ki, kj := key(ordered[i]), key(ordered[j])
		if ki != kj {
			return (ki < kj) == (q.direction == "asc")
		}
		return (ordered[i].number < ordered[j].number) == (q.direction == "asc")
	})
	return ordered
}

func (q dependabotAlertQuery) cursor(seed int64, rank, number int) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "simulator/dependabot-cursor/%d/%s/%s/%d/%d", seed, q.sort, q.direction, rank, number))
	return base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "c:%d:%d:%x", rank, number, sum[:4]))
}

// rank validates a cursor and returns its position in the full ordering. A
// cursor minted for another sort, direction, seed or alert is rejected.
func (q dependabotAlertQuery) rank(seed int64, ordered []dependabotAlert, cursor string) (int, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(string(raw), ":")
	if len(parts) != 4 || parts[0] != "c" {
		return 0, false
	}
	rank, err1 := strconv.Atoi(parts[1])
	number, err2 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || rank < 0 || rank >= len(ordered) || ordered[rank].number != number ||
		q.cursor(seed, rank, number) != cursor {
		return 0, false
	}
	return rank, true
}

func writeDependabotValidation(writer http.ResponseWriter, message string) {
	writer.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"message":           "Validation Failed: " + message,
		"documentation_url": "https://docs.github.com/rest/dependabot/alerts#list-dependabot-alerts-for-a-repository",
		"status":            "422",
	})
}

// serveDependabotAlerts serves GET /repos/github/gh-aw/dependabot/alerts, and
// its numeric alias /repositories/{id}/dependabot/alerts, as the cursor-paginated
// array GitHub returns: default page size 30, a 100-entry cap, opaque before and
// after cursors with next and prev Link headers (on the numeric alias, as
// GitHub emits), state/severity/ecosystem/package/manifest/scope filters, sort by
// created, updated or EPSS, and an entity tag. Unfiltered reads return every
// state. Scenario repositories answer the explicit "alerts disabled" 403 and
// unknown repositories 404; they never fall through to repository metadata.
func (s Scenario) serveDependabotAlerts(writer http.ResponseWriter, request *http.Request, repository string, alias bool) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if repository != historyCompilerRepository {
		if _, exists := s.repositoryIndex(repository); exists && !alias {
			writer.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"message":           "Dependabot alerts are disabled for this repository.",
				"documentation_url": "https://docs.github.com/rest/dependabot/alerts#list-dependabot-alerts-for-a-repository",
				"status":            "403",
			})
			return
		}
		writeNotFound(writer)
		return
	}
	query, problem := parseDependabotAlertQuery(request.URL.Query())
	if problem != "" {
		writeDependabotValidation(writer, problem)
		return
	}
	ordered := query.order(compilerDependabotAlerts(s.Seed))
	lower, upper := -1, len(ordered) // exclusive rank bounds selected by the cursor
	switch {
	case query.after != "":
		rank, ok := query.rank(s.Seed, ordered, query.after)
		if !ok {
			writeDependabotValidation(writer, "Invalid cursor: after")
			return
		}
		lower = rank
	case query.before != "":
		rank, ok := query.rank(s.Seed, ordered, query.before)
		if !ok {
			writeDependabotValidation(writer, "Invalid cursor: before")
			return
		}
		upper = rank
	}
	var matched []int // ranks of every alert passing the filters
	for rank, alert := range ordered {
		if query.matches(alert) {
			matched = append(matched, rank)
		}
	}
	window := matched[:0:0]
	for _, rank := range matched {
		if rank > lower && rank < upper {
			window = append(window, rank)
		}
	}
	page := window
	if len(page) > query.size {
		if query.before != "" {
			page = page[len(page)-query.size:]
		} else {
			page = page[:query.size]
		}
	}
	rows := make([]map[string]any, 0, len(page))
	for _, rank := range page {
		rows = append(rows, ordered[rank].body())
	}
	if len(page) > 0 {
		hasNext := page[len(page)-1] != matched[len(matched)-1]
		hasPrev := page[0] != matched[0]
		var links []string
		if hasNext {
			links = append(links, dependabotAlertLink(request, "after", query.cursor(s.Seed, page[len(page)-1], ordered[page[len(page)-1]].number), "next"))
		}
		if hasPrev {
			links = append(links, dependabotAlertLink(request, "before", query.cursor(s.Seed, page[0], ordered[page[0]].number), "prev"))
		}
		if len(links) > 0 {
			writer.Header().Set("Link", strings.Join(links, ", "))
		}
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Dependabot alerts")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// dependabotAlertLink points at the numeric repository alias, keeps every other
// selection parameter, and swaps only the cursor.
func dependabotAlertLink(request *http.Request, name, cursor, rel string) string {
	next := url.URL{Scheme: "http", Host: request.Host, Path: "/repositories/" + strconv.Itoa(dependabotRepositoryID) + "/dependabot/alerts"}
	if prefix, ok := request.Context().Value(apiPathPrefixKey{}).(string); ok {
		next.Path = prefix + next.Path
	}
	if request.TLS != nil {
		next.Scheme = "https"
	}
	parameters := request.URL.Query()
	parameters.Del("after")
	parameters.Del("before")
	parameters.Set(name, cursor)
	next.RawQuery = parameters.Encode()
	return fmt.Sprintf(`<%s>; rel=%q`, next.String(), rel)
}
