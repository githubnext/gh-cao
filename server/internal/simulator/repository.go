package simulator

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// repositoryIndex resolves only current, existing coordinates. Removal from
// an installation does not delete repository metadata.
func (s Scenario) repositoryIndex(name string) (int, bool) {
	coordinate, ok := strings.CutPrefix(name, "simulator/repo-")
	if !ok {
		return 0, false
	}
	index, err := s.historyRepository(strings.TrimSuffix(coordinate, "-renamed"))
	return index, err == nil && s.historyRepositoryName(index) == name && (index != 1 || !s.DeleteRepositories)
}

func (s Scenario) serveRepository(writer http.ResponseWriter, request *http.Request, name string) {
	writer.Header().Set("Content-Type", "application/json")
	index, exists := s.repositoryIndex(name)
	if !exists {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writer.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Method Not Allowed"})
		return
	}

	metadata := map[string]any{
		"id": index, "full_name": name, "name": strings.TrimPrefix(name, "simulator/"),
		"private": false, "visibility": "public", "default_branch": historyDefaultBranch,
		"archived":    index == 1 && s.ArchiveRepositories && !s.UnarchiveRepositories,
		"owner":       map[string]any{"id": 1, "login": "simulator", "type": "Organization"},
		"description": nil, "html_url": "https://github.com/" + name,
	}
	if s.History != nil {
		metadata["pushed_at"] = s.History.AsOf
	}
	body, err := json.Marshal(metadata)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writeConditionalJSON(writer, request, body)
}

func strongETag(body []byte) string {
	return fmt.Sprintf(`"%x"`, sha256.Sum256(body))
}

func writeConditionalJSON(writer http.ResponseWriter, request *http.Request, body []byte) {
	writeConditionalBody(writer, request, "application/json", body)
}

// writeConditionalBody hashes the selected representation, independent of the API
// clock, current quota, and restarts. Call it only for a successful synthetic GET.
func writeConditionalBody(writer http.ResponseWriter, request *http.Request, contentType string, body []byte) {
	writer.Header().Set("Content-Type", contentType)
	etag := strongETag(body)
	writer.Header().Set("ETag", etag)
	for _, value := range request.Header.Values("If-None-Match") {
		if matchesIfNoneMatch(value, etag) {
			writer.WriteHeader(http.StatusNotModified)
			return
		}
	}
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = writer.Write(body) //nolint:gosec // G705: only generated synthetic JSON and fixture bytes, served with nosniff.
}

func matchesIfNoneMatch(value, etag string) bool {
	if strings.TrimSpace(value) == "*" {
		return true
	}
	// Entity tags are quoted opaque strings and may themselves contain commas.
	for value = strings.TrimSpace(value); value != ""; value = strings.TrimSpace(value) {
		if rest, ok := strings.CutPrefix(value, ","); ok {
			value = rest
			continue
		}
		value = strings.TrimPrefix(value, "W/")
		if !strings.HasPrefix(value, `"`) {
			return false
		}
		opaque, rest, ok := strings.Cut(value[1:], `"`)
		rest = strings.TrimSpace(rest)
		if !ok || (rest != "" && !strings.HasPrefix(rest, ",")) {
			return false
		}
		if opaque == etag[1:len(etag)-1] {
			return true
		}
		value = rest
	}
	return false
}
