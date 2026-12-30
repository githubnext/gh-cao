package simulator

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// organizationInstallationDocs documents GET /orgs/{org}/installation.
const organizationInstallationDocs = "https://docs.github.com/rest/apps/apps#get-an-organization-installation-for-the-authenticated-app"

// installationBody is the one synthetic installation of the one synthetic App
// as GitHub shapes it for the repository and organization lookups. It is a
// structural fixture, not a fit to mined workflow activity: gh aw logs carry no
// App-installation traffic, so no distribution applies and nothing is drawn.
// The creation time is a fixed offset before the history clock, so the body and
// its entity tag are identical across restarts.
func (s Scenario) installationBody() map[string]any {
	created := orgRepoAsOf(s).Add(-orgRepoWindowStart).Truncate(time.Second).Format(time.RFC3339)
	const api = "https://api.github.com"
	return map[string]any{
		"id": historyInstallationID, "app_id": historyAppID, "app_slug": "cao-simulator",
		"repository_selection": "selected", "target_id": 1, "target_type": "Organization",
		"account": map[string]any{
			"id": 1, "login": "simulator", "type": "Organization", "site_admin": false,
			"url": api + "/users/simulator",
		},
		"access_tokens_url": api + "/app/installations/1/access_tokens",
		"repositories_url":  api + "/installation/repositories",
		"html_url":          "https://github.com/organizations/simulator/settings/installations/1",
		"permissions":       map[string]string{"actions": "read", "metadata": "read"},
		"events":            []string{},
		"created_at":        created, "updated_at": created,
		"suspended_at": nil, "suspended_by": nil,
	}
}

// serveOrganizationInstallation serves GET /orgs/{org}/installation, which an
// App authenticates to with its JWT. The synthetic organization owning the
// simulated repositories resolves case-insensitively to the single installation
// that GET /app/installations lists and GET /repos/{owner}/{repo}/installation
// returns; its repository set is the installation's whether or not repositories
// remain, so a scenario that withdraws repositories keeps the installation. Every
// other organization, including the synthetic user memberships, has no
// installation and answers 404, as does an unknown login. Requests without a
// bearer credential answer 401, other methods 405, and the entity tag supports
// conditional reads.
func (s Scenario) serveOrganizationInstallation(writer http.ResponseWriter, request *http.Request, org string) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": organizationInstallationDocs, "status": "405",
		})
		return
	}
	if authorizationToken(request) == "" {
		writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
			"message": "A JSON web token could not be decoded", "documentation_url": organizationInstallationDocs, "status": "401",
		})
		return
	}
	if !strings.EqualFold(org, "simulator") {
		writeJSONStatus(writer, http.StatusNotFound, map[string]any{
			"message": "Not Found", "documentation_url": organizationInstallationDocs, "status": "404",
		})
		return
	}
	body, err := json.Marshal(s.installationBody())
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic installation")
		return
	}
	writeConditionalJSON(writer, request, body)
}
