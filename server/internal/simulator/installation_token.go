package simulator

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// POST /app/installations/{id}/access_tokens mints and DELETE
// /installation/token revokes a GitHub App installation token. This is a
// structural fixture, not a fit to mined workflow activity: gh aw logs carry
// no App-token traffic, so there is no distribution to draw from. Token text
// is a reproducible draw (a "ghs_" prefix and 36 base62 characters) from a PCG
// stream keyed by the scenario seed and the mint ordinal, so a fixed seed
// issues the same tokens in the same order. The stream is separate from every
// other simulator draw. Only tokens minted by this API instance are
// revocable: revoking a missing, never-minted, expired or already revoked
// token answers 401 Bad credentials, which consumers treat as cleanup
// complete. A revoked token is refused with 401 on every route through the
// shared revocation set. Expiry is enforced on revocation only. Live tokens
// and revocations live in the API instance, so a restart forgets them.
const (
	installationTokenDocs  = "https://docs.github.com/rest/apps/installations#revoke-an-installation-access-token" //nolint:gosec // documentation URL, not a credential
	installationMintDocs   = "https://docs.github.com/rest/apps/apps#create-an-installation-access-token-for-an-app"
	installationTokenLimit = 1 << 14 // most live tokens one API instance remembers
	installationTokenBody  = 1 << 14 // mint request body bytes accepted
	installationTokenTTL   = time.Hour
	installationTokenChars = 36
	installationTokenAlpha = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

// installationTokens remembers SHA-256 digests of live tokens, never the tokens.
type installationTokens struct {
	mutex  sync.Mutex
	seed   int64
	minted uint64
	live   map[[sha256.Size]byte]time.Time
}

var errInstallationTokensFull = errors.New("installation token capacity exhausted")

// installationTokenText draws the ordinal-th token of a seed.
func installationTokenText(seed int64, ordinal uint64) string {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1a57a11e, ordinal)) // #nosec G115,G404 -- reproducible simulation, not security.
	var text strings.Builder
	text.WriteString("ghs_")
	for range installationTokenChars {
		text.WriteByte(installationTokenAlpha[rng.IntN(len(installationTokenAlpha))])
	}
	return text.String()
}

// mint issues the next token and remembers it until expiry or revocation.
func (t *installationTokens) mint(now time.Time) (string, time.Time, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if len(t.live) >= installationTokenLimit {
		for key, expires := range t.live {
			if !expires.After(now) {
				delete(t.live, key)
			}
		}
		if len(t.live) >= installationTokenLimit {
			return "", time.Time{}, errInstallationTokensFull
		}
	}
	t.minted++
	token := installationTokenText(t.seed, t.minted)
	expires := now.Add(installationTokenTTL)
	if t.live == nil {
		t.live = map[[sha256.Size]byte]time.Time{}
	}
	t.live[sha256.Sum256([]byte(token))] = expires
	return token, expires, nil
}

// take removes token and reports whether it was live at now.
func (t *installationTokens) take(token string, now time.Time) bool {
	key := sha256.Sum256([]byte(token))
	t.mutex.Lock()
	defer t.mutex.Unlock()
	expires, found := t.live[key]
	delete(t.live, key)
	return found && expires.After(now)
}

// installationMintID returns the numeric installation of an exact
// /app/installations/{id}/access_tokens path.
func installationMintID(path string) (int64, bool) {
	rest, ok := strings.CutPrefix(path, "/app/installations/")
	if !ok {
		return 0, false
	}
	id, tail, _ := strings.Cut(rest, "/")
	if tail != "access_tokens" && tail != "access_tokens/" {
		return 0, false
	}
	number, err := strconv.ParseInt(id, 10, 64)
	return number, err == nil && number > 0
}

func isInstallationTokenPath(path string) bool {
	return path == "/installation/token" || path == "/installation/token/"
}

func writeInstallationValidation(writer http.ResponseWriter, docs, field, code string) {
	writeJSONStatus(writer, http.StatusUnprocessableEntity, map[string]any{
		"message": "Validation Failed", "documentation_url": docs, "status": "422",
		"errors": []map[string]string{{"resource": "InstallationToken", "field": field, "code": code}},
	})
}

// serveInstallationTokenMint serves POST /app/installations/{id}/access_tokens.
// The App JWT must be presented as a bearer credential. The optional body may
// narrow permissions and repositories; the simulator echoes requested
// permissions and reports repository_selection but does not model per-repo
// installation grants. Success is 201.
func (t *installationTokens) serveInstallationTokenMint(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": installationMintDocs, "status": "405",
		})
		return
	}
	if authorizationToken(request) == "" {
		writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
			"message": "A JSON web token could not be decoded", "documentation_url": installationMintDocs, "status": "401",
		})
		return
	}
	var payload struct {
		Permissions   map[string]string `json:"permissions"`
		RepositoryIDs []int64           `json:"repository_ids"`
		Repositories  []string          `json:"repositories"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, installationTokenBody))
	if err == nil && len(strings.TrimSpace(string(body))) > 0 {
		err = json.Unmarshal(body, &payload)
	}
	if err != nil {
		writeJSONStatus(writer, http.StatusBadRequest, map[string]any{
			"message": "Problems parsing JSON", "documentation_url": installationMintDocs, "status": "400",
		})
		return
	}
	permissions := map[string]string{"actions": "read", "metadata": "read"}
	if len(payload.Permissions) > 0 {
		permissions = payload.Permissions
		for name, access := range permissions {
			if name == "" || (access != "read" && access != "write" && access != "admin") {
				writeInstallationValidation(writer, installationMintDocs, "permissions", "invalid")
				return
			}
		}
	}
	selection := "all"
	if len(payload.RepositoryIDs) > 0 || len(payload.Repositories) > 0 {
		selection = "selected"
	}
	token, expires, mintErr := t.mint(time.Now())
	if errors.Is(mintErr, errInstallationTokensFull) {
		writeInstallationValidation(writer, installationMintDocs, "token", "custom")
		return
	}
	writeJSONStatus(writer, http.StatusCreated, map[string]any{
		"token": token, "expires_at": expires.UTC().Format(time.RFC3339),
		"permissions": permissions, "repository_selection": selection,
	})
}

// serveInstallationTokenRevocation serves DELETE /installation/token. The
// installation token authenticates itself; success is an empty 204. Other
// methods on the path are explicit errors.
func (a *API) serveInstallationTokenRevocation(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodDelete {
		writer.Header().Set("Allow", http.MethodDelete)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": installationTokenDocs, "status": "405",
		})
		return
	}
	token := authorizationToken(request)
	switch {
	case token == "":
		writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
			"message": "Requires authentication", "documentation_url": installationTokenDocs, "status": "401",
		})
	case !a.tokens.take(token, time.Now()):
		writeBadCredentials(writer)
	default:
		if _, err := a.revoked.revoke(token); err != nil {
			writeInstallationValidation(writer, installationTokenDocs, "token", "custom")
			return
		}
		writer.WriteHeader(http.StatusNoContent)
	}
}
