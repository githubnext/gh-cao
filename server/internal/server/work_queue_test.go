package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/workqueue"
)

func TestWorkQueueInvalidSelectionDoesNotDefaultToControl(t *testing.T) {
	app := &App{workQueue: &workqueue.Resolver{
		ControlRepository: "owner/control",
		InstallationFor: func(_ context.Context, repo string) (int64, error) {
			t.Fatalf("unexpected lookup for %q", repo)
			return 0, nil
		},
	}}
	for _, query := range []string{"repository=", "repository=%zz", "repository=owner/a&repository=owner/b"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/work-queue?"+query, nil)
		recorder := httptest.NewRecorder()
		app.workQueueSnapshot(recorder, req)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, recorder.Code)
		}
	}
}

func TestWorkQueueOtherRepositoryRequiresExactReadAccess(t *testing.T) {
	for _, tt := range []struct {
		name, metadata string
		status         int
	}{
		{"reader", `{"full_name":"Owner/Target","permissions":{"pull":true}}`, http.StatusServiceUnavailable},
		{"wrong repository", `{"full_name":"owner/other","permissions":{"pull":true}}`, http.StatusForbidden},
		{"no read grant", `{"full_name":"owner/target","permissions":{"pull":false}}`, http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/repos/owner/target" || r.Header.Get("Authorization") != "Bearer test-user-token" {
					t.Errorf("unexpected GitHub access check: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = fmt.Fprint(w, tt.metadata)
			}))
			defer remote.Close()
			lookups := 0
			app := &App{
				oauth: &githubOAuth{config: GitHubOAuthConfig{UserURL: remote.URL + "/user"}, client: remote.Client()},
				workQueue: &workqueue.Resolver{ControlRepository: "owner/control", InstallationFor: func(_ context.Context, repo string) (int64, error) {
					lookups++
					if repo != "owner/target" {
						t.Errorf("unexpected enrollment lookup: %q", repo)
					}
					return 0, nil
				}},
			}
			ctx := context.WithValue(t.Context(), oauthSessionContextKey{}, oauthSession{AccessToken: "test-user-token"})
			request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/work-queue?repository=owner%2Ftarget", nil)
			response := httptest.NewRecorder()
			app.workQueueSnapshot(response, request)
			if response.Code != tt.status || (lookups == 1) != (tt.status == http.StatusServiceUnavailable) {
				t.Fatalf("status = %d, enrollment lookups = %d; expected status %d and lookup only with confirmed read access", response.Code, lookups, tt.status)
			}
		})
	}
}
