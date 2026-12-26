package simulator

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

const testDependabotAlertsPath = "/repos/github/gh-aw/dependabot/alerts"

type listedAlert struct {
	Number         int                       `json:"number"`
	State          string                    `json:"state"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`
	FixedAt        *time.Time                `json:"fixed_at"`
	DismissedAt    *time.Time                `json:"dismissed_at"`
	AutoDismissed  *time.Time                `json:"auto_dismissed_at"`
	DismissedBy    any                       `json:"dismissed_by"`
	DismissReason  *string                   `json:"dismissed_reason"`
	Advisory       struct{ Severity string } `json:"security_advisory"`
	SecurityVuln   struct{ Severity string } `json:"security_vulnerability"`
	DependencyBody struct {
		Package struct{ Ecosystem, Name string } `json:"package"`
		Scope   string                           `json:"scope"`
	} `json:"dependency"`
}

func TestDependabotAlertsDeterministicAndConsistent(t *testing.T) {
	first := compilerDependabotAlerts(42)
	if !reflect.DeepEqual(first, compilerDependabotAlerts(42)) {
		t.Fatal("alerts are not reproducible for a fixed seed")
	}
	if reflect.DeepEqual(first, compilerDependabotAlerts(43)) {
		t.Fatal("alerts ignore the scenario seed")
	}
	if len(first) < alertMinCount {
		t.Fatalf("%d alerts, want more than one 100-entry page", len(first))
	}
	for i, alert := range first {
		if alert.number != i+1 || (i > 0 && alert.created.Before(first[i-1].created)) || alert.created.After(historyCompilerPublishedAt) {
			t.Fatalf("alert %d is misnumbered, unordered or in the future: %+v", i, alert)
		}
		if (alert.state == "open") != alert.ended.IsZero() || (!alert.ended.IsZero() && (alert.ended.Before(alert.created) || alert.ended.After(historyCompilerPublishedAt))) {
			t.Fatalf("alert %d state %s contradicts terminal time %v", alert.number, alert.state, alert.ended)
		}
		if (alert.state == "dismissed") != (alert.dismissReason != "") {
			t.Fatalf("alert %d dismissal reason %q for state %s", alert.number, alert.dismissReason, alert.state)
		}
	}
}

func TestDependabotAlertDistributions(t *testing.T) {
	const seeds = 3000
	var counts []float64
	severity, ecosystem := map[string]float64{}, map[string]float64{}
	var total, resolvedOld, old float64
	ttr := map[string][]float64{} // days, fixed alerts created long before the anchor so censoring is negligible
	clusters, clusterSizes := 0.0, 0.0
	for seed := int64(1); seed <= seeds; seed++ {
		alerts := compilerDependabotAlerts(seed)
		counts = append(counts, float64(len(alerts)))
		if seed > 400 {
			continue
		}
		for i, alert := range alerts {
			total++
			severity[alert.severity]++
			ecosystem[alert.ecosystem]++
			if i == 0 || alert.created.Sub(alerts[i-1].created) > 10*time.Minute {
				clusters++
			}
			clusterSizes++
			if historyCompilerPublishedAt.Sub(alert.created) < 150*24*time.Hour {
				continue
			}
			old++
			if !alert.ended.IsZero() {
				resolvedOld++
				if alert.state == "fixed" {
					ttr[alert.severity] = append(ttr[alert.severity], alert.ended.Sub(alert.created).Hours()/24)
				}
			}
		}
	}
	within := func(name string, got, want, tolerance float64) {
		t.Helper()
		if math.Abs(got-want) > tolerance*want {
			t.Errorf("%s = %.4f, want %.4f ±%.0f%%", name, got, want, tolerance*100)
		}
	}
	sort.Float64s(counts)
	quantile := func(sorted []float64, q float64) float64 { return sorted[int(q*float64(len(sorted)-1))] }
	within("count p50", quantile(counts, 0.5), alertCountMedian, 0.1)
	within("count p95", quantile(counts, 0.95), alertCountMedian*math.Exp(1.645*alertCountSigma), 0.15)
	for i, name := range alertSeverities {
		within("severity "+name, severity[name]/total, alertSeverityP[i], 0.15)
	}
	for i, name := range alertEcosystems {
		within("ecosystem "+name, ecosystem[name]/total, alertEcosystemP[i], 0.15)
	}
	within("resolved share of old alerts", resolvedOld/old, 1-alertNeverResolvedP, 0.05)
	// Fixed time-to-resolution is log-normal(severity multiplier x 5 d, 1.3), so its median scales with severity.
	for _, name := range alertSeverities {
		sample := ttr[name]
		if len(sample) < 200 {
			t.Fatalf("only %d fixed %s alerts", len(sample), name)
		}
		sort.Float64s(sample)
		within("fixed ttr p50 "+name, quantile(sample, 0.5), alertResolutionDays["fixed"][0]*alertSeverityTTR[name], 0.2)
	}
	within("alerts per advisory cluster", clusterSizes/clusters, 1/(1-alertClusterContinueP)*(1-math.Pow(alertClusterContinueP, alertClusterMax)), 0.2)
}

func getDependabot(t *testing.T, api *API, path, etag string) (int, http.Header, []byte) {
	t.Helper()
	res := requestRelease(t, api, http.MethodGet, path, etag)
	return res.Code, res.Header(), res.Body.Bytes()
}

func nextAlertLink(t *testing.T, header http.Header, rel string) string {
	t.Helper()
	for _, part := range strings.Split(header.Get("Link"), ", ") {
		link, tail, _ := strings.Cut(part, ">; rel=")
		if tail == `"`+rel+`"` {
			parsed, err := url.Parse(strings.TrimPrefix(link, "<"))
			if err != nil || !strings.HasPrefix(parsed.Path, "/api/v3/repositories/"+strconv.Itoa(dependabotRepositoryID)+"/dependabot/alerts") {
				t.Fatalf("link %q does not use the numeric alias", part)
			}
			return parsed.RequestURI()
		}
	}
	return ""
}

func TestDependabotAlertsPaginateByCursor(t *testing.T) {
	scenario := Scenario{Name: "dependabot", Seed: 42, Repositories: 2}
	api := newReleaseTestAPI(t, scenario)
	want := compilerDependabotAlerts(scenario.Seed)

	path := "/api/v3" + testDependabotAlertsPath + "?state=auto_dismissed,dismissed,fixed,open&per_page=100"
	var numbers []int
	pages := 0
	for path != "" {
		code, header, body := getDependabot(t, api, path, "")
		if code != http.StatusOK || header.Get("ETag") == "" || header.Get("X-RateLimit-Resource") != "core" {
			t.Fatalf("page %d: %d %v %s", pages+1, code, header, body)
		}
		var page []listedAlert
		if err := json.Unmarshal(body, &page); err != nil || len(page) == 0 || len(page) > 100 {
			t.Fatalf("page %d malformed: %v len %d", pages+1, err, len(page))
		}
		for _, alert := range page {
			terminal := 0
			for _, at := range []*time.Time{alert.FixedAt, alert.DismissedAt, alert.AutoDismissed} {
				if at != nil {
					terminal++
				}
			}
			if (alert.State == "open") != (terminal == 0) || terminal > 1 || alert.Advisory.Severity == "" || alert.SecurityVuln.Severity != alert.Advisory.Severity {
				t.Fatalf("alert %d lifecycle %+v", alert.Number, alert)
			}
			numbers = append(numbers, alert.Number)
		}
		next := nextAlertLink(t, header, "next")
		if (next == "") != (len(page) < 100) {
			t.Fatalf("page %d of %d alerts has next link %q", pages+1, len(page), next)
		}
		if pages > 0 && nextAlertLink(t, header, "prev") == "" {
			t.Fatal("later pages must link back with a prev cursor")
		}
		if parsed, _ := url.Parse(next); next != "" && parsed.Query().Has("page") {
			t.Fatalf("cursor link carries a page number: %s", next)
		}
		path = next
		pages++
	}
	if pages < 2 || len(numbers) != len(want) {
		t.Fatalf("paged %d alerts over %d pages, want %d", len(numbers), pages, len(want))
	}
	if !sort.IsSorted(sort.Reverse(sort.IntSlice(numbers))) || numbers[0] != len(want) {
		t.Fatalf("default order is not newest first: %v", numbers[:5])
	}

	// Step forward from a small first page, then back with the before cursor.
	_, header, _ := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=20", "")
	if prev := nextAlertLink(t, header, "prev"); prev != "" {
		t.Fatalf("first page links back: %s", prev)
	}
	code, header, body := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=10&after="+url.QueryEscape(cursorOf(t, nextAlertLink(t, header, "next"))), "")
	var second []listedAlert
	if err := json.Unmarshal(body, &second); err != nil || code != http.StatusOK || len(second) != 10 || second[0].Number != numbers[20] {
		t.Fatalf("second page: %d %v %+v", code, err, second)
	}
	_, _, body = getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=100&before="+url.QueryEscape(cursorOf(t, nextAlertLink(t, header, "prev"))), "")
	var back []listedAlert
	if err := json.Unmarshal(body, &back); err != nil || len(back) != 20 || back[0].Number != numbers[0] || back[len(back)-1].Number != numbers[19] {
		t.Fatalf("before cursor page: %v %+v", err, back)
	}
	_, _, body = getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=5&before="+url.QueryEscape(cursorOf(t, nextAlertLink(t, header, "prev"))), "")
	if err := json.Unmarshal(body, &back); err != nil || len(back) != 5 || back[0].Number != numbers[15] {
		t.Fatalf("bounded before page must be the five closest alerts: %v %+v", err, back)
	}
}

func cursorOf(t *testing.T, link string) string {
	t.Helper()
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"after", "before"} {
		if value := parsed.Query().Get(name); value != "" {
			return value
		}
	}
	t.Fatalf("no cursor in %q", link)
	return ""
}

func TestDependabotAlertsFiltersSortAndRevalidate(t *testing.T) {
	scenario := Scenario{Name: "dependabot", Seed: 7, Repositories: 2}
	api := newReleaseTestAPI(t, scenario)
	alerts := compilerDependabotAlerts(scenario.Seed)
	count := func(keep func(dependabotAlert) bool) int {
		n := 0
		for _, alert := range alerts {
			if keep(alert) {
				n++
			}
		}
		return n
	}
	fetch := func(query string) []listedAlert {
		t.Helper()
		code, _, body := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=100&"+query, "")
		var rows []listedAlert
		if code != http.StatusOK || json.Unmarshal(body, &rows) != nil {
			t.Fatalf("%s: %d %s", query, code, body)
		}
		return rows
	}
	if open := fetch("state=open"); len(open) != min(100, count(func(a dependabotAlert) bool { return a.state == "open" })) {
		t.Fatalf("open filter returned %d", len(open))
	}
	for _, row := range fetch("severity=critical,high&state=fixed") {
		if row.State != "fixed" || (row.Advisory.Severity != "critical" && row.Advisory.Severity != "high") {
			t.Fatalf("filter leaked %+v", row)
		}
	}
	oldest := fetch("sort=created&direction=asc")
	if oldest[0].Number != 1 || !oldest[0].CreatedAt.Before(oldest[1].CreatedAt.Add(time.Second)) {
		t.Fatalf("ascending order starts at %d", oldest[0].Number)
	}
	updated := fetch("sort=updated")
	for i := 1; i < len(updated); i++ {
		if updated[i].UpdatedAt.After(updated[i-1].UpdatedAt) {
			t.Fatal("updated sort is not descending")
		}
	}
	if len(fetch("sort=epss_percentage")) == 0 {
		t.Fatal("epss sort is empty")
	}
	if rows := fetch(""); len(rows) != 100 {
		t.Fatalf("per_page 100 returned %d", len(rows))
	}
	if code, _, body := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath, ""); code != http.StatusOK || strings.Count(string(body), `"number"`) != alertDefaultPageSize {
		t.Fatalf("default page size is not %d: %d", alertDefaultPageSize, code)
	}

	_, header, _ := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?state=open", "")
	if code, _, body := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?state=open", header.Get("ETag")); code != http.StatusNotModified || len(body) != 0 {
		t.Fatalf("revalidation: %d %s", code, body)
	}

	for _, query := range []string{"state=bogus", "severity=extreme", "per_page=0", "per_page=101", "page=2", "first=5", "sort=name", "direction=up", "after=bogus", "scope=all", "state=", "after=x&before=y"} {
		if code, _, body := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?"+query, ""); code != http.StatusUnprocessableEntity || !strings.Contains(string(body), "Validation Failed") {
			t.Errorf("%s answered %d %s", query, code, body)
		}
	}
	// A cursor minted for one sort order is not valid for another.
	_, header, _ = getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?per_page=1", "")
	cursor := cursorOf(t, nextAlertLink(t, header, "next"))
	if code, _, _ := getDependabot(t, api, "/api/v3"+testDependabotAlertsPath+"?sort=updated&after="+url.QueryEscape(cursor), ""); code != http.StatusUnprocessableEntity {
		t.Fatalf("cross-sort cursor answered %d", code)
	}

	// Scenario repositories have alerts disabled; unknown repositories and aliases are 404, never repository metadata.
	scenarioRepo := scenario.historyRepositoryName(1)
	if code, _, body := getDependabot(t, api, "/api/v3/repos/"+scenarioRepo+"/dependabot/alerts", ""); code != http.StatusForbidden || !strings.Contains(string(body), "disabled") {
		t.Fatalf("scenario repository: %d %s", code, body)
	}
	for _, path := range []string{"/repos/other/unknown/dependabot/alerts", "/repositories/1/dependabot/alerts"} {
		if code, _, _ := getDependabot(t, api, "/api/v3"+path, ""); code != http.StatusNotFound {
			t.Fatalf("%s answered %d", path, code)
		}
	}
	if res := requestRelease(t, api, http.MethodPost, "/api/v3"+testDependabotAlertsPath, ""); res.Code != http.StatusMethodNotAllowed || res.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("POST answered %d", res.Code)
	}
}
