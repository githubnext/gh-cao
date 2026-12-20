package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand/v2"
	"time"
)

// Workflow GitHub API accounting (github_rate_limits.jsonl) in the usage
// artifact, fitted to 30 completed Copilot attempts (319 response-header rows,
// 900 rate-limit snapshot rows) from one public gh-aw upstream, created
// 2026-12-19T05:27Z to 16:58Z. The collector counts the response_headers rows as
// github_api_calls and requires a non-empty file.
//
//   - Attempts run one of a few stereotyped call scripts: a burst of content
//     reads and a permission check at the start, optionally a second permission
//     check 45-90 s later, then a cluster of calls at the end of the session
//     followed by two rate-limit probes, each followed by a snapshot of the 15
//     quota resources. Scripts are drawn from the observed frequencies, which
//     depend strongly on the conclusion (failure investigations search, list
//     jobs and comment): 8 failures and 22 other attempts.
//   - The first core quota "used" is log-normal (median 1,170, sigma 1.37,
//     capped below the limit); calls within a burst add 0-6 (mean 1.3) and
//     calls after a long gap add a log-normal 200 (sigma 1.0) consumed by other
//     jobs sharing the token. Search windows restart each minute.
//   - Rows within a burst follow a log-normal gap (median 0.25 s, sigma 0.9);
//     the second permission check follows a log-normal gap (median 62 s, sigma
//     0.3). Quota windows that rolled over (8 of 270 deltas) are not modeled.
//
// historyGitHubUsageMember is the usage artifact member read by the native
// collector for github_api_calls.
const historyGitHubUsageMember = "github_rate_limits.jsonl"

const (
	githubUsageCoreLimit    = 15000
	githubUsageSearchLimit  = 30
	githubUsageFirstUsedMu  = 7.063
	githubUsageFirstUsedSig = 1.369
	githubUsageBurstMedianS = 0.25
	githubUsageBurstSigma   = 0.9
	githubUsageSecondPermMu = 62.0
	githubUsageSecondPermSg = 0.3
	githubUsageIdleMedian   = 200.0
	githubUsageIdleSigma    = 1.0
	githubUsageGraphQLMu    = 150.0
	githubUsageGraphQLSigma = 1.5
)

const (
	opContent   = "repos.getContent"
	opPermLevel = "repos.getCollaboratorPermissionLevel"
	opRateLimit = "rateLimit.get"
	opSearch    = "search.issuesAndPullRequests"
	opJobs      = "actions.listJobsForWorkflowRun"
	opIssues    = "issues.listForRepo"
	opComment   = "issues.createComment"
	opCreate    = "issues.create"
	opPull      = "pulls.get"
	opRun       = "actions.getWorkflowRun"
	opRuns      = "actions.listWorkflowRuns"
)

// githubUsageScript is one observed call sequence. The head is a start-of-job
// burst, the mid calls follow a pause, and the tail clusters at the end of the
// session before the two rate-limit probes.
type githubUsageScript struct {
	weight           int
	head, mid, tail  []string
	secondPermission bool
}

func repeatOps(op string, n int) []string {
	ops := make([]string, n)
	for i := range ops {
		ops[i] = op
	}
	return ops
}

func concatOps(parts ...[]string) []string {
	var ops []string
	for _, part := range parts {
		ops = append(ops, part...)
	}
	return ops
}

var (
	githubUsageSuccessScripts = []githubUsageScript{
		{weight: 7, head: concatOps(repeatOps(opContent, 2), []string{opPermLevel}), mid: []string{opPermLevel}},
		{weight: 3, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), mid: []string{opPermLevel}},
		{weight: 7, head: concatOps(repeatOps(opContent, 8), []string{opPermLevel})},
		{weight: 4, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), mid: []string{opPermLevel}, tail: []string{opSearch, opComment}},
		{weight: 1, head: []string{opRun, opRuns, opRuns, opRun, opRun, opRuns, opRuns, opJobs, opJobs}, mid: repeatOps(opContent, 10)},
	}
	githubUsageFailureScripts = []githubUsageScript{
		{weight: 1, head: concatOps(repeatOps(opContent, 2), []string{opPermLevel}), mid: []string{opPermLevel}},
		{weight: 1, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), mid: []string{opPermLevel}},
		{weight: 2, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), tail: []string{opJobs, opSearch, opIssues, opIssues, opSearch, opSearch}},
		{weight: 1, head: concatOps(repeatOps(opContent, 2), []string{opPermLevel}), tail: []string{opJobs, opSearch, opIssues, opIssues, opSearch, opSearch}},
		{weight: 1, head: concatOps(repeatOps(opContent, 2), []string{opPermLevel}), mid: []string{opPermLevel}, tail: []string{opJobs, opSearch, opPull, opIssues, opIssues, opSearch, opSearch, opCreate, opSearch}},
		{weight: 1, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), mid: []string{opPermLevel}, tail: []string{opJobs, opSearch, opPull, opIssues, opIssues, opSearch, opCreate, opSearch}},
		{weight: 1, head: concatOps(repeatOps(opContent, 6), []string{opPermLevel}), mid: []string{opPermLevel}, tail: []string{opSearch}},
	}
)

// githubQuotaResources are the rate-limit snapshot resources in report order
// with their observed limits.
var githubQuotaResources = [...]struct {
	name  string
	limit int
}{
	{"core", 15000}, {"search", 30}, {"graphql", 10000}, {"integration_manifest", 5000},
	{"source_import", 100}, {"code_scanning_autofix", 10}, {"actions_runner_registration", 20000},
	{"scim", 15000}, {"dependency_snapshots", 100}, {"dependency_sbom", 200}, {"audit_log", 1750},
	{"audit_log_streaming", 15}, {"code_search", 10}, {"copilot_usage_records", 1750},
	{"enterprise_token_inventory", 1750},
}

type githubUsageRow struct {
	Timestamp        string `json:"timestamp"`
	Source           string `json:"source"`
	Operation        string `json:"operation"`
	CredentialSource string `json:"credentialSource,omitempty"`
	Resource         string `json:"resource"`
	Limit            int    `json:"limit"`
	Remaining        int    `json:"remaining"`
	Used             int    `json:"used"`
	Reset            string `json:"reset"`
}

func chooseGitHubUsageScript(rng *rand.Rand, run HistoricalRun) githubUsageScript {
	scripts := githubUsageSuccessScripts
	if run.Conclusion != nil && *run.Conclusion != "success" {
		scripts = githubUsageFailureScripts
	}
	total := 0
	for _, script := range scripts {
		total += script.weight
	}
	pick := rng.IntN(total)
	for _, script := range scripts {
		if pick < script.weight {
			return script
		}
		pick -= script.weight
	}
	return scripts[len(scripts)-1]
}

// githubUsageEntry is one accounting row with its instant. late rows belong
// to the closing cluster after the long idle gap.
type githubUsageEntry struct {
	at   time.Time
	late bool
	row  githubUsageRow
}

// historyGitHubUsage renders github_rate_limits.jsonl for one attempt from
// the first burst at start and the closing cluster at end.
func historyGitHubUsage(run HistoricalRun, seed int64, start, end time.Time) []byte {
	return encodeGitHubUsage(historyGitHubUsageEntries(run, seed, start, end))
}

func encodeGitHubUsage(entries []githubUsageEntry) []byte {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	for _, entry := range entries {
		_ = encoder.Encode(entry.row) // Fixed row shape cannot fail to encode.
	}
	return out.Bytes()
}

// historyGitHubUsageEntries generates the rows for one attempt. It uses
// its own PRNG stream so no other draw of the attempt changes. The first burst
// is anchored at start and the final probes follow end.
func historyGitHubUsageEntries(run HistoricalRun, seed int64, start, end time.Time) []githubUsageEntry {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x6a91e7c, uint64(run.ID)<<2|uint64(run.Attempt&3))) // #nosec G115,G404 -- reproducible simulation, not security.
	script := chooseGitHubUsageScript(rng, run)
	if end.Before(start) {
		end = start
	}

	coreUsed := min(int(math.Round(math.Exp(githubUsageFirstUsedMu+githubUsageFirstUsedSig*rng.NormFloat64()))), githubUsageCoreLimit-100)
	graphqlUsed := min(int(math.Round(githubUsageGraphQLMu*math.Exp(githubUsageGraphQLSigma*rng.NormFloat64()))), 9000)
	coreReset := start.Add(time.Duration(60+rng.IntN(3540)) * time.Second).UTC()
	searchUsed, searchReset := 0, time.Time{}
	now := start

	var entries []githubUsageEntry
	late := false
	stamp := func(at time.Time) string { return at.UTC().Format("2006-01-02T15:04:05.000Z") }
	emit := func(row githubUsageRow) {
		at, _ := time.Parse("2006-01-02T15:04:05.000Z", row.Timestamp)
		entries = append(entries, githubUsageEntry{at: at, late: late, row: row})
	}
	response := func(op string) {
		row := githubUsageRow{Timestamp: stamp(now), Source: "response_headers", Operation: op, CredentialSource: "unknown", Resource: "core", Limit: githubUsageCoreLimit}
		switch {
		case op == opSearch:
			if searchUsed == 0 || !now.Before(searchReset) {
				searchUsed = 0
				searchReset = now.Add(time.Duration(1+rng.IntN(60)) * time.Second)
			}
			searchUsed = min(searchUsed+1, githubUsageSearchLimit)
			row.Resource, row.Limit, row.Used, row.Reset = "search", githubUsageSearchLimit, searchUsed, searchReset.UTC().Format(time.RFC3339)
		default:
			if op != opRateLimit {
				coreUsed += githubUsageBurstIncrement(rng)
			}
			row.Used, row.Reset = coreUsed, coreReset.Format(time.RFC3339)
		}
		row.Remaining = row.Limit - row.Used
		emit(row)
	}
	pause := func(median, sigma float64) {
		now = now.Add(time.Duration(median * math.Exp(sigma*rng.NormFloat64()) * float64(time.Second)).Round(time.Millisecond))
	}
	burst := func(ops []string) {
		for i, op := range ops {
			if i > 0 {
				pause(githubUsageBurstMedianS, githubUsageBurstSigma)
			}
			response(op)
		}
	}
	idleGap := func() {
		coreUsed += max(1, int(math.Round(githubUsageIdleMedian*math.Exp(githubUsageIdleSigma*rng.NormFloat64()))))
	}

	burst(script.head)
	if len(script.mid) > 0 {
		wait := time.Duration(githubUsageSecondPermMu * math.Exp(githubUsageSecondPermSg*rng.NormFloat64()) * float64(time.Second))
		now = now.Add(max(0, min(wait, end.Sub(now)/2))).Round(time.Millisecond)
		idleGap()
		burst(script.mid)
	}
	late = true
	if end.After(now) {
		now = end
		idleGap()
	}
	burst(script.tail)
	for _, phase := range []string{"report_failed_jobs_before", "report_failed_jobs_after"} {
		pause(githubUsageBurstMedianS, githubUsageBurstSigma)
		response(opRateLimit)
		if phase == "report_failed_jobs_after" && rng.Float64() < 0.13 {
			coreUsed += 1 + rng.IntN(7)
		}
		for _, resource := range githubQuotaResources {
			used := 0
			switch resource.name {
			case "core":
				used = coreUsed
			case "search":
				if now.Before(searchReset) {
					used = searchUsed
				}
			case "graphql":
				used = graphqlUsed
			}
			reset := coreReset
			switch {
			case resource.name == "search" && used > 0:
				reset = searchReset
			case resource.limit <= 30:
				reset = now.Add(time.Duration(1+rng.IntN(60)) * time.Second)
			}
			emit(githubUsageRow{Timestamp: stamp(now), Source: "rate_limit_api", Operation: phase, Resource: resource.name,
				Limit: resource.limit, Remaining: resource.limit - used, Used: used, Reset: reset.UTC().Format(time.RFC3339)})
			now = now.Add(time.Duration(1+rng.IntN(3)) * time.Millisecond)
		}
	}
	return entries
}

// githubUsageIncrements is the fitted number of quota units a call adds
// to the shared token within a burst, weights summing to 100.
var githubUsageIncrements = [...]struct{ units, weight int }{{0, 28}, {1, 40}, {2, 16}, {3, 8}, {4, 5}, {6, 3}}

func githubUsageBurstIncrement(rng *rand.Rand) int {
	pick := rng.IntN(100)
	for _, increment := range githubUsageIncrements {
		if pick < increment.weight {
			return increment.units
		}
		pick -= increment.weight
	}
	return 0
}
