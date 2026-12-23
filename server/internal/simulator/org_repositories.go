package simulator

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// The organization repository list is a structural fixture, not a fit to mined
// workflow activity: gh aw logs carry no repository creation dates. Creation
// times are a rounded prior. A Poisson arrival process conditioned on its
// count is distributed as uniform order statistics, so the n-th repository is
// drawn uniformly inside its own 1/N slice of the creation window: stratified
// uniform order statistics that stay monotone with the repository index and
// cost O(1) per row, so listing page 1 of 100000 repositories does not scan the
// fleet.
const (
	orgRepoWindowStart   = 1000 * 24 * time.Hour // oldest repository age before the history clock
	orgRepoWindowEnd     = 60 * 24 * time.Hour   // newest repository age before the history clock
	orgRepoDefaultPage   = 30                    // GitHub default page size
	orgRepoDocumentation = "https://docs.github.com/rest/repos/repos#list-organization-repositories"
)

func orgRepoAsOf(s Scenario) time.Time {
	asOf := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if s.History != nil {
		if parsed, err := time.Parse(time.RFC3339, s.History.AsOf); err == nil {
			asOf = parsed
		}
	}
	return asOf
}

// orgRepositoryCreatedAt returns the creation time of the one-based repository
// index. It uses its own PCG stream so enabling the route leaves every other
// draw unchanged.
func (s Scenario) orgRepositoryCreatedAt(index int) time.Time {
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x6f7267726570736f, uint64(index)^0x637265617465645f)) // #nosec G115,G404 -- reproducible simulation, not security.
	window := orgRepoWindowStart - orgRepoWindowEnd
	slice := window / time.Duration(max(s.Repositories, 1))
	offset := time.Duration(index-1)*slice + time.Duration(rng.Float64()*float64(slice))
	return orgRepoAsOf(s).Add(-orgRepoWindowStart + offset).Truncate(time.Second)
}

func (s Scenario) orgRepositoryBody(index int) map[string]any {
	name := s.historyRepositoryName(index)
	short := strings.TrimPrefix(name, "simulator/")
	created := s.orgRepositoryCreatedAt(index)
	pushed := orgRepoAsOf(s)
	api := "https://api.github.com/repos/" + name
	return map[string]any{
		"id": index, "node_id": fmt.Sprintf("R_%08x", index), "name": short, "full_name": name,
		"private": false, "visibility": "public", "fork": false, "archived": index == 1 && s.ArchiveRepositories && !s.UnarchiveRepositories,
		"disabled": false, "default_branch": historyDefaultBranch, "description": nil,
		"owner": map[string]any{
			"login": "simulator", "id": 1, "node_id": fmt.Sprintf("O_%08x", 1), "type": "Organization",
			"site_admin": false, "url": "https://api.github.com/users/simulator",
			"avatar_url": "https://avatars.githubusercontent.com/u/1?v=4",
		},
		"html_url": "https://github.com/" + name, "url": api,
		"created_at": created.Format(time.RFC3339), "updated_at": pushed.Format(time.RFC3339),
		"pushed_at": pushed.Format(time.RFC3339),
	}
}

// orgIsKnown reports whether the organization exists: the repository owner
// plus the synthetic memberships served by GET /user/orgs.
func (s Scenario) orgIsKnown(org string) (owner, known bool) {
	if strings.EqualFold(org, "simulator") {
		return true, true
	}
	var index int
	if _, err := fmt.Sscanf(org, "sim-org-%04d", &index); err != nil || index < 1 || userOrganizationLogin(index) != org {
		return false, false
	}
	return false, index < userOrganizationCount(s.Seed)
}

// serveOrgRepositories serves GET /orgs/{org}/repos for the synthetic owner:
// type (all, public, private, forks, sources, member), sort (created, updated,
// pushed, full_name), direction, page and per_page (default 30, maximum 100), a
// next Link and an entity tag. Unknown organizations answer 404 and unsupported
// parameters are rejected rather than ignored. Memberships other than the
// owner exist but hold no repositories.
func (s Scenario) serveOrgRepositories(writer http.ResponseWriter, request *http.Request, org string) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	owner, known := s.orgIsKnown(org)
	if !known {
		writeNotFound(writer)
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid organization repository query")
		return
	}
	pageQuery := url.Values{}
	for key, values := range query {
		if len(values) != 1 {
			writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid organization repository query")
			return
		}
		switch key {
		case "page", "per_page":
			pageQuery.Set(key, values[0])
		case "type", "sort", "direction":
		default:
			writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported organization repository query")
			return
		}
	}
	kind, sortKey, direction := query.Get("type"), query.Get("sort"), query.Get("direction")
	if kind == "" {
		kind = "all"
	}
	if sortKey == "" {
		sortKey = "created"
	}
	if direction == "" {
		direction = "desc"
		if sortKey == "full_name" {
			direction = "asc"
		}
	}
	for _, check := range []struct {
		name, value string
		allowed     []string
	}{
		{"type", kind, []string{"all", "public", "private", "forks", "sources", "member"}},
		{"sort", sortKey, []string{"created", "updated", "pushed", "full_name"}},
		{"direction", direction, []string{"asc", "desc"}},
	} {
		if !slices.Contains(check.allowed, check.value) {
			writer.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"message": "Validation Failed", "documentation_url": orgRepoDocumentation,
				"errors": []map[string]string{{"resource": "Repository", "field": check.name, "code": "invalid"}},
			})
			return
		}
	}
	// Every synthetic repository is a public source repository, so private and
	// forks filters select nothing. Only the owner holds repositories.
	first, last := s.firstListedRepository(), s.Repositories
	total := last - first + 1
	if !owner || kind == "private" || kind == "forks" || total < 0 {
		total = 0
	}
	start, end, page, ok := historyPageWithDefault(pageQuery, total, orgRepoDefaultPage)
	if !ok {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid organization repository pagination")
		return
	}
	// Creation, update and push order all follow the repository index; a
	// descending order and a full_name ascending order are the two directions.
	// The zero-padded names sort like indices, as full_name order does.
	descending := direction == "desc"
	rows := make([]map[string]any, 0, end-start)
	for position := start; position < end; position++ {
		index := first + position
		if descending {
			index = last - position
		}
		rows = append(rows, s.orgRepositoryBody(index))
	}
	if end < total {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic organization repository list")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// firstListedRepository is the lowest repository index that still exists. A
// deleted repository disappears from the listing, unlike an installation
// removal, which keeps the repository.
func (s Scenario) firstListedRepository() int {
	if s.DeleteRepositories {
		return 2
	}
	return 1
}
