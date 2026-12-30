package simulator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrganizationInstallation(t *testing.T) {
	const lookup = "/orgs/simulator/installation"
	base := Scenario{Name: "organization-installation", Seed: 42, Repositories: 2}
	newAPI := func(scenario Scenario) *API {
		t.Helper()
		api, err := NewAPIHandler(scenario, 1)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	read := func(api *API, method, path, authorization, tag string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("Content-Type") != "application/json" || res.Header().Get("Link") != "" {
			t.Fatalf("%s %s: got %d, want %d with JSON and no pagination; headers=%v body=%s", method, path, res.Code, want, res.Header(), res.Body)
		}
		return res
	}
	const jwt = "Bearer app.jwt.token"

	api := newAPI(base)
	org := read(api, http.MethodGet, lookup, jwt, "", http.StatusOK)
	var installation struct {
		ID        int    `json:"id"`
		AppID     int    `json:"app_id"`
		Selection string `json:"repository_selection"`
		Target    string `json:"target_type"`
		Account   struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"account"`
		TokensURL string `json:"access_tokens_url"`
	}
	if err := json.Unmarshal(org.Body.Bytes(), &installation); err != nil || installation.ID != historyInstallationID ||
		installation.AppID != historyAppID || installation.Selection != "selected" || installation.Target != "Organization" ||
		installation.Account.Login != "simulator" || installation.Account.Type != "Organization" || installation.TokensURL == "" {
		t.Fatalf("unexpected organization installation: %+v (%v)", installation, err)
	}

	// The organization, repository and App listings describe one installation.
	repo := read(api, http.MethodGet, "/repos/simulator/repo-00001/installation", "", "", http.StatusOK)
	listed := read(api, http.MethodGet, "/app/installations", "", "", http.StatusOK)
	var list []json.RawMessage
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("expected one listed installation: %s (%v)", listed.Body, err)
	}
	canonical := func(raw []byte) string {
		t.Helper()
		var value map[string]any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(value)
		return string(out)
	}
	listedBytes, orgBytes, repoBytes := canonical(list[0]), canonical(org.Body.Bytes()), canonical(repo.Body.Bytes())
	if listedBytes != orgBytes || orgBytes != repoBytes {
		t.Fatalf("installation representations differ:\nlist=%s\norg=%s\nrepo=%s", listedBytes, orgBytes, repoBytes)
	}

	tag := org.Header().Get("ETag")
	replay := newAPI(base)
	if again := read(replay, http.MethodGet, "/api/v3"+lookup, jwt, `"stale"`, http.StatusOK); tag == "" || again.Header().Get("ETag") != tag ||
		!bytes.Equal(again.Body.Bytes(), org.Body.Bytes()) {
		t.Fatal("organization installation or ETag changed across restarts")
	}
	if cached := read(replay, http.MethodGet, lookup+"/", jwt, "W/"+tag, http.StatusNotModified); cached.Header().Get("ETag") != tag || cached.Body.Len() != 0 {
		t.Fatal("revalidation must retain the ETag without a body")
	}
	read(api, http.MethodGet, "/orgs/Simulator/installation", jwt, "", http.StatusOK)

	if res := read(api, http.MethodGet, lookup, "", "*", http.StatusUnauthorized); res.Header().Get("ETag") != "" {
		t.Fatal("an unauthenticated lookup must not return an ETag")
	}
	if res := read(api, http.MethodDelete, lookup, jwt, "*", http.StatusMethodNotAllowed); res.Header().Get("Allow") != http.MethodGet {
		t.Fatal("organization installation lookup must be GET-only")
	}
	for _, path := range []string{"/orgs/other/installation", "/orgs/sim-org-0001/installation", "/orgs/simulator/installation/other"} {
		if res := read(api, http.MethodGet, path, jwt, "*", http.StatusNotFound); res.Header().Get("ETag") != "" {
			t.Fatalf("missing lookup %s returned an ETag", path)
		}
	}

	// Withdrawing every repository from the installation keeps the installation.
	withdrawn := base
	withdrawn.RemoveRepositories, withdrawn.Repositories = true, 1
	read(newAPI(withdrawn), http.MethodGet, lookup, jwt, tag, http.StatusNotModified)
}

func TestOrganizationInstallationUsesScenarioMiddleware(t *testing.T) {
	api, err := NewAPIHandler(Scenario{Name: "organization-installation-faults", Repositories: 1,
		API:       []APIWindow{{From: "0s", To: "1m", Mode: "intermittent", FailEvery: 2, FailureRate: 0.00001}},
		RateLimit: &APIRateLimit{Limit: 3, Window: "1m"},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var tag string
	for i, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusNotModified, http.StatusForbidden} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/orgs/simulator/installation", nil)
		req.Header.Set("Authorization", "Bearer app.jwt.token")
		req.Header.Set("If-None-Match", tag)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("lookup %d: got %d, want %d", i+1, res.Code, want)
		}
		if i == 0 {
			tag = res.Header().Get("ETag")
		}
		if want == http.StatusNotModified && (res.Body.Len() != 0 || res.Header().Get("X-RateLimit-Remaining") != "0") {
			t.Fatal("conditional lookup did not retain the shared quota headers")
		}
	}
}
