package simulator

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
)

// DELETE /applications/{client_id}/token is the OAuth-app credential cleanup
// the hosted dashboard login performs for access and refresh tokens. It is a
// structural fixture, not a fit to mined workflow activity: gh aw logs carry
// no OAuth traffic, so there is no distribution to draw from and the endpoint
// is deterministic. The simulator has no OAuth client registry or token
// issuer, so every non-empty token is live until it is revoked here, a repeat
// revocation answers 404 like GitHub, and the client secret is required but
// not verified. A revoked token is then refused with 401 Bad credentials on
// every other route. Revocations live in the API instance, so a restart
// forgets them.
const (
	oauthRevocationDocs  = "https://docs.github.com/rest/apps/oauth-applications#delete-an-app-token"
	oauthRevocationLimit = 1 << 16 // most distinct tokens one API instance remembers
	oauthRevocationBody  = 1 << 16 // request body bytes accepted
)

// revokedTokens remembers SHA-256 digests of revoked tokens, never the tokens.
type revokedTokens struct {
	mutex  sync.Mutex
	digest map[[sha256.Size]byte]struct{}
}

var errRevocationFull = errors.New("revocation capacity exhausted")

// revoke records token and reports whether it was still live.
func (r *revokedTokens) revoke(token string) (bool, error) {
	key := sha256.Sum256([]byte(token))
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if _, done := r.digest[key]; done {
		return false, nil
	}
	if len(r.digest) >= oauthRevocationLimit {
		return false, errRevocationFull
	}
	if r.digest == nil {
		r.digest = map[[sha256.Size]byte]struct{}{}
	}
	r.digest[key] = struct{}{}
	return true, nil
}

func (r *revokedTokens) contains(token string) bool {
	key := sha256.Sum256([]byte(token))
	r.mutex.Lock()
	defer r.mutex.Unlock()
	_, done := r.digest[key]
	return done
}

// authorizationToken extracts the credential of a "Bearer" or "token"
// Authorization header; other schemes carry no revocable OAuth token.
func authorizationToken(request *http.Request) string {
	scheme, token, found := strings.Cut(strings.TrimSpace(request.Header.Get("Authorization")), " ")
	if !found || (!strings.EqualFold(scheme, "bearer") && !strings.EqualFold(scheme, "token")) {
		return ""
	}
	return strings.TrimSpace(token)
}

// oauthApplicationTokenClient returns the client ID of an exact
// /applications/{client_id}/token path.
func oauthApplicationTokenClient(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, "/applications/")
	if !ok {
		return "", false
	}
	client, tail, _ := strings.Cut(rest, "/")
	if client == "" || (tail != "token" && tail != "token/") {
		return "", false
	}
	return client, true
}

func writeJSONStatus(writer http.ResponseWriter, status int, body map[string]any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(body)
}

func writeBadCredentials(writer http.ResponseWriter) {
	writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
		"message": "Bad credentials", "documentation_url": "https://docs.github.com/rest", "status": "401",
	})
}

func writeRevocationNotFound(writer http.ResponseWriter) {
	writeJSONStatus(writer, http.StatusNotFound, map[string]any{
		"message": "Not Found", "documentation_url": oauthRevocationDocs, "status": "404",
	})
}

func writeRevocationValidation(writer http.ResponseWriter, field, code string) {
	writeJSONStatus(writer, http.StatusUnprocessableEntity, map[string]any{
		"message": "Validation Failed", "documentation_url": oauthRevocationDocs, "status": "422",
		"errors": []map[string]string{{"resource": "Application", "field": field, "code": code}},
	})
}

// serveOAuthTokenRevocation serves DELETE /applications/{client_id}/token.
// The client authenticates with HTTP Basic credentials naming the same client
// ID as the path and sends the token in an access_token body field.
// Success is an empty 204. Other methods on the path and other
// /applications/ routes are explicit errors.
func (r *revokedTokens) serveOAuthTokenRevocation(writer http.ResponseWriter, request *http.Request, client string) {
	if request.Method != http.MethodDelete {
		writer.Header().Set("Allow", http.MethodDelete)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": oauthRevocationDocs, "status": "405",
		})
		return
	}
	user, secret, hasBasic := request.BasicAuth()
	switch {
	case !hasBasic:
		writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
			"message": "Requires authentication", "documentation_url": oauthRevocationDocs, "status": "401",
		})
		return
	case user == "" || secret == "":
		writeBadCredentials(writer)
		return
	case user != client:
		writeRevocationNotFound(writer)
		return
	}
	var payload struct {
		AccessToken *string `json:"access_token"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, oauthRevocationBody))
	if err := decoder.Decode(&payload); err != nil {
		writeJSONStatus(writer, http.StatusBadRequest, map[string]any{
			"message": "Problems parsing JSON", "documentation_url": oauthRevocationDocs, "status": "400",
		})
		return
	}
	if payload.AccessToken == nil || *payload.AccessToken == "" {
		writeRevocationValidation(writer, "access_token", "missing_field")
		return
	}
	live, err := r.revoke(*payload.AccessToken)
	switch {
	case errors.Is(err, errRevocationFull):
		writeRevocationValidation(writer, "access_token", "custom")
	case !live:
		writeRevocationNotFound(writer)
	default:
		writer.WriteHeader(http.StatusNoContent)
	}
}
