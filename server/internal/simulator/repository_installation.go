package simulator

import (
	"encoding/json"
	"net/http"
)

const (
	historyAppID          = 1
	historyInstallationID = 1
)

// firstInstalledRepository is the one-based start of the installation's
// repository set. A scenario can delete or withdraw only its first repository.
func (s Scenario) firstInstalledRepository() int {
	if s.DeleteRepositories || s.RemoveRepositories {
		return 2
	}
	return 1
}

// serveRepositoryInstallation resolves the single synthetic installation. It
// models repository membership, not credentials or collection enrollment.
func (s Scenario) serveRepositoryInstallation(writer http.ResponseWriter, request *http.Request, name string, tail []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, exists := s.repositoryIndex(name)
	if len(tail) != 0 || !exists || index < s.firstInstalledRepository() {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writer.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Method Not Allowed"})
		return
	}
	body, err := json.Marshal(map[string]any{
		"id": historyInstallationID, "app_id": historyAppID, "repository_selection": "selected",
		"account":     map[string]any{"id": 1, "login": "simulator", "type": "Organization"},
		"target_type": "Organization",
	})
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeConditionalJSON(writer, request, body)
}
