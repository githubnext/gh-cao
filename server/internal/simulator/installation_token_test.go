package simulator

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func requestInstallationToken(t *testing.T, api *API, method, path, authorization, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func mintInstallationToken(t *testing.T, api *API, body string) (string, map[string]any) {
	t.Helper()
	res := requestInstallationToken(t, api, http.MethodPost, "/app/installations/7/access_tokens", "Bearer synthetic-app-jwt", body)
	var minted map[string]any
	decodeBody(t, res, &minted)
	if res.Code != http.StatusCreated {
		t.Fatalf("mint: %d %v", res.Code, minted)
	}
	token, _ := minted["token"].(string)
	return token, minted
}

func TestInstallationTokenLifecycle(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "app-token", Seed: 11, Repositories: 1})
	token, minted := mintInstallationToken(t, api, `{"repository_ids":[1],"permissions":{"contents":"read"}}`)
	if !regexp.MustCompile(`^ghs_[0-9A-Za-z]{36}$`).MatchString(token) {
		t.Fatalf("token shape: %q", token)
	}
	if minted["repository_selection"] != "selected" || minted["permissions"].(map[string]any)["contents"] != "read" {
		t.Fatalf("mint body: %v", minted)
	}
	expires, err := time.Parse(time.RFC3339, minted["expires_at"].(string))
	if err != nil || time.Until(expires) < 59*time.Minute || time.Until(expires) > time.Hour {
		t.Fatalf("expires_at %v: %v", minted["expires_at"], err)
	}
	other, _ := mintInstallationToken(t, api, ``)
	if other == token {
		t.Fatal("two mints returned the same token")
	}

	if res := requestInstallationToken(t, api, http.MethodGet, "/user", "Bearer "+token, ""); res.Code != http.StatusOK {
		t.Fatalf("live token: %d", res.Code)
	}
	res := requestInstallationToken(t, api, http.MethodDelete, "/installation/token", "Bearer "+token, "")
	if res.Code != http.StatusNoContent || res.Body.Len() != 0 || res.Header().Get("X-RateLimit-Resource") != "core" {
		t.Fatalf("revocation: %d %v %q", res.Code, res.Header(), res.Body)
	}
	for _, header := range []string{"Bearer " + token, "token " + token} {
		var message map[string]string
		after := requestInstallationToken(t, api, http.MethodGet, "/user", header, "")
		decodeBody(t, after, &message)
		if after.Code != http.StatusUnauthorized || message["message"] != "Bad credentials" {
			t.Fatalf("%q after revocation: %d %v", header, after.Code, message)
		}
	}
	// A repeat revocation is 401, which consumers treat as cleanup complete.
	if again := requestInstallationToken(t, api, http.MethodDelete, "/installation/token/", "Bearer "+token, ""); again.Code != http.StatusUnauthorized {
		t.Fatalf("second revocation: %d", again.Code)
	}
	// The sibling token stays live.
	if res := requestInstallationToken(t, api, http.MethodGet, "/user", "Bearer "+other, ""); res.Code != http.StatusOK {
		t.Fatalf("unrelated token: %d", res.Code)
	}
}

func TestInstallationTokenErrors(t *testing.T) {
	api := newReleaseTestAPI(t, Scenario{Name: "app-token-errors", Seed: 12, Repositories: 1})
	for _, tc := range []struct {
		name, method, path, authorization, body string
		status                                  int
	}{
		{"mint anonymous", http.MethodPost, "/app/installations/7/access_tokens", "", ``, http.StatusUnauthorized},
		{"mint malformed", http.MethodPost, "/app/installations/7/access_tokens", "Bearer jwt", `{`, http.StatusBadRequest},
		{"mint bad permission", http.MethodPost, "/app/installations/7/access_tokens", "Bearer jwt", `{"permissions":{"contents":"owner"}}`, http.StatusUnprocessableEntity},
		{"mint wrong method", http.MethodGet, "/app/installations/7/access_tokens", "Bearer jwt", ``, http.StatusMethodNotAllowed},
		{"revoke anonymous", http.MethodDelete, "/installation/token", "", ``, http.StatusUnauthorized},
		{"revoke never minted", http.MethodDelete, "/installation/token", "Bearer ghs_never", ``, http.StatusUnauthorized},
		{"revoke wrong method", http.MethodPost, "/installation/token", "Bearer ghs_never", ``, http.StatusMethodNotAllowed},
		{"unrelated route stays not found", http.MethodDelete, "/installation/other", "Bearer ghs_never", ``, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := requestInstallationToken(t, api, tc.method, tc.path, tc.authorization, tc.body)
			if res.Code != tc.status {
				t.Fatalf("%d, want %d: %s", res.Code, tc.status, res.Body)
			}
		})
	}
}

func TestInstallationTokensAreReproducibleAndBounded(t *testing.T) {
	draw := func(seed int64) []string {
		api := newReleaseTestAPI(t, Scenario{Name: "app-token-seed", Seed: seed, Repositories: 1})
		tokens := make([]string, 0, 3)
		for range 3 {
			token, _ := mintInstallationToken(t, api, ``)
			tokens = append(tokens, token)
		}
		return tokens
	}
	first, again, other := draw(3), draw(3), draw(4)
	for index := range first {
		if first[index] != again[index] || first[index] == other[index] {
			t.Fatalf("token %d: seed 3 %q / %q, seed 4 %q", index, first[index], again[index], other[index])
		}
	}

	// Base62 draws are uniform: every alphabet character appears across a large sample.
	counts := map[rune]int{}
	for ordinal := range uint64(2000) {
		for _, char := range strings.TrimPrefix(installationTokenText(9, ordinal), "ghs_") {
			counts[char]++
		}
	}
	mean := 2000.0 * installationTokenChars / float64(len(installationTokenAlpha))
	for _, char := range installationTokenAlpha {
		if got := float64(counts[char]); got < mean*0.8 || got > mean*1.2 {
			t.Fatalf("character %q appeared %v times, mean %.0f", char, got, mean)
		}
	}

	var tokens installationTokens
	now := time.Now()
	for index := range installationTokenLimit {
		if _, _, err := tokens.mint(now); err != nil {
			t.Fatalf("mint %d: %v", index, err)
		}
	}
	if _, _, err := tokens.mint(now); err == nil {
		t.Fatal("live token set grew past its bound")
	}
	// Expired tokens are pruned, so the set recovers.
	if _, _, err := tokens.mint(now.Add(2 * time.Hour)); err != nil {
		t.Fatalf("mint after expiry: %v", err)
	}
	expired := installationTokenText(0, 1)
	var empty installationTokens
	empty.seed = 0
	token, _, _ := empty.mint(now)
	if token != expired || empty.take(token, now.Add(2*time.Hour)) {
		t.Fatalf("expired token was revocable: %q", token)
	}
}

func TestInstallationTokenCallsAreNotAppCharged(t *testing.T) {
	scenario := Scenario{Name: "app-token-quota", Seed: 13, Repositories: 1, RateLimit: &APIRateLimit{Limit: 1, Window: "1h"}}
	api := newReleaseTestAPI(t, scenario)
	for index := range 3 {
		res := requestInstallationToken(t, api, http.MethodPost, "/app/installations/"+strconv.Itoa(index+1)+"/access_tokens", "Bearer jwt", ``)
		if res.Code != http.StatusCreated {
			t.Fatalf("mint %d: %d", index, res.Code)
		}
	}
	if stats := api.Stats(); stats.Metered != 0 || stats.RateLimited != 0 {
		t.Fatalf("App-authenticated mints were charged: %+v", stats)
	}
}
