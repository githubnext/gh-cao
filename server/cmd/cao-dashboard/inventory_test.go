package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

func TestReadNativeInventoryValidatesBeforeProvisioning(t *testing.T) {
	document := fmt.Sprintf(`{
		"version":1,"sourceRepository":"octo/ops","sourceSHA":%q,"policySHA":%q,
		"controlRepository":"octo/ops","policyResolution":"available",
		"sources":{
			"campaigns":{"source":"campaigns","rows":[]},
			"repositories":{"source":"repositories","rows":[]},
			"workflows":{"source":"workflows","rows":[]},
			"configuration-policy":{"source":"configuration-policy","rows":[{
				"path":".github/workflows/cao.json",
				"raw":"{\"version\":1,\"control-plane\":{\"campaigns\":{}}}",
				"document":{"version":1,"control-plane":{"campaigns":{}}},
				"diagnostics":[{"severity":"valid","title":"Policy is valid"}]
			}]}
		}
	}`, strings.Repeat("a", 40), strings.Repeat("b", 40))
	sum := sha256.Sum256([]byte(document))
	digest := hex.EncodeToString(sum[:])
	snapshot, err := readNativeInventory(strings.NewReader(document), digest)
	if err != nil || snapshot.Digest != digest {
		t.Fatalf("valid reviewed document: %v", err)
	}
	for _, content := range []string{
		document + " ",
		strings.Replace(document, `"available"`, `"unavailable"`, 1),
		`{"version":1}`,
	} {
		if _, err := readNativeInventory(strings.NewReader(content), digest); err == nil {
			t.Fatal("changed or incomplete inventory was accepted")
		}
	}
	unavailable := strings.Replace(document, `"available"`, `"unavailable"`, 1)
	sum = sha256.Sum256([]byte(unavailable))
	if _, err := readNativeInventory(strings.NewReader(unavailable), hex.EncodeToString(sum[:])); err == nil {
		t.Fatal("unavailable policy evidence was provisioned")
	}
}

func TestReadBoundedInventoryEnforcesCapacity(t *testing.T) {
	limit := collectnative.InventoryMaxBytes
	content, err := readBoundedInventory(strings.NewReader(strings.Repeat("x", limit)))
	if err != nil || len(content) != limit {
		t.Fatalf("input at the limit: len=%d err=%v", len(content), err)
	}
	if _, err := readBoundedInventory(strings.NewReader(strings.Repeat("x", limit+1))); !errors.Is(err, collectnative.ErrCapacity) {
		t.Fatalf("oversized input error = %v, want ErrCapacity", err)
	}
	failure := errors.New("read failed")
	if _, err := readBoundedInventory(iotest.ErrReader(failure)); !errors.Is(err, failure) {
		t.Fatalf("reader error = %v, want %v", err, failure)
	}
}

func TestBuildNativeInventoryRejectsMalformedAndMismatchedDigest(t *testing.T) {
	if _, err := buildNativeInventory([]byte("not json"), strings.Repeat("0", 64)); err == nil ||
		err.Error() != "invalid native inventory document" {
		t.Fatalf("malformed document error = %v", err)
	}
	document := fmt.Sprintf(`{"version":1,"sourceRepository":"octo/ops","sourceSHA":%q,"policySHA":%q,"controlRepository":"octo/ops","policyResolution":"available","sources":{}}`,
		strings.Repeat("a", 40), strings.Repeat("b", 40))
	if _, err := buildNativeInventory([]byte(document), strings.Repeat("0", 64)); err == nil {
		t.Fatal("document with a mismatched digest was accepted")
	}
}

func TestReviewInventoryBuildsCampaignAndBareSnapshots(t *testing.T) {
	const revision = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const packageRevision = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	tests := []struct {
		name     string
		policy   string
		campaign bool
	}{
		{
			name: "campaign",
			policy: `{"version":1,"control-plane":{"scope":{"allowed-repositories":["octo/ops"]},` +
				`"activity":{"repositories":["octo/ops"]},"campaigns":{"dependabot":{"mode":"review",` +
				`"workers":{"update-planner":{"workflow":"dependabot-update-planner"}}}}}}`,
			campaign: true,
		},
		{
			name: "bare",
			policy: `{"version":1,"control-plane":{"scope":{"allowed-repositories":["octo/ops"]},` +
				`"activity":{"repositories":["octo/ops"]},"campaigns":{}}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("ref"); got != revision && got != packageRevision {
					t.Errorf("request revision = %q", got)
				}
				if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
					t.Errorf("request authorization = %q", got)
				}
				switch r.URL.Path {
				case "/repos/octo/ops/contents/.github/workflows/cao.json":
					if r.Header.Get("Accept") != "application/vnd.github.raw+json" {
						t.Errorf("policy accept = %q", r.Header.Get("Accept"))
					}
					_, _ = w.Write([]byte(tt.policy))
				case "/repos/octo/ops/contents/.github/aw/campaigns":
					if !tt.campaign {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					_, _ = fmt.Fprint(w, `[{"name":"dependabot.json","path":".github/aw/campaigns/dependabot.json","type":"file"}]`)
				case "/repos/octo/ops/contents/.github/aw/campaigns/dependabot.json":
					_, _ = fmt.Fprint(w, `{"campaign":"dependabot","files":[]}`)
				case "/repos/octo/ops/contents/.github/aw/packages":
					if !tt.campaign {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					_, _ = fmt.Fprint(w, `[
						{"name":"root.json","path":".github/aw/packages/root.json","type":"file"},
						{"name":"dependabot.json","path":".github/aw/packages/dependabot.json","type":"file"}]`)
				case "/repos/octo/ops/contents/.github/aw/packages/root.json":
					_, _ = fmt.Fprintf(w, `{"package":"octo/gh-cao","resolvedCommit":%q}`, packageRevision)
				case "/repos/octo/ops/contents/.github/aw/packages/dependabot.json":
					_, _ = fmt.Fprintf(w, `{"package":"octo/catalog/dependabot","resolvedCommit":%q}`, packageRevision)
				case "/repos/octo/catalog/contents/dependabot/cao.json":
					_, _ = fmt.Fprint(w, `{"campaign":"dependabot","orchestrator":"dependabot","workers":{"update-planner":"dependabot-update-planner"}}`)
				case "/repos/octo/ops/contents/.github/workflows/dependabot.md",
					"/repos/octo/ops/contents/.github/workflows/dependabot-update-planner.md":
					_, _ = fmt.Fprint(w, "name: reviewed workflow")
				default:
					t.Errorf("unexpected GitHub API request: %s", r.URL)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			api, err := newReviewInventoryAPI(server.URL, "review-test-token")
			if err != nil {
				t.Fatal(err)
			}
			content, digest, err := api.build(t.Context(), "Octo/Ops", revision)
			if err != nil {
				t.Fatal(err)
			}
			snapshot, err := readNativeInventory(strings.NewReader(string(content)), digest)
			if err != nil || snapshot.Digest != digest {
				t.Fatalf("provisioned inventory = %v", err)
			}
			var document map[string]any
			if err := json.Unmarshal(content, &document); err != nil {
				t.Fatal(err)
			}
			sources := document["sources"].(map[string]any)
			campaignRows := sources["campaigns"].(map[string]any)["rows"].([]any)
			workflowRows := sources["workflows"].(map[string]any)["rows"].([]any)
			if tt.campaign {
				if len(campaignRows) != 1 || len(workflowRows) != 2 {
					t.Fatalf("campaign inventory rows = %d campaigns, %d workflows", len(campaignRows), len(workflowRows))
				}
				campaign := campaignRows[0].(map[string]any)
				if campaign["campaign"] != "dependabot" || campaign["campaign-mode"] != "review" {
					t.Fatalf("campaign row = %+v", campaign)
				}
			} else if len(campaignRows) != 0 || len(workflowRows) != 0 {
				t.Fatalf("bare inventory contains campaign rows: %d campaigns, %d workflows", len(campaignRows), len(workflowRows))
			}
		})
	}
}

func TestReviewInventoryRejectsDuplicatePolicyKeysAndManifestMismatch(t *testing.T) {
	if _, err := decodeReviewJSON([]byte(`{"version":1,"version":1}`)); err == nil {
		t.Fatal("duplicate policy key was accepted")
	}
	const revision = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const packageRevision = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/octo/ops/contents/.github/workflows/cao.json":
			_, _ = fmt.Fprint(w, `{"version":1,"control-plane":{"campaigns":{"dependabot":{"workers":{"update-planner":{"workflow":"wrong-worker"}}}}}}`)
		case "/repos/octo/ops/contents/.github/aw/campaigns":
			_, _ = fmt.Fprint(w, `[{"name":"dependabot.json","path":".github/aw/campaigns/dependabot.json","type":"file"}]`)
		case "/repos/octo/ops/contents/.github/aw/campaigns/dependabot.json":
			_, _ = fmt.Fprint(w, `{"campaign":"dependabot","files":[]}`)
		case "/repos/octo/ops/contents/.github/aw/packages":
			_, _ = fmt.Fprint(w, `[
				{"name":"root.json","path":".github/aw/packages/root.json","type":"file"},
				{"name":"dependabot.json","path":".github/aw/packages/dependabot.json","type":"file"}]`)
		case "/repos/octo/ops/contents/.github/aw/packages/root.json":
			_, _ = fmt.Fprintf(w, `{"package":"octo/gh-cao","resolvedCommit":%q}`, packageRevision)
		case "/repos/octo/ops/contents/.github/aw/packages/dependabot.json":
			_, _ = fmt.Fprintf(w, `{"package":"octo/catalog/dependabot","resolvedCommit":%q}`, packageRevision)
		case "/repos/octo/catalog/contents/dependabot/cao.json":
			_, _ = fmt.Fprint(w, `{"campaign":"dependabot","orchestrator":"dependabot","workers":{"update-planner":"dependabot-update-planner"}}`)
		default:
			t.Errorf("unexpected GitHub API request: %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	api, err := newReviewInventoryAPI(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := api.build(t.Context(), "octo/ops", revision); err == nil ||
		!strings.Contains(err.Error(), "policy workers do not match") {
		t.Fatalf("manifest mismatch error = %v", err)
	}
}
