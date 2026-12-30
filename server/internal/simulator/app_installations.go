package simulator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// appInstallationsDocs documents GET /app/installations.
const appInstallationsDocs = "https://docs.github.com/rest/apps/apps#list-installations-for-the-authenticated-app"

// appInstallationsPageSize is GitHub's default page size for this listing.
const appInstallationsPageSize = 30

// serveAppInstallations serves GET /app/installations, which an App lists with
// its JWT. The synthetic App has exactly one installation, the one that
// GET /orgs/{org}/installation and GET /repos/{owner}/{repo}/installation
// return. page and per_page window that single-row list like GitHub's offset
// pagination (default 30, at most 100): a page past the end is an empty array,
// not a repeat of the installation, and pages after the first carry first and
// prev links. since keeps installations updated at or after the given ISO 8601
// time, and a malformed value is a 422. outdated selects installations whose
// permissions lag the App; the fixture's are current, so any non-empty value
// selects none. The entity tag covers the selected page body and supports
// conditional reads, other methods answer 405, and bad pagination answers 400.
// This is a structural fixture, not a fit to mined activity, so nothing is
// drawn.
func (s Scenario) serveAppInstallations(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": appInstallationsDocs, "status": "405",
		})
		return
	}
	query := request.URL.Query()
	installation := s.installationBody()
	total := 1
	if value := query.Get("since"); value != "" {
		since, err := time.Parse(time.RFC3339, value)
		if err != nil {
			writeJSONStatus(writer, http.StatusUnprocessableEntity, map[string]any{
				"message": "Validation Failed", "documentation_url": appInstallationsDocs, "status": "422",
				"errors": []map[string]string{{"resource": "Installation", "field": "since", "code": "invalid"}},
			})
			return
		}
		updated, _ := time.Parse(time.RFC3339, installation["updated_at"].(string))
		if updated.Before(since) {
			total = 0
		}
	}
	if query.Get("outdated") != "" {
		total = 0
	}
	start, end, page, valid := historyPageWithDefault(query, total, appInstallationsPageSize)
	if !valid {
		writeJSONStatus(writer, http.StatusBadRequest, map[string]any{
			"message": "Invalid pagination", "documentation_url": appInstallationsDocs, "status": "400",
		})
		return
	}
	size := appInstallationsPageSize
	if value := query.Get("per_page"); value != "" {
		size, _ = strconv.Atoi(value)
	}
	rows := make([]any, 0, end-start)
	if end > start {
		rows = append(rows, installation)
	}
	if page > 1 {
		appInstallationsLinks(writer, request, page, size)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic installation")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// appInstallationsLinks writes the first and prev relations of a page after
// the first, preserving every other query parameter and any API path prefix.
func appInstallationsLinks(writer http.ResponseWriter, request *http.Request, page, size int) {
	base := url.URL{Scheme: "http", Host: request.Host, Path: request.URL.Path, RawPath: request.URL.RawPath}
	if prefix, ok := request.Context().Value(apiPathPrefixKey{}).(string); ok {
		base.Path = prefix + base.Path
	}
	if request.TLS != nil {
		base.Scheme = "https"
	}
	link := func(number int) string {
		parameters := request.URL.Query()
		parameters.Set("page", strconv.Itoa(number))
		parameters.Set("per_page", strconv.Itoa(size))
		target := base
		target.RawQuery = parameters.Encode()
		return target.String()
	}
	writer.Header().Set("Link", fmt.Sprintf(`<%s>; rel="prev", <%s>; rel="first"`, link(page-1), link(1)))
}
