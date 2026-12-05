package collectnative

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/simulator"
)

func TestSimulatorUASNativeCollection(t *testing.T) {
	asOf := time.Now().UTC().Truncate(time.Second)
	api, err := simulator.NewAPIHandler(simulator.Scenario{
		Name: "minimal-uas", Repositories: 2,
		History: &simulator.History{Days: 3, RunsPerDay: 1, AsOf: asOf.Format(time.RFC3339)},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	downloads := 0
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/zip") {
			downloads++
		}
		if strings.HasSuffix(r.URL.Path, "/logs") {
			t.Error("UAS collection must not need runner logs")
		}
		api.ServeHTTP(w, r)
	}))
	t.Cleanup(host.Close)
	transport, err := simulator.NewLocalTransport(host.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(transport.CloseIdleConnections)
	provider := GitHub{BaseURL: host.URL, HTTP: &http.Client{Transport: transport},
		Tokens: testTokens{}, Quota: testQuota(t), App: "native-test"}
	store := &testEvidenceStore{}
	collector := Collector{Provider: provider, Store: store}
	for _, repository := range []string{"simulator/repo-00001", "simulator/repo-00002"} {
		if err := collector.Collect(t.Context(), repository, 7, asOf.Add(-3*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.published) != 6 || downloads != 6 {
		t.Fatalf("publications=%d ZIP downloads=%d, want one per run (6)", len(store.published), downloads)
	}
	seen := map[string]bool{}
	for _, evidence := range store.published {
		key := fmt.Sprintf("%s/%d/%d", evidence.Identity.Repository, evidence.Identity.RunID, evidence.Identity.Attempt)
		if seen[key] || evidence.Run["cao_unified_session"] == nil ||
			slices.Contains(evidence.Gaps, "missing-session") || slices.Contains(evidence.Gaps, "artifact-identity-mismatch") {
			t.Fatalf("duplicate or unverified UAS: %s gaps=%v", key, evidence.Gaps)
		}
		seen[key] = true
		projection, err := ProjectCanonical(t.Context(), evidence, asOf, Limits{})
		if err != nil {
			t.Fatal(err)
		}
		for _, collection := range []string{"runs", "tools", "domains", "skills"} {
			if len(projection.Collections[collection]) != 1 {
				t.Fatalf("%s: expected one canonical %s row, got %v", key, collection, projection.Collections[collection])
			}
		}
		run := projection.Collections["runs"][0]
		if fmt.Sprint(run["inputTokens"]) != "100" || fmt.Sprint(run["outputTokens"]) != "25" ||
			fmt.Sprint(run["aicTotal"]) != "0.25" {
			t.Fatalf("UAS usage did not populate canonical run: %v", run)
		}
	}
}
