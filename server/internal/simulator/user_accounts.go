package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// GitHub account profiles are a structural fixture, not a fit to mined workflow
// activity: gh aw logs carry no account profiles. The rounded priors mirror how
// public accounts differ in practice: repository, follower and following
// counts are heavy-tailed and positively correlated through one shared
// "activity" latent draw, some accounts own no public repository, and account
// age is log-normal with a floor of GitHub's founding. Organizations hold
// repositories and followers but follow nobody and own no gists.
const (
	accountUserIDBase       = 1_000_000 // person IDs start here so they never collide with organization IDs
	accountUserMaxIndex     = 9999      // sim-user-0001 .. sim-user-9999 exist
	accountUserNoRepoP      = 0.12      // P(person owns no public repository)
	accountUserReposMu      = 2.0       // log-normal location of public repositories
	accountUserReposSig     = 1.1       // log-normal scale of public repositories
	accountUserReposMax     = 2000      // cap on public repositories
	accountUserFollowersMu  = 1.2       // log-normal location of followers
	accountUserFollowersSig = 1.8       // log-normal scale of followers
	accountActivityLoading  = 0.6       // weight of the shared activity latent in followers
	accountUserFollowersMax = 100000    // cap on followers
	accountUserFollowingMu  = 1.5       // log-normal location of followed accounts
	accountUserFollowingSig = 1.1       // log-normal scale of followed accounts
	accountUserGistMean     = 1.2       // mean of the geometric public-gist count
	accountUserGistZeroP    = 0.45      // P(person has no public gist)
	accountAgeMu            = 7.5       // log-normal location of account age in days (median about 1800)
	accountAgeSig           = 0.6       // log-normal scale of account age in days
	accountAgeMaxDays       = 6200      // oldest possible account, about the founding of GitHub
	accountAgeMinDays       = 30        // youngest possible account
	accountIdleMeanDays     = 20        // exponential mean of days since the profile last changed
	accountOrgReposMu       = 2.3       // log-normal location of organization public repositories
	accountOrgReposSig      = 1.0       // log-normal scale of organization public repositories
	accountOrgFollowersMu   = 1.5       // log-normal location of organization followers
	accountOrgFollowersSig  = 1.5       // log-normal scale of organization followers
	accountDefaultReference = "2025-06-01T00:00:00Z"
)

// accountProfile is the numeric part of a synthetic account.
type accountProfile struct {
	publicRepos, publicGists, followers, following int
	createdAt, updatedAt                           time.Time
}

// accountReference is the instant profiles are described at: the history
// as-of time when the scenario has one, otherwise a fixed date, so a profile
// and its entity tag never depend on the wall clock.
func (s Scenario) accountReference() time.Time {
	if s.History != nil {
		if at, err := time.Parse(time.RFC3339, s.History.AsOf); err == nil {
			return at.UTC()
		}
	}
	at, _ := time.Parse(time.RFC3339, accountDefaultReference)
	return at
}

// accountProfileFor draws one account's counts and dates from a dedicated PCG
// stream keyed by the scenario seed and the account's stable id, so enabling
// the route leaves every other draw unchanged.
func (s Scenario) accountProfileFor(id int, organization bool) accountProfile {
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x6163636f756e7473, uint64(id)^0x70726f66696c6573)) // #nosec G115,G404 -- reproducible simulation, not security.
	activity := rng.NormFloat64()
	independent := rng.NormFloat64()
	logNormal := func(mu, sigma, z float64) float64 { return math.Exp(mu + sigma*z) }
	var p accountProfile
	if organization {
		p.publicRepos = max(1, int(math.Round(logNormal(accountOrgReposMu, accountOrgReposSig, activity))))
		p.followers = int(math.Round(logNormal(accountOrgFollowersMu, accountOrgFollowersSig,
			accountActivityLoading*activity+math.Sqrt(1-accountActivityLoading*accountActivityLoading)*independent)))
	} else {
		if rng.Float64() >= accountUserNoRepoP {
			p.publicRepos = max(1, int(math.Round(logNormal(accountUserReposMu, accountUserReposSig, activity))))
		}
		p.followers = int(math.Round(logNormal(accountUserFollowersMu, accountUserFollowersSig,
			accountActivityLoading*activity+math.Sqrt(1-accountActivityLoading*accountActivityLoading)*independent)))
		p.following = int(math.Round(logNormal(accountUserFollowingMu, accountUserFollowingSig, rng.NormFloat64())))
		if rng.Float64() >= accountUserGistZeroP {
			p.publicGists = 1 + int(-math.Log(1-rng.Float64())*accountUserGistMean)
		}
	}
	p.publicRepos = min(p.publicRepos, accountUserReposMax)
	p.followers = min(p.followers, accountUserFollowersMax)
	ageDays := min(max(logNormal(accountAgeMu, accountAgeSig, rng.NormFloat64()), accountAgeMinDays), accountAgeMaxDays)
	idleDays := min(-math.Log(1-rng.Float64())*accountIdleMeanDays, ageDays)
	reference := s.accountReference()
	p.createdAt = reference.Add(-time.Duration(ageDays * 24 * float64(time.Hour))).Truncate(time.Second)
	p.updatedAt = reference.Add(-time.Duration(idleDays * 24 * float64(time.Hour))).Truncate(time.Second)
	return p
}

// resolveAccount maps a login to a synthetic account. Lookup is
// case-insensitive and answers the canonical login, like GitHub. The
// repository owner and the synthetic organization memberships are
// organizations; sim-user-0001 through sim-user-9999 are people.
func (s Scenario) resolveAccount(login string) (canonical string, id int, organization, found bool) {
	lower := strings.ToLower(login)
	if _, known := s.orgIsKnown(lower); known {
		if lower == "simulator" {
			return "simulator", 1, true, true
		}
		var index int
		_, _ = fmt.Sscanf(lower, "sim-org-%04d", &index)
		return lower, userOrgFirstExtra + index - 1, true, true
	}
	var index int
	if _, err := fmt.Sscanf(lower, "sim-user-%04d", &index); err == nil &&
		index >= 1 && index <= accountUserMaxIndex && lower == fmt.Sprintf("sim-user-%04d", index) {
		return lower, accountUserIDBase + index, false, true
	}
	return "", 0, false, false
}

// accountBody is the GitHub public-user shape returned by GET /users/{login}.
func (s Scenario) accountBody(login string, id int, organization bool) map[string]any {
	profile := s.accountProfileFor(id, organization)
	if login == "simulator" && s.Repositories > 0 {
		profile.publicRepos = s.Repositories
	}
	kind, prefix := "User", "U"
	if organization {
		kind, prefix = "Organization", "O"
	}
	base := "https://api.github.com/users/" + login
	body := map[string]any{
		"login": login, "id": id, "node_id": fmt.Sprintf("%s_%08x", prefix, id),
		"avatar_url": fmt.Sprintf("https://avatars.githubusercontent.com/u/%d?v=4", id), "gravatar_id": "",
		"url": base, "html_url": "https://github.com/" + login,
		"followers_url": base + "/followers", "following_url": base + "/following{/other_user}",
		"gists_url": base + "/gists{/gist_id}", "starred_url": base + "/starred{/owner}{/repo}",
		"subscriptions_url": base + "/subscriptions", "organizations_url": base + "/orgs",
		"repos_url": base + "/repos", "events_url": base + "/events{/privacy}",
		"received_events_url": base + "/received_events",
		"type":                kind, "user_view_type": "public", "site_admin": false,
		"name": nil, "company": nil, "blog": "", "location": nil, "email": nil, "hireable": nil,
		"bio": nil, "twitter_username": nil,
		"public_repos": profile.publicRepos, "public_gists": profile.publicGists,
		"followers": profile.followers, "following": profile.following,
		"created_at": profile.createdAt.Format(time.RFC3339), "updated_at": profile.updatedAt.Format(time.RFC3339),
	}
	return body
}

// serveUserAccount serves GET /users/{login}: the public profile of a person or
// organization, with case-insensitive lookup, an entity tag and 304
// revalidation. It needs no authentication, like GitHub. Unknown accounts
// answer 404, other methods 405, and any query parameter is rejected rather
// than ignored.
func (s Scenario) serveUserAccount(writer http.ResponseWriter, request *http.Request, login string) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if request.URL.RawQuery != "" {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported user query")
		return
	}
	canonical, id, organization, found := s.resolveAccount(login)
	if !found {
		writer.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(writer).Encode(map[string]string{
			"message":           "Not Found",
			"documentation_url": "https://docs.github.com/rest/users/users#get-a-user",
			"status":            strconv.Itoa(http.StatusNotFound),
		})
		return
	}
	body, err := json.Marshal(s.accountBody(canonical, id, organization))
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic account")
		return
	}
	writeConditionalJSON(writer, request, body)
}
