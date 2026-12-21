package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"sort"
	"testing"
	"time"
)

func githubUsageRows(t *testing.T, content []byte) []githubUsageRow {
	t.Helper()
	var rows []githubUsageRow
	for line := range bytes.SplitSeq(bytes.TrimSpace(content), []byte("\n")) {
		var row githubUsageRow
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatalf("invalid row %q: %v", line, err)
		}
		rows = append(rows, row)
	}
	return rows
}

func githubUsageRun(id int64, conclusion string) HistoricalRun {
	return HistoricalRun{ID: id, Attempt: 1, Conclusion: &conclusion}
}

func TestHistoryGitHubUsageDeterministicAndShaped(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	end := start.Add(8 * time.Minute)
	run := githubUsageRun(4242, "success")
	first := historyGitHubUsage(run, 17, start, end)
	if !bytes.Equal(first, historyGitHubUsage(run, 17, start, end)) {
		t.Fatal("usage is not reproducible for a fixed seed")
	}
	if bytes.Equal(first, historyGitHubUsage(run, 18, start, end)) {
		t.Fatal("a different seed reproduced the same usage")
	}
	rows := githubUsageRows(t, first)
	var headers, snapshots int
	previous := time.Time{}
	for _, row := range rows {
		at, err := time.Parse(time.RFC3339Nano, row.Timestamp)
		if err != nil || at.Before(previous) || at.Before(start) {
			t.Fatalf("row timestamp %q is not ordered from the attempt start: %v", row.Timestamp, err)
		}
		previous = at
		if row.Remaining+row.Used != row.Limit || row.Used < 0 || row.Remaining < 0 {
			t.Fatalf("inconsistent quota %+v", row)
		}
		if reset, err := time.Parse(time.RFC3339, row.Reset); err != nil || !reset.After(at.Add(-time.Second)) {
			t.Fatalf("reset %q does not follow the call: %v", row.Reset, err)
		}
		switch row.Source {
		case "response_headers":
			headers++
			if row.CredentialSource != "unknown" || row.Operation == "" {
				t.Fatalf("incomplete response row %+v", row)
			}
		case "rate_limit_api":
			snapshots++
		default:
			t.Fatalf("unsupported source %q", row.Source)
		}
	}
	if snapshots != 30 || headers < 6 || headers > 21 || previous.Before(end.Add(-time.Second)) {
		t.Fatalf("headers=%d snapshots=%d last=%s, want the fitted script closing at the session end %s", headers, snapshots, previous, end)
	}
	// The final two response rows are the rate-limit probes that precede each snapshot.
	var probes int
	for _, row := range rows {
		if row.Operation == opRateLimit {
			probes++
		}
	}
	if probes != 2 || rows[len(rows)-16].Operation != opRateLimit {
		t.Fatalf("expected two rate-limit probes, one before each snapshot; got %d", probes)
	}
}

func TestHistoryUsageArchiveCarriesGitHubUsage(t *testing.T) {
	run := HistoricalRun{ID: 9, Attempt: 1, CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Conclusion: new("failure")}
	files, err := historyUsageFiles("simulator/repo-00001", run, 3)
	if err != nil {
		t.Fatal(err)
	}
	rows := githubUsageRows(t, files[historyGitHubUsageMember])
	if len(rows) < 36 {
		t.Fatalf("usage artifact has %d rows", len(rows))
	}
	again, _ := historyUsageFiles("simulator/repo-00001", run, 3)
	if !bytes.Equal(files[historyGitHubUsageMember], again[historyGitHubUsageMember]) {
		t.Fatal("usage artifact member is not reproducible")
	}
}

// The fit comes from 30 attempts: 22 successes with 6/10/11/12/21 response
// rows at 7/3/7/4/1 attempts and 8 failures with 6/10/11/11/15/15/15/18 rows.
func TestHistoryGitHubUsageMatchesFittedDistribution(t *testing.T) {
	const samples = 20000
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	counts := map[string]map[int]int{"success": {}, "failure": {}}
	var firstUsed, graphql []int
	for id := range samples {
		for conclusion := range counts {
			rows := githubUsageRows(t, historyGitHubUsage(githubUsageRun(int64(id+1), conclusion), 17, start, start.Add(6*time.Minute)))
			headers := 0
			for _, row := range rows {
				if row.Source == "response_headers" {
					headers++
				}
			}
			counts[conclusion][headers]++
			if conclusion == "success" {
				firstUsed = append(firstUsed, rows[0].Used)
				for _, row := range rows {
					if row.Resource == "graphql" && row.Operation == "report_failed_jobs_after" {
						graphql = append(graphql, row.Used)
						break
					}
				}
			}
		}
	}
	pooled := map[int]float64{}
	for conclusion, want := range map[string]map[int]float64{
		"success": {6: 7. / 22, 10: 3. / 22, 11: 7. / 22, 12: 4. / 22, 21: 1. / 22},
		"failure": {6: 1. / 8, 10: 1. / 8, 11: 2. / 8, 15: 3. / 8, 18: 1. / 8},
	} {
		weight := map[string]float64{"success": 22. / 30, "failure": 8. / 30}[conclusion]
		for headers, share := range want {
			got := float64(counts[conclusion][headers]) / samples
			if math.Abs(got-share) > 0.015 {
				t.Errorf("%s attempts with %d response rows = %.3f, want %.3f", conclusion, headers, got, share)
			}
			pooled[headers] += weight * got
		}
		if len(counts[conclusion]) != len(want) {
			t.Errorf("%s response-row counts %v include unobserved scripts", conclusion, counts[conclusion])
		}
	}
	keys := make([]int, 0, len(pooled))
	for k := range pooled {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	quantile := func(q float64) int {
		var seen float64
		for _, k := range keys {
			if seen += pooled[k]; seen >= q {
				return k
			}
		}
		return keys[len(keys)-1]
	}
	// Observed pooled p5/p25/p50/p75/p95 are 6/6/11/12/18.
	for q, want := range map[float64]int{0.05: 6, 0.25: 6, 0.5: 11, 0.75: 12, 0.95: 18} {
		if got := quantile(q); got != want {
			t.Errorf("pooled response rows p%.0f = %d, want %d", q*100, got, want)
		}
	}
	slices.Sort(firstUsed)
	if p50 := firstUsed[len(firstUsed)/2]; p50 < 1000 || p50 > 1350 {
		t.Fatalf("first core used p50 = %d, want 1,170 within 15%%", p50)
	}
	// Observed graphql used at the closing snapshot (n=89): p5/p50/p95 38/148/353, max 562.
	slices.Sort(graphql)
	for _, want := range []struct {
		p    float64
		used float64
	}{{0.05, 38}, {0.25, 86}, {0.5, 148}, {0.75, 218}, {0.95, 353}} {
		got := float64(graphql[int(want.p*float64(len(graphql)))])
		if got < want.used*0.85 || got > want.used*1.15 {
			t.Errorf("graphql used p%.0f = %.0f, want %.0f within 15%%", want.p*100, got, want.used)
		}
	}
	if graphql[0] < 9 || graphql[len(graphql)-1] > 562 {
		t.Errorf("graphql used %d..%d escapes the observed support 9..562", graphql[0], graphql[len(graphql)-1])
	}
}

func TestHistoryGitHubUsageFailureScriptsSearchAndSuccessesDoNot(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	var failureSearch, successSearch, failures int
	for id := range 2000 {
		for _, conclusion := range []string{"failure", "success"} {
			searched := bytes.Contains(historyGitHubUsage(githubUsageRun(int64(id+1), conclusion), 5, start, start.Add(5*time.Minute)), []byte(`"operation":"`+opSearch))
			switch {
			case conclusion == "failure" && searched:
				failureSearch++
			case conclusion == "success" && searched:
				successSearch++
			}
		}
		failures++
	}
	// 5 of the 8 observed failures search besides one with a lone search; 4 of 22 successes do.
	if share := float64(failureSearch) / float64(failures); share < 0.6 || share > 0.9 {
		t.Fatalf("failure attempts that search = %.3f, want about 0.75", share)
	}
	if share := float64(successSearch) / float64(failures); share < 0.12 || share > 0.25 {
		t.Fatalf("successful attempts that search = %.3f, want about 0.18", share)
	}
}
