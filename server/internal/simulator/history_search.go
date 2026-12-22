package simulator

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// GitHub search returns at most the first 1000 results of any query.
const historySearchMaxResults = 1000

// historySearchTimeRange is one created: or updated: qualifier as a half-open
// interval. A zero bound is open.
type historySearchTimeRange struct {
	from, until time.Time
}

func (r historySearchTimeRange) contains(at time.Time) bool {
	return (r.from.IsZero() || !at.Before(r.from)) && (r.until.IsZero() || at.Before(r.until))
}

// historySearchQuery is the supported subset of the GitHub issue search
// grammar, evaluated against the synthetic safe-output publications.
type historySearchQuery struct {
	repository      string
	issues, pulls   bool
	open, closed    bool
	merged, unmerge bool
	authored        bool
	created         []historySearchTimeRange
	updated         []historySearchTimeRange
	terms           []string
	inTitle         bool
}

// historySearchTime parses a date (whole UTC day) or an RFC 3339 instant. The
// second result is the exclusive end of the same granularity.
func historySearchTime(value string) (time.Time, time.Time, bool) {
	if day, err := time.Parse(time.DateOnly, value); err == nil {
		return day, day.AddDate(0, 0, 1), true
	}
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at.UTC(), at.UTC().Add(time.Second), true
	}
	return time.Time{}, time.Time{}, false
}

// historySearchRange parses the qualifier value forms GitHub documents:
// D, >D, >=D, <D, <=D, D..D and open-ended ranges with *. Instants have
// second granularity and dates cover the whole UTC day.
func historySearchRange(value string) (historySearchTimeRange, bool) {
	var r historySearchTimeRange
	if lower, upper, found := strings.Cut(value, ".."); found {
		if lower != "*" {
			from, _, ok := historySearchTime(lower)
			if !ok {
				return r, false
			}
			r.from = from
		}
		if upper != "*" {
			_, until, ok := historySearchTime(upper)
			if !ok {
				return r, false
			}
			r.until = until
		}
		return r, lower != "*" || upper != "*"
	}
	operator := ""
	for _, candidate := range []string{">=", "<=", ">", "<"} {
		if rest, ok := strings.CutPrefix(value, candidate); ok {
			operator, value = candidate, rest
			break
		}
	}
	from, until, ok := historySearchTime(value)
	if !ok {
		return r, false
	}
	switch operator {
	case ">=":
		r.from = from
	case ">":
		r.from = until
	case "<":
		r.until = from
	case "<=":
		r.until = until
	default:
		r.from, r.until = from, until
	}
	return r, true
}

// historySearchTokens splits q on spaces, keeping quoted phrases together
// (including a qualifier value such as in:"..."). It rejects an open quote.
func historySearchTokens(q string) ([]string, bool) {
	var tokens []string
	var current strings.Builder
	quoted := false
	for _, r := range q {
		switch {
		case r == '"':
			quoted = !quoted
			current.WriteRune(r)
		case r == ' ' && !quoted:
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if quoted {
		return nil, false
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens, true
}

// parseHistorySearchQuery returns a GitHub-shaped validation message when the
// query is malformed or uses a qualifier the simulator does not serve.
func parseHistorySearchQuery(q string) (historySearchQuery, string) {
	query := historySearchQuery{inTitle: true}
	tokens, ok := historySearchTokens(q)
	if !ok {
		return query, "The search is malformed: unbalanced quotes."
	}
	var repositories int
	var scopes []string
	for _, token := range tokens {
		if strings.HasPrefix(token, "-") || strings.HasPrefix(token, "(") || strings.HasPrefix(token, ")") ||
			token == "OR" || token == "AND" || token == "NOT" {
			return query, "Boolean operators and negation are not supported by the synthetic search."
		}
		name, value, qualified := strings.Cut(token, ":")
		if !qualified || strings.HasPrefix(token, `"`) {
			query.terms = append(query.terms, strings.ToLower(strings.Trim(token, `"`)))
			continue
		}
		value = strings.Trim(value, `"`)
		if value == "" {
			return query, "The search qualifier " + name + " needs a value."
		}
		switch name {
		case "repo":
			repositories++
			query.repository = value
		case "is", "state", "type":
			switch strings.ToLower(value) {
			case "issue":
				query.issues = true
			case "pr", "pull-request":
				query.pulls = true
			case "open":
				query.open = true
			case "closed":
				query.closed = true
			case "merged":
				query.merged, query.pulls = true, true
			case "unmerged":
				query.unmerge, query.pulls = true, true
			default:
				return query, "The synthetic search does not support " + name + ":" + value + "."
			}
		case "created", "updated":
			r, valid := historySearchRange(value)
			if !valid {
				return query, "The search qualifier " + name + " has an invalid date or range."
			}
			if name == "created" {
				query.created = append(query.created, r)
			} else {
				query.updated = append(query.updated, r)
			}
		case "in":
			scopes = append(scopes, strings.Split(strings.ToLower(value), ",")...)
		case "author":
			// Synthetic publications carry no modeled author, so no result matches.
			query.authored = true
		default:
			return query, "The synthetic search does not support the " + name + " qualifier."
		}
	}
	if repositories != 1 {
		return query, "The synthetic search needs exactly one repo: qualifier."
	}
	if len(scopes) > 0 {
		query.inTitle = false
		for _, scope := range scopes {
			switch scope {
			case "title":
				query.inTitle = true
			case "body", "comments":
			default:
				return query, "The synthetic search does not support in:" + scope + "."
			}
		}
	}
	return query, ""
}

type historySearchResult struct {
	publication historyPublication
	pull        bool
}

// matches applies every qualifier except the repository. Synthetic objects
// share fixed titles and have no body, labels, author or comments.
func (q historySearchQuery) matches(result historySearchResult) bool {
	if q.authored {
		return false
	}
	// Qualifiers combine with AND, so an issue that is also a pull request
	// cannot exist.
	if q.issues && (q.pulls || result.pull) || q.pulls && !result.pull {
		return false
	}
	closed := result.publication.disposition != nil
	if q.open && !q.closed && closed || q.closed && !q.open && !closed {
		return false
	}
	if q.merged && !closed || q.unmerge && closed {
		return false
	}
	for _, r := range q.created {
		if !r.contains(result.publication.publishedAt) {
			return false
		}
	}
	for _, r := range q.updated {
		if !r.contains(result.publication.updatedAt()) {
			return false
		}
	}
	title := "synthetic issue"
	if result.pull {
		title = "synthetic pull request"
	}
	for _, term := range q.terms {
		if !q.inTitle || !strings.Contains(title, term) {
			return false
		}
	}
	return true
}

func writeHistorySearchInvalid(writer http.ResponseWriter, field, code, message string) {
	writer.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"message": "Validation Failed",
		"errors": []map[string]string{{
			"message": message, "resource": "Search", "field": field, "code": code,
		}},
		"documentation_url": "https://docs.github.com/v3/search/",
		"status":            "422",
	})
}

// historySearchItem is the issue-shaped search result of a publication. Pull
// requests are issues with a pull_request member, as in the real API.
func (s Scenario) historySearchItem(repository string, result historySearchResult) map[string]any {
	publication := result.publication
	category, kind := "issues", "create_issue"
	if result.pull {
		category, kind = "pulls", "create_pull_request"
	}
	source := historySafeOutputObject(s.Seed, repository, category, kind, publication.number, publication.publishedAt, publication.disposition)
	number := strconv.FormatInt(publication.number, 10)
	repositoryURL := "https://api.github.com/repos/" + repository
	item := map[string]any{
		"id": publication.number, "number": publication.number, "title": source["title"], "state": source["state"],
		"locked": false, "html_url": source["html_url"], "url": repositoryURL + "/issues/" + number,
		"repository_url": repositoryURL, "created_at": source["created_at"], "updated_at": source["updated_at"],
		"closed_at": source["closed_at"], "state_reason": nil, "score": 1.0,
	}
	if result.pull {
		item["pull_request"] = map[string]any{
			"url": repositoryURL + "/pulls/" + number, "html_url": source["html_url"],
			"diff_url":  source["html_url"].(string) + ".diff",
			"patch_url": source["html_url"].(string) + ".patch", "merged_at": source["merged_at"],
		}
	} else {
		item["state_reason"] = source["state_reason"]
		if closedBy, ok := source["closed_by"]; ok {
			item["closed_by"] = closedBy
		}
	}
	return item
}

// serveHistorySearchIssues serves GET /search/issues over the historical
// safe-output issues and pull requests of one scenario repository.
func (s Scenario) serveHistorySearchIssues(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	values, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		writeHistorySearchInvalid(writer, "q", "invalid", "The search query is malformed.")
		return
	}
	for key, list := range values {
		if len(list) != 1 {
			writeHistorySearchInvalid(writer, key, "invalid", "Each search parameter may appear once.")
			return
		}
		switch key {
		case "q", "sort", "order", "page", "per_page":
		default:
			writeHistorySearchInvalid(writer, key, "invalid", "The synthetic search does not support the "+key+" parameter.")
			return
		}
	}
	if strings.TrimSpace(values.Get("q")) == "" {
		writeHistorySearchInvalid(writer, "q", "missing", "Search query is required.")
		return
	}
	sortKey, order := values.Get("sort"), values.Get("order")
	if sortKey != "" && sortKey != "created" && sortKey != "updated" {
		writeHistorySearchInvalid(writer, "sort", "invalid", "The synthetic search sorts by created or updated only.")
		return
	}
	if order != "" && order != "asc" && order != "desc" {
		writeHistorySearchInvalid(writer, "order", "invalid", "order must be asc or desc.")
		return
	}
	query, message := parseHistorySearchQuery(values.Get("q"))
	if message != "" {
		writeHistorySearchInvalid(writer, "q", "invalid", message)
		return
	}
	// The page is validated against the page-size ceiling without a total, then
	// limited to the first 1000 results as GitHub does.
	start, end, page, valid := historyPageWithDefault(values, historySearchMaxResults, 30)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "invalid search pagination")
		return
	}
	index, exists := s.repositoryIndex(query.repository)
	if !exists || index == 1 && s.RemoveRepositories {
		writeHistorySearchInvalid(writer, "q", "invalid",
			"The listed users and repositories cannot be searched either because the resources do not exist or you do not have permission to view them.")
		return
	}
	var matched []historySearchResult
	if s.History != nil {
		for _, pull := range []bool{false, true} {
			kind := historySafeOutputKindForCategory("issues")
			if pull {
				kind = historySafeOutputKindForCategory("pulls")
			}
			for publication := range s.historyPublications(request.Context(), index, query.repository, kind, true) {
				if result := (historySearchResult{publication, pull}); query.matches(result) {
					matched = append(matched, result)
				}
			}
		}
	}
	if request.Context().Err() != nil {
		return
	}
	key := func(r historySearchResult) time.Time {
		if sortKey == "updated" {
			return r.publication.updatedAt()
		}
		return r.publication.publishedAt
	}
	// Best match with no text ranks equally, so it falls back to newest first.
	newestFirst := order != "asc"
	slices.SortStableFunc(matched, func(a, b historySearchResult) int {
		ordered := cmp.Or(key(a).Compare(key(b)), cmp.Compare(a.publication.number, b.publication.number))
		if newestFirst {
			return -ordered
		}
		return ordered
	})
	total := len(matched)
	visible := min(total, historySearchMaxResults)
	perPage := 30
	if value := values.Get("per_page"); value != "" {
		perPage, _ = strconv.Atoi(value)
	}
	if (page-1)*perPage >= historySearchMaxResults {
		writeHistorySearchInvalid(writer, "q", "invalid", "Only the first 1000 search results are available")
		return
	}
	start, end = min(start, visible), min(end, visible)
	items := make([]map[string]any, 0, end-start)
	for _, result := range matched[start:end] {
		items = append(items, s.historySearchItem(query.repository, result))
	}
	if end < visible {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(map[string]any{"total_count": total, "incomplete_results": false, "items": items})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic search timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}
