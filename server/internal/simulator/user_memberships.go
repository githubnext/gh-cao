package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
)

// The authenticated user and the organization and team membership lookups the
// hosted OAuth login performs are structural fixtures, not fits to mined
// workflow activity: gh aw logs carry no accounts or memberships. The rounded
// priors keep the behaviors the consumer branches on reachable: most
// organization memberships are plain members while a small share are owners;
// organizations hold a handful of teams with a heavy upper tail; a user belongs
// to a minority of an organization's teams, and a few of those memberships are
// invitations that are still pending. Account profile numbers come from the
// existing public profile model so GET /user and GET /users/{login} agree.
const (
	authUserAdminP        = 0.12             // P(role=admin) for an organization other than the repository owner
	authUserTwoFactorP    = 0.9              // P(two-factor authentication is enabled)
	authUserProPlanP      = 0.2              // P(paid plan)
	authUserPrivateZeroP  = 0.4              // P(no private repository)
	authUserPrivateMu     = 1.0              // log-normal location of private repositories
	authUserPrivateSig    = 1.0              // log-normal scale of private repositories
	authUserDiskMu        = 9.0              // log-normal location of disk usage in KB
	authUserDiskSig       = 1.8              // log-normal scale of disk usage in KB
	authUserCollabMean    = 1.5              // mean of the geometric collaborator count among non-zero owners
	authUserCollabZeroP   = 0.6              // P(no outside collaborators)
	teamCountMu           = 1.4              // log-normal location of teams per organization
	teamCountSig          = 0.9              // log-normal scale of teams per organization
	teamCountMax          = 200              // cap on teams per organization
	teamMemberP           = 0.3              // P(user belongs to a given team of an organization they belong to)
	teamPendingP          = 0.05             // P(a team membership is still a pending invitation)
	teamMaintainerP       = 0.1              // P(role=maintainer) for team members
	otherOrgMemberP       = 0.5              // P(an arbitrary person belongs to a given organization)
	membershipStreamSalt  = 0x6d656d626572   // "member"
	authUserStreamSalt    = 0x61757468757372 // "authusr"
	teamStreamSalt        = 0x7465616d73     // "teams"
	authUserFreePrivate   = 10000
	authUserSpaceKB       = 976562499
	teamSlugPrefix        = "sim-team-"
	membershipDocsOrg     = "https://docs.github.com/rest/orgs/members#get-an-organization-membership-for-the-authenticated-user"
	membershipDocsTeam    = "https://docs.github.com/rest/teams/members#get-team-membership-for-a-user"
	authenticatedUserDocs = "https://docs.github.com/rest/users/users#get-the-authenticated-user"
)

// authenticatedAccountIndex picks which synthetic person the bearer token
// belongs to. Like /user/orgs it depends only on the scenario seed, so every
// token of one scenario names the same account.
func authenticatedAccountIndex(seed int64) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^authUserStreamSalt, 0x6163636f756e74)) // #nosec G115,G404 -- reproducible simulation, not security.
	return 1 + rng.IntN(accountUserMaxIndex)
}

func authenticatedAccountLogin(seed int64) string {
	return fmt.Sprintf("sim-user-%04d", authenticatedAccountIndex(seed))
}

func writeRequiresAuthentication(writer http.ResponseWriter, docs string) {
	writer.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(writer).Encode(map[string]string{
		"message": "Requires authentication", "documentation_url": docs, "status": strconv.Itoa(http.StatusUnauthorized),
	})
}

func writeMembershipNotFound(writer http.ResponseWriter, docs string) {
	writer.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(writer).Encode(map[string]string{
		"message": "Not Found", "documentation_url": docs, "status": strconv.Itoa(http.StatusNotFound),
	})
}

// readOnlyMembershipRequest answers the shared preamble: GET only and no query.
func readOnlyMembershipRequest(writer http.ResponseWriter, request *http.Request, docs string) bool {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return false
	}
	if strings.TrimSpace(request.Header.Get("Authorization")) == "" {
		writeRequiresAuthentication(writer, docs)
		return false
	}
	if request.URL.RawQuery != "" {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported membership query")
		return false
	}
	return true
}

// authenticatedUserBody is the GitHub private-user shape: the public profile
// plus the owner-only fields.
func (s Scenario) authenticatedUserBody() map[string]any {
	index := authenticatedAccountIndex(s.Seed)
	login := fmt.Sprintf("sim-user-%04d", index)
	id := accountUserIDBase + index
	body := s.accountBody(login, id, false)
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^authUserStreamSalt, uint64(id)^0x6f776e6572)) // #nosec G115,G404 -- reproducible simulation, not security.
	owned := 0
	if rng.Float64() >= authUserPrivateZeroP {
		owned = max(1, int(math.Round(math.Exp(authUserPrivateMu+authUserPrivateSig*rng.NormFloat64()))))
	}
	collaborators := 0
	if owned > 0 && rng.Float64() >= authUserCollabZeroP {
		collaborators = 1 + int(-math.Log(1-rng.Float64())*authUserCollabMean)
	}
	plan, privateRepos := "free", authUserFreePrivate
	if rng.Float64() < authUserProPlanP {
		plan, privateRepos = "pro", authUserFreePrivate-1
	}
	body["user_view_type"] = "private"
	body["private_gists"] = 0
	body["total_private_repos"] = owned
	body["owned_private_repos"] = owned
	body["disk_usage"] = int(math.Round(math.Exp(authUserDiskMu + authUserDiskSig*rng.NormFloat64())))
	body["collaborators"] = collaborators
	body["two_factor_authentication"] = rng.Float64() < authUserTwoFactorP
	body["plan"] = map[string]any{"name": plan, "space": authUserSpaceKB, "collaborators": 0, "private_repos": privateRepos}
	return body
}

// serveAuthenticatedUser serves GET /user: the private profile of the
// synthetic account the token belongs to, with an entity tag and 304
// revalidation. Missing credentials answer 401, other methods 405, and any
// query parameter is rejected rather than ignored.
func (s Scenario) serveAuthenticatedUser(writer http.ResponseWriter, request *http.Request) {
	if !readOnlyMembershipRequest(writer, request, authenticatedUserDocs) {
		return
	}
	body, err := json.Marshal(s.authenticatedUserBody())
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic user")
		return
	}
	writer.Header().Set("Cache-Control", "private, max-age=60, s-maxage=60")
	writeConditionalJSON(writer, request, body)
}

// membershipRand returns an independent draw keyed by the scenario seed and
// stable identities, so one membership never depends on another lookup.
func (s Scenario) membershipRand(salt uint64, a, b, c int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(s.Seed)^membershipStreamSalt^salt, uint64(a)<<40^uint64(b)<<20^uint64(c))) // #nosec G115,G404 -- reproducible simulation, not security.
}

func orgID(org string) int {
	if strings.EqualFold(org, "simulator") {
		return 1
	}
	var index int
	_, _ = fmt.Sscanf(org, "sim-org-%04d", &index)
	return userOrgFirstExtra + index - 1
}

// simpleOrgMembershipBody renders the organization in the membership shape.
func simpleOrgBody(org string) map[string]any {
	index := 0
	if org != "simulator" {
		_, _ = fmt.Sscanf(org, "sim-org-%04d", &index)
	}
	return userOrganizationBody(index)
}

func simpleUserBody(login string, id int) map[string]any {
	base := "https://api.github.com/users/" + login
	return map[string]any{
		"login": login, "id": id, "node_id": fmt.Sprintf("U_%08x", id),
		"avatar_url": fmt.Sprintf("https://avatars.githubusercontent.com/u/%d?v=4", id), "gravatar_id": "",
		"url": base, "html_url": "https://github.com/" + login,
		"followers_url": base + "/followers", "following_url": base + "/following{/other_user}",
		"gists_url": base + "/gists{/gist_id}", "starred_url": base + "/starred{/owner}{/repo}",
		"subscriptions_url": base + "/subscriptions", "organizations_url": base + "/orgs",
		"repos_url": base + "/repos", "events_url": base + "/events{/privacy}",
		"received_events_url": base + "/received_events", "type": "User", "user_view_type": "public", "site_admin": false,
	}
}

// serveOrgMembership serves GET /user/memberships/orgs/{org}: the
// authenticated user's membership in one organization. Listed organizations
// answer an active membership; the repository owner is always administered by
// the user, other organizations by a small share. Organizations the user is
// not listed in answer 404, like GitHub.
func (s Scenario) serveOrgMembership(writer http.ResponseWriter, request *http.Request, org string) {
	if !readOnlyMembershipRequest(writer, request, membershipDocsOrg) {
		return
	}
	owner, known := s.orgIsKnown(org)
	if !known {
		writeMembershipNotFound(writer, membershipDocsOrg)
		return
	}
	canonical := "simulator"
	if !owner {
		canonical = strings.ToLower(org)
	}
	role := "admin"
	if !owner && s.membershipRand(1, orgID(canonical), authenticatedAccountIndex(s.Seed), 0).Float64() >= authUserAdminP {
		role = "member"
	}
	orgURL := "https://api.github.com/orgs/" + canonical
	user := simpleUserBody(authenticatedAccountLogin(s.Seed), accountUserIDBase+authenticatedAccountIndex(s.Seed))
	body, err := json.Marshal(map[string]any{
		"url":              "https://api.github.com/orgs/" + canonical + "/memberships/" + authenticatedAccountLogin(s.Seed),
		"state":            "active",
		"role":             role,
		"organization_url": orgURL,
		"organization":     simpleOrgBody(canonical),
		"user":             user,
	})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic membership")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// teamCount is how many teams an organization has.
func (s Scenario) teamCount(org string) int {
	rng := s.membershipRand(teamStreamSalt, orgID(org), 0, 0)
	return min(max(1, int(math.Round(math.Exp(teamCountMu+teamCountSig*rng.NormFloat64())))), teamCountMax)
}

// serveTeamMembership serves
// GET /orgs/{org}/teams/{team}/memberships/{user}. The organization, team slug
// (sim-team-NNNN, up to the organization's team count) and person must exist and
// the person must belong to the organization; anything else answers 404. The
// authenticated user belongs exactly to the organizations GET /user/orgs lists.
func (s Scenario) serveTeamMembership(writer http.ResponseWriter, request *http.Request, org, team, login string) {
	if !readOnlyMembershipRequest(writer, request, membershipDocsTeam) {
		return
	}
	owner, known := s.orgIsKnown(org)
	var teamIndex int
	if _, err := fmt.Sscanf(team, teamSlugPrefix+"%04d", &teamIndex); err != nil || teamIndex < 1 ||
		team != fmt.Sprintf("%s%04d", teamSlugPrefix, teamIndex) {
		known = false
	}
	canonicalUser, userID, isOrganization, found := s.resolveAccount(login)
	if !known || !found || isOrganization {
		writeMembershipNotFound(writer, membershipDocsTeam)
		return
	}
	canonical := "simulator"
	if !owner {
		canonical = strings.ToLower(org)
	}
	if teamIndex > s.teamCount(canonical) {
		writeMembershipNotFound(writer, membershipDocsTeam)
		return
	}
	personIndex := userID - accountUserIDBase
	if personIndex != authenticatedAccountIndex(s.Seed) &&
		s.membershipRand(2, orgID(canonical), personIndex, 0).Float64() >= otherOrgMemberP {
		writeMembershipNotFound(writer, membershipDocsTeam)
		return
	}
	rng := s.membershipRand(3, orgID(canonical), teamIndex, personIndex)
	if rng.Float64() >= teamMemberP {
		writeMembershipNotFound(writer, membershipDocsTeam)
		return
	}
	state, role := "active", "member"
	if rng.Float64() < teamPendingP {
		state = "pending"
	}
	if rng.Float64() < teamMaintainerP {
		role = "maintainer"
	}
	body, err := json.Marshal(map[string]string{
		"url": "https://api.github.com/organizations/" + strconv.Itoa(orgID(canonical)) + "/team/" + strconv.Itoa(teamIndex) +
			"/memberships/" + canonicalUser,
		"role":  role,
		"state": state,
	})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic team membership")
		return
	}
	writeConditionalJSON(writer, request, body)
}
