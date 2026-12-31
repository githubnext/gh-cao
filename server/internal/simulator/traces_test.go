package simulator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/githubquota"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
)

func TestSimulatorUASNativeCollection(t *testing.T) {
	asOf := time.Now().UTC().Truncate(time.Second)
	scenario := Scenario{
		Name: "minimal-uas", Repositories: 2, Seed: 1,
		History: &History{Days: 3, RunsPerDay: 1, AsOf: asOf.Format(time.RFC3339)},
	}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	var downloads, logRequests atomic.Int64
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/zip") {
			downloads.Add(1)
		}
		// Per-job logs are a separate request from the attempt's step-log archive.
		if strings.HasSuffix(r.URL.Path, "/logs") && !strings.Contains(r.URL.Path, "/actions/jobs/") {
			logRequests.Add(1)
		}
		api.ServeHTTP(w, r)
	}))
	t.Cleanup(host.Close)
	transport, err := NewLocalTransport(host.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(transport.CloseIdleConnections)
	provider := collectnative.GitHub{BaseURL: host.URL, HTTP: &http.Client{Transport: transport},
		Tokens: simulatorTraceTokens{}, Quota: simulatorTraceQuota(t), App: "native-test"}
	direct, err := NewTraceService(scenario)
	if err != nil {
		t.Fatal(err)
	}
	var expected [][]byte
	var expectedDownloads int64 = 6 // one usage ZIP per run
	for i := range 6 {
		if historySafeOutputKind(scenario.HistoricalRun(i/3, i%3), scenario.Seed) != "" {
			expectedDownloads++
		}
	}
	for _, source := range []struct {
		name      string
		service   collectnative.TraceService
		downloads int64
	}{{"github-rest", provider, expectedDownloads}, {"in-process-simulator", direct, 0}} {
		t.Run(source.name, func(t *testing.T) {
			downloads.Store(0)
			logRequests.Store(0)
			store := &simulatorTraceStore{}
			collector := collectnative.Collector{Provider: provider, Traces: source.service, Store: store}
			for _, repository := range []string{"simulator/repo-00001", "simulator/repo-00002"} {
				if err := collector.Collect(t.Context(), repository, 7, asOf.Add(-3*24*time.Hour)); err != nil {
					t.Fatal(err)
				}
			}
			if len(store.published) != 6 || downloads.Load() != source.downloads {
				t.Fatalf("publications=%d ZIP downloads=%d, want 6/%d", len(store.published), downloads.Load(), source.downloads)
			}
			seen := map[string]bool{}
			var sawShell bool
			var failures int64
			for index, evidence := range store.published {
				key := fmt.Sprintf("%s/%d/%d", evidence.Identity.Repository, evidence.Identity.RunID, evidence.Identity.Attempt)
				if seen[key] || evidence.Run["cao_unified_session"] == nil ||
					slices.Contains(evidence.Gaps, "missing-session") || slices.Contains(evidence.Gaps, "artifact-identity-mismatch") {
					t.Fatalf("duplicate or unverified UAS: %s gaps=%v", key, evidence.Gaps)
				}
				seen[key] = true
				content, _, err := evidence.Bytes()
				if err != nil {
					t.Fatal(err)
				}
				if source.name == "github-rest" {
					expected = append(expected, content)
				} else if !bytes.Equal(content, expected[index]) {
					t.Fatal("simulator and GitHub trace adapters produced different retained evidence")
				}
				projection, err := collectnative.ProjectCanonical(t.Context(), evidence, asOf, collectnative.Limits{})
				if err != nil {
					t.Fatal(err)
				}
				ordinal := int(evidence.Identity.RunID - 1)
				conclusion := scenario.HistoricalRun(ordinal/3, ordinal%3).Conclusion
				wantJobLog := conclusion != nil && (*conclusion == "success" || *conclusion == "failure")
				if hasGap := slices.Contains(evidence.Gaps, "job-log-unavailable"); hasGap != !wantJobLog ||
					slices.Contains(evidence.Gaps, "invalid-job-log") || slices.Contains(evidence.Gaps, "unsupported-job-log") {
					t.Fatalf("unexpected job log coverage: want log=%v gaps=%v", wantJobLog, evidence.Gaps)
				}
				if conclusion == nil {
					runs := projection.Collections["runs"]
					if len(runs) != 1 || runs[0]["aicTotal"] != nil || runs[0]["inputTokens"] != nil {
						t.Fatalf("missing usage was not preserved: %v", runs)
					}
					continue
				}
				annotations, _ := evidence.Run["actions_annotations"].([]any)
				if *conclusion == "failure" {
					failures++
					audit, _ := evidence.Run["audit"].(map[string]any)
					diagnostics, _ := audit["errors"].([]any)
					if slices.Contains(evidence.Gaps, "workflow-step-logs-unavailable") || len(diagnostics) != 1 {
						t.Fatalf("expected separate step validation: gaps=%v diagnostics=%v", evidence.Gaps, diagnostics)
					}
					diagnostic, _ := diagnostics[0].(map[string]any)
					if diagnostic["type"] != "step_failure" || diagnostic["message"] != "Actions step reported an error" {
						t.Fatalf("step annotation did not become a safe diagnostic: %v", diagnostic)
					}
					var annotation map[string]any
					if len(annotations) == 1 {
						annotation, _ = annotations[0].(map[string]any)
					}
					if annotation["code"] != "actions_error" || fmt.Sprint(annotation["job_id"]) != strconv.FormatInt(evidence.Identity.RunID, 10) ||
						fmt.Sprint(annotation["line"]) != "3" || strings.Contains(string(content), "Synthetic agent execution failed.") {
						t.Fatalf("expected the job error location without runner stdout: %v", annotations)
					}
				} else if len(annotations) != 0 {
					t.Fatalf("unexpected job annotations: %v", annotations)
				}
				// A failed attempt that never started its agent has no tool,
				// firewall or token evidence.
				_, neverStarted := historyStartupFailure(scenario.HistoricalRun(ordinal/3, ordinal%3), scenario.Seed)
				if neverStarted {
					if len(projection.Collections["runs"]) != 1 || len(projection.Collections["tools"]) != 0 || len(projection.Collections["skills"]) != 0 {
						t.Fatalf("%s: start-up failure carries tool or skill observations: %v", key, projection.Collections)
					}
					continue
				}
				wantSkills := len(historySessionSkills(scenario.HistoricalRun(ordinal/3, ordinal%3), scenario.Seed))
				for _, collection := range []string{"runs", "skills"} {
					want := 1
					if collection == "skills" {
						want = wantSkills
					}
					if len(projection.Collections[collection]) != want {
						t.Fatalf("%s: expected %d canonical %s rows, got %v", key, want, collection, projection.Collections[collection])
					}
					if len(projection.Collections["tools"]) == 0 || len(projection.Collections["domains"]) == 0 {
						t.Fatal("UAS tool and firewall observations missing from canonical projection")
					}
				}
				for _, tool := range projection.Collections["tools"] {
					if tool["type"] == "tool.execution_start" && tool["toolName"] == "bash" {
						if tool["toolType"] != "bash" || *conclusion != "success" {
							t.Fatal("synthetic shell start was not classified as bash on a successful run")
						}
						sawShell = true
					}
				}
				run := projection.Collections["runs"][0]
				if calls, err := strconv.ParseFloat(fmt.Sprint(run["githubApiCalls"]), 64); err != nil || calls < 6 || calls > 21 ||
					slices.Contains(evidence.Gaps, "invalid-github-api-usage") {
					t.Fatalf("workflow GitHub API accounting was not acquired: calls=%v gaps=%v", run["githubApiCalls"], evidence.Gaps)
				}
				wantEngine := historyEngine(evidence.Identity.Repository)
				if run["engine"] != wantEngine.name || run["engineId"] != wantEngine.id || run["modelId"] != wantEngine.model ||
					run["requestedModel"] != wantEngine.model || run["event"] != "schedule" {
					t.Fatalf("synthetic metadata did not populate canonical run: %v", run)
				}
				for _, key := range []string{"inputTokens", "outputTokens", "aicTotal"} {
					if n, err := strconv.ParseFloat(fmt.Sprint(run[key]), 64); err != nil || n <= 0 {
						t.Fatalf("UAS usage did not populate %s: %v", key, run[key])
					}
				}
			}
			if !sawShell {
				t.Fatal("no shell starts in the canonical tool collection")
			}
			if got := logRequests.Load(); failures == 0 || got != failures {
				t.Fatalf("step log requests = %d, want one per failed run (%d)", got, failures)
			}
		})
	}
}

type simulatorTraceTokens struct{}

func (simulatorTraceTokens) InstallationToken(context.Context, int64) (string, error) {
	return "synthetic-installation-token", nil
}

type simulatorTraceStore struct{ published []collectnative.Evidence }

func (*simulatorTraceStore) Claim(_ context.Context, identity collectnative.Identity, _ time.Duration) (collectnative.Claim, error) {
	return collectnative.Claim{Identity: identity, Token: "test", Epoch: 1, Generation: 1}, nil
}
func (s *simulatorTraceStore) Publish(_ context.Context, claim collectnative.Claim, evidence collectnative.Evidence) error {
	if claim.Identity != evidence.Identity {
		return collectnative.ErrIdentity
	}
	s.published = append(s.published, evidence)
	return nil
}
func (*simulatorTraceStore) Release(context.Context, collectnative.Claim) error { return nil }

func simulatorTraceQuota(t *testing.T) *githubquota.Service {
	t.Helper()
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	quota, err := githubquota.New(store, githubquota.Options{SafetyReserve: 10})
	if err != nil {
		t.Fatal(err)
	}
	if err := quota.Observe(t.Context(), githubquota.BucketID{App: "native-test", Installation: 7, Resource: "core"},
		githubquota.Observation{Limit: 5000, Remaining: 4999, ResetAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	return quota
}

func TestSimulatorTraceServiceScopeAndCancellation(t *testing.T) {
	service, err := NewTraceService(Scenario{Name: "scope", Repositories: 2,
		History: &History{Days: 1, RunsPerDay: 1, AsOf: "2026-10-01T12:00:00Z"}})
	if err != nil {
		t.Fatal(err)
	}
	reference := collectnative.TraceReference{Identity: collectnative.Identity{
		Repository: "simulator/repo-00001", InstallationID: 7, RunID: 1, Attempt: 1}, Key: "1", Source: "usage"}
	for _, field := range []string{"repository", "run", "attempt", "key"} {
		t.Run(field, func(t *testing.T) {
			invalid := reference
			switch field {
			case "repository":
				invalid.Repository = "simulator/repo-00002"
			case "run":
				invalid.RunID = 2
			case "attempt":
				invalid.Attempt = 2
			case "key":
				invalid.Key = "2"
			}
			if _, err := service.DownloadTrace(t.Context(), invalid); !errors.Is(err, collectnative.ErrIdentity) {
				t.Fatalf("out-of-scope trace download: %v", err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := service.DiscoverTraces(ctx, collectnative.Run{Identity: reference.Identity},
		func(collectnative.TraceReference) error { t.Fatal("canceled discovery delivered a trace"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal("discovery lost cancellation")
	}
	if _, err := service.DownloadTrace(ctx, reference); !errors.Is(err, context.Canceled) {
		t.Fatal("download lost cancellation")
	}
	if _, err := NewTraceService(Scenario{Name: "no-history", Repositories: 1}); !errors.Is(err, collectnative.ErrUnsupported) {
		t.Fatal("missing synthetic history must be explicitly unsupported")
	}
}
