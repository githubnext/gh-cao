package simulator

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

// Independent GitHub rate-limit resources. GET /rate_limit lists every
// resource a GitHub Enterprise installation token reports, and search and
// GraphQL requests are charged to their own budgets rather than to core,
// each answered with the matching X-RateLimit-Resource header.
//
// Fitted to 96 /rate_limit snapshots (15 resources each) from 47 completed
// Copilot attempts of one public gh-aw upstream, created 2026-12-20T08:00Z to
// 2026-12-21T00:00Z, plus the 17 search response-header rows:
//
//   - Windows: search, code_search, source_import, code_scanning_autofix,
//     dependency_snapshots and dependency_sbom reset every 60 s (observed reset
//     delta p95 60 s); core, graphql and every other resource reset hourly
//     (integration_manifest and similar report 3,599-3,600 s). Limits are the
//     observed enterprise values (core 15,000, graphql 10,000, search 30).
//   - Only core, graphql and search were ever consumed in the sample. GraphQL
//     "used" at the first snapshot of an attempt reflects other jobs sharing
//     the token: n=89 first snapshots from two consecutive windows (47 from
//     2026-12-20T08:00Z-2026-12-21T00:00Z and 42 from 2026-12-21T01:47Z-07:02Z),
//     p5 38, p25 86, p50 148, p75 218, p95 353, min 9, max 562. A log-normal does
//     not fit (KS 0.21 because attempts share windows and values repeat), so a
//     bounded empirical quantile table is interpolated instead. Each GraphQL
//     window draws its baseline from a dedicated PCG stream, and the usage
//     artifact's snapshots draw from the same table so both surfaces agree.
type rateLimitResource struct {
	name   string
	limit  int
	window time.Duration
}

var rateLimitResources = [...]rateLimitResource{
	{"core", 15000, time.Hour}, {"search", 30, time.Minute}, {"graphql", 10000, time.Hour},
	{"integration_manifest", 5000, time.Hour}, {"source_import", 100, time.Minute},
	{"code_scanning_autofix", 10, time.Minute}, {"actions_runner_registration", 20000, time.Hour},
	{"scim", 15000, time.Hour}, {"dependency_snapshots", 100, time.Minute},
	{"dependency_sbom", 200, time.Minute}, {"audit_log", 1750, time.Hour},
	{"audit_log_streaming", 15, time.Hour}, {"code_search", 10, time.Minute},
	{"copilot_usage_records", 1750, time.Hour}, {"enterprise_token_inventory", 1750, time.Hour},
}

// graphqlBaselineQuantiles is the bounded empirical quantile table of GraphQL
// units already used by other consumers of the token when a window opens.
var graphqlBaselineQuantiles = [...]struct{ p, used float64 }{
	{0, 9}, {0.05, 38}, {0.1, 49}, {0.25, 86}, {0.5, 148}, {0.75, 218}, {0.9, 322}, {0.95, 353}, {1, 562},
}

// graphqlBaselineAt interpolates the fitted table at cumulative probability u.
func graphqlBaselineAt(u float64) int {
	table := graphqlBaselineQuantiles
	for i := 1; i < len(table); i++ {
		if u <= table[i].p {
			fraction := (u - table[i-1].p) / (table[i].p - table[i-1].p)
			return int(math.Round(table[i-1].used + fraction*(table[i].used-table[i-1].used)))
		}
	}
	return int(table[len(table)-1].used)
}

// graphqlBaseline is the deterministic GraphQL usage by other consumers in one
// window. Its PCG stream is separate from every other simulator draw.
func graphqlBaseline(seed, window int64) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x9a3f71c5, uint64(window))) // #nosec G115,G404 -- reproducible simulation, not security.
	return graphqlBaselineAt(rng.Float64())
}

// resourceQuota holds the budgets of every non-core resource. Only search and
// GraphQL are charged by simulated routes; the rest report an idle budget.
type resourceQuota struct {
	limiters map[string]*primaryLimiter
}

func newResourceQuota(seed int64, timeScale float64, started time.Time) *resourceQuota {
	quota := &resourceQuota{limiters: make(map[string]*primaryLimiter, len(rateLimitResources))}
	for _, resource := range rateLimitResources {
		if resource.name == "core" {
			continue
		}
		limiter := &primaryLimiter{
			limit: resource.limit, window: resource.window, timeScale: timeScale, started: started, resource: resource.name,
		}
		if resource.name == "graphql" {
			limiter.baseline = func(index int64) int { return graphqlBaseline(seed, index) }
			limiter.used = limiter.baseline(0)
		}
		quota.limiters[resource.name] = limiter
	}
	return quota
}

// chargedResource names the budget GitHub charges one route against.
func chargedResource(request *http.Request) string {
	switch path := request.URL.Path; {
	case path == "/graphql":
		return "graphql"
	case path == "/search" || strings.HasPrefix(path, "/search/"):
		if path == "/search/code" {
			return "code_search"
		}
		return "search"
	}
	return "core"
}

// writeResourceLimit answers a request that exhausted a non-core budget the
// way GitHub does: a 403 for REST, and HTTP 200 with a RATE_LIMITED error for
// GraphQL.
func writeResourceLimit(writer http.ResponseWriter, rate rateHeaders) {
	if rate.resource != "graphql" {
		writePrimaryRateLimit(writer, rate)
		return
	}
	setRateHeaders(writer, rate)
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"data": nil,
		"errors": []map[string]string{{
			"type": "RATE_LIMITED", "message": "API rate limit already exceeded for installation ID 1.",
		}},
	})
}

// rateLimitBody renders GET /rate_limit. core is the installation budget the
// request observed; the legacy "rate" object mirrors it.
func (q *resourceQuota) rateLimitBody(core rateHeaders, now time.Time) map[string]any {
	entry := func(rate rateHeaders) map[string]any {
		return map[string]any{
			"limit": rate.limit, "remaining": rate.remaining, "used": rate.used, "reset": resetUnix(rate.reset),
		}
	}
	resources := make(map[string]any, len(rateLimitResources))
	for _, resource := range rateLimitResources {
		if resource.name == "core" {
			resources["core"] = entry(core)
			continue
		}
		if q == nil {
			continue
		}
		resources[resource.name] = entry(q.limiters[resource.name].peek(now))
	}
	return map[string]any{"resources": resources, "rate": entry(core)}
}
