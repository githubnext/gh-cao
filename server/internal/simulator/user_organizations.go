package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
)

// The authenticated user's organization list is a structural fixture, not a fit
// to mined workflow activity: gh aw logs carry no organization memberships. The
// membership count is a rounded prior with two cohorts that mirrors how
// accounts differ in practice: most accounts belong to a handful of
// organizations, while a small share (staff, consultants, bots with broad
// access) belong to a hundred or more and so exercise page-based pagination
// and the native setup loader's 1000-organization guard.
const (
	userOrgHeavyP      = 0.03 // P(account belongs to a very large number of organizations)
	userOrgTypicalMu   = 0.9  // log-normal location of extra organizations, ordinary cohort
	userOrgTypicalSig  = 0.8  // log-normal scale of extra organizations, ordinary cohort
	userOrgHeavyMu     = 4.7  // log-normal location of extra organizations, heavy cohort
	userOrgHeavySig    = 0.35 // log-normal scale of extra organizations, heavy cohort
	userOrgMaxExtra    = 400  // hard cap keeps the list below the setup guard
	userOrgDefaultPage = 30   // GitHub default page size
	userOrgFirstExtra  = 2    // the repository owner "simulator" has ID 1
)

// userOrganizationCount returns how many organizations the synthetic user
// belongs to, always including the repository owner. It uses its own PCG stream
// so enabling the route leaves every other draw unchanged.
func userOrganizationCount(seed int64) int {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x757365726f726773, 0x6f72675f6c697374)) // #nosec G115,G404 -- reproducible simulation, not security.
	mu, sigma := userOrgTypicalMu, userOrgTypicalSig
	if rng.Float64() < userOrgHeavyP {
		mu, sigma = userOrgHeavyMu, userOrgHeavySig
	}
	extra := int(math.Round(math.Exp(mu + sigma*rng.NormFloat64())))
	return 1 + min(extra, userOrgMaxExtra)
}

func userOrganizationLogin(index int) string {
	if index == 0 {
		return "simulator"
	}
	return fmt.Sprintf("sim-org-%04d", index)
}

// userOrganizationBody is the GitHub simple-organization shape returned by
// GET /user/orgs.
func userOrganizationBody(index int) map[string]any {
	login := userOrganizationLogin(index)
	id := 1
	if index > 0 {
		id = userOrgFirstExtra + index - 1
	}
	base := "https://api.github.com/orgs/" + login
	return map[string]any{
		"login": login, "id": id, "node_id": fmt.Sprintf("O_%08x", id),
		"url": base, "repos_url": base + "/repos", "events_url": base + "/events",
		"hooks_url": base + "/hooks", "issues_url": base + "/issues",
		"members_url":        base + "/members{/member}",
		"public_members_url": base + "/public_members{/member}",
		"avatar_url":         fmt.Sprintf("https://avatars.githubusercontent.com/u/%d?v=4", id),
		"description":        nil,
	}
}

// serveUserOrganizations serves GET /user/orgs: the authenticated user's
// organizations with page and per_page (default 30, maximum 100), a next Link
// and an entity tag. Unauthenticated requests answer 401 like GitHub.
func (s Scenario) serveUserOrganizations(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if strings.TrimSpace(request.Header.Get("Authorization")) == "" {
		writer.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(writer).Encode(map[string]string{
			"message":           "Requires authentication",
			"documentation_url": "https://docs.github.com/rest/orgs/orgs#list-organizations-for-the-authenticated-user",
		})
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || !validReleaseListQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported organization list query")
		return
	}
	total := userOrganizationCount(s.Seed)
	start, end, page, valid := historyPageWithDefault(query, total, userOrgDefaultPage)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid organization pagination")
		return
	}
	rows := make([]map[string]any, 0, end-start)
	for index := start; index < end; index++ {
		rows = append(rows, userOrganizationBody(index))
	}
	if end < total {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic organization list")
		return
	}
	writeConditionalJSON(writer, request, body)
}
