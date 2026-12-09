package collectnative

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInventorySourceReadsExactCommitAndRejectsIncompleteEvidence(t *testing.T) {
	revision, tree := strings.Repeat("a", 40), strings.Repeat("b", 40)
	for _, mode := range []string{"valid", "truncated", "wrong-commit", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			reads := 0
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-RateLimit-Limit", "5000")
				w.Header().Set("X-RateLimit-Remaining", "4900")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprint(time.Now().Add(time.Hour).Unix()))
				if r.Header.Get("Authorization") != "Bearer synthetic-installation-token" {
					t.Error("source read bypassed scoped installation authentication")
				}
				switch r.URL.Path {
				case "/repos/octo/ops/git/commits/" + revision:
					sha := revision
					if mode == "wrong-commit" {
						sha = tree
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"sha": sha, "tree": map[string]string{"sha": tree}})
				case "/repos/octo/ops/git/trees/" + tree:
					if r.URL.Query().Get("recursive") != "1" {
						t.Error("non-recursive source listing")
					}
					fileMode := "100644"
					if mode == "symlink" {
						fileMode = "120000"
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"sha": tree, "truncated": mode == "truncated",
						"tree": []map[string]string{{"path": ".github/workflows/cao.json", "type": "blob", "mode": fileMode}}})
				case "/repos/octo/ops/contents/.github/workflows/cao.json":
					reads++
					if r.URL.Query().Get("ref") != revision {
						t.Error("mutable content request")
					}
					_ = json.NewEncoder(w).Encode(map[string]string{"type": "file", "encoding": "base64",
						"content": base64.StdEncoding.EncodeToString([]byte(`{"version":1}`))})
				default:
					t.Errorf("unexpected source endpoint %s", r.URL)
					http.NotFound(w, r)
				}
			}))
			defer api.Close()
			source := InventorySource{Repository: "octo/ops", InstallationID: 7,
				GitHub: GitHub{BaseURL: api.URL, HTTP: api.Client(), Tokens: testTokens{}, Quota: testQuota(t), App: "native-test"}}
			if err := source.ValidateCommit(t.Context(), revision); mode == "truncated" || mode == "wrong-commit" {
				if err == nil {
					t.Fatal("incomplete or different source commit accepted")
				}
				return
			} else if err != nil {
				t.Fatal(err)
			}
			names, err := source.ListFiles(t.Context(), revision, ".github/workflows")
			if err != nil || len(names) != 1 || names[0] != ".github/workflows/cao.json" {
				t.Fatalf("committed file listing: %v, %v", names, err)
			}
			content, err := source.ReadFile(t.Context(), revision, names[0])
			if mode == "symlink" {
				if err == nil || reads != 0 {
					t.Fatal("symlink followed by hosted source")
				}
				return
			}
			if err != nil || string(content) != `{"version":1}` || reads != 1 {
				t.Fatalf("source content: %q, %v, reads=%d", content, err, reads)
			}
			if _, err := source.ReadFile(t.Context(), tree, names[0]); err == nil {
				t.Fatal("read accepted a different commit")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, err := source.ListFiles(ctx, revision, ".github/workflows"); err == nil {
				t.Fatal("cancellation ignored")
			}
		})
	}
}
