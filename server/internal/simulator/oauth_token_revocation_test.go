package simulator

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func requestRevocation(t *testing.T, api *API, method, path, user, secret, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if user != "" || secret != "" {
		req.SetBasicAuth(user, secret)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func TestOAuthTokenRevocationLifecycle(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "oauth-revoke", Seed: 5, Repositories: 1})
	const path = "/applications/Iv1.client/token"
	body := `{"access_token":"gho_sim_access"}`

	before := requestUserOrgs(t, api, http.MethodGet, "/user", "Bearer gho_sim_access", "")
	if before.Code != http.StatusOK {
		t.Fatalf("live token: %d %s", before.Code, before.Body)
	}
	res := requestRevocation(t, api, http.MethodDelete, path, "Iv1.client", "secret", body)
	if res.Code != http.StatusNoContent || res.Body.Len() != 0 || res.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("first revocation: %d %v %q", res.Code, res.Header(), res.Body)
	}
	// Other tokens stay live; the revoked one is refused on every route, in either scheme.
	if other := requestUserOrgs(t, api, http.MethodGet, "/user", "Bearer gho_other", ""); other.Code != http.StatusOK {
		t.Fatalf("unrelated token: %d", other.Code)
	}
	for _, header := range []string{"Bearer gho_sim_access", "token gho_sim_access", "bearer gho_sim_access"} {
		after := requestUserOrgs(t, api, http.MethodGet, "/user", header, "")
		var message map[string]string
		decodeBody(t, after, &message)
		if after.Code != http.StatusUnauthorized || message["message"] != "Bad credentials" {
			t.Fatalf("%q after revocation: %d %v", header, after.Code, message)
		}
	}
	// Revoking twice answers 404, which the consumer treats as already cleaned up.
	if again := requestRevocation(t, api, http.MethodDelete, path+"/", "Iv1.client", "secret", body); again.Code != http.StatusNotFound {
		t.Fatalf("second revocation: %d %s", again.Code, again.Body)
	}
	// State belongs to one API instance.
	fresh := newReleaseTestAPI(t, Scenario{Name: "oauth-revoke", Seed: 5, Repositories: 1})
	if res := requestUserOrgs(t, fresh, http.MethodGet, "/user", "Bearer gho_sim_access", ""); res.Code != http.StatusOK {
		t.Fatalf("fresh instance: %d", res.Code)
	}
}

func TestOAuthTokenRevocationErrors(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "oauth-errors", Seed: 6, Repositories: 1})
	const path = "/applications/client/token"
	for _, tc := range []struct {
		name, method, path, user, secret, body string
		status                                 int
	}{
		{"anonymous", http.MethodDelete, path, "", "", `{"access_token":"t"}`, http.StatusUnauthorized},
		{"empty secret", http.MethodDelete, path, "client", "", `{"access_token":"t"}`, http.StatusUnauthorized},
		{"other client", http.MethodDelete, path, "someone-else", "s", `{"access_token":"t"}`, http.StatusNotFound},
		{"malformed body", http.MethodDelete, path, "client", "s", `{`, http.StatusBadRequest},
		{"missing token", http.MethodDelete, path, "client", "s", `{}`, http.StatusUnprocessableEntity},
		{"empty token", http.MethodDelete, path, "client", "s", `{"access_token":""}`, http.StatusUnprocessableEntity},
		{"check is unsupported", http.MethodPost, path, "client", "s", `{"access_token":"t"}`, http.StatusMethodNotAllowed},
		{"reset is unsupported", http.MethodPatch, path, "client", "s", `{"access_token":"t"}`, http.StatusMethodNotAllowed},
		{"grant route is unsupported", http.MethodDelete, "/applications/client/grant", "client", "s", `{"access_token":"t"}`, http.StatusNotFound},
		{"bare application", http.MethodDelete, "/applications/client", "client", "s", `{"access_token":"t"}`, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := requestRevocation(t, api, tc.method, tc.path, tc.user, tc.secret, tc.body)
			if res.Code != tc.status {
				t.Fatalf("%d, want %d: %s", res.Code, tc.status, res.Body)
			}
			if tc.status == http.StatusMethodNotAllowed && res.Header().Get("Allow") != http.MethodDelete {
				t.Fatalf("Allow: %v", res.Header())
			}
		})
	}
	// None of the rejected requests revoked the token.
	if res := requestUserOrgs(t, api, http.MethodGet, "/user", "Bearer t", ""); res.Code != http.StatusOK {
		t.Fatalf("rejected request revoked the token: %d", res.Code)
	}
}

func TestOAuthTokenRevocationIsNotMeteredAndBounded(t *testing.T) {
	scenario := Scenario{Name: "oauth-quota", Seed: 7, Repositories: 1, RateLimit: &APIRateLimit{Limit: 1, Window: "1h"}}
	api := newReleaseTestAPI(t, scenario)
	for index := range 3 {
		token := `{"access_token":"t` + strconv.Itoa(index) + `"}`
		if res := requestRevocation(t, api, http.MethodDelete, "/applications/c/token", "c", "s", token); res.Code != http.StatusNoContent {
			t.Fatalf("revocation %d: %d", index, res.Code)
		}
	}
	if stats := api.Stats(); stats.Metered != 0 || stats.RateLimited != 0 {
		t.Fatalf("application calls were charged to the installation limit: %+v", stats)
	}

	var tokens revokedTokens
	for index := range oauthRevocationLimit {
		if live, err := tokens.revoke("token-" + strconv.Itoa(index)); !live || err != nil {
			t.Fatalf("token %d: %v %v", index, live, err)
		}
	}
	if _, err := tokens.revoke("overflow"); err == nil {
		t.Fatal("revocation set grew past its bound")
	}
	if live, err := tokens.revoke("token-0"); live || err != nil {
		t.Fatalf("known token after the bound: %v %v", live, err)
	}
}
