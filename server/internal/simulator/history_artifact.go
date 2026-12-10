package simulator

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const defaultArtifactRetentionDays = 90

var (
	errHistoryArtifactNotFound = errors.New("unknown synthetic artifact")
	errHistoryArtifactExpired  = errors.New("synthetic usage artifact has expired")
)

// Retention is a scenario policy, not a random outcome. Keep expired metadata
// visible for discovery while refusing downloads at or after the cutoff.
func (h History) usageArtifactExpiry(run HistoricalRun) (at time.Time, expired bool) {
	days := h.ArtifactRetentionDays
	if days == 0 {
		days = defaultArtifactRetentionDays
	}
	// Historical runs currently have no separate artifact upload timestamp.
	at = run.CreatedAt.UTC().Add(time.Duration(days) * 24 * time.Hour)
	asOf, _ := time.Parse(time.RFC3339, h.AsOf)
	return at, !asOf.Before(at)
}

// Historical usage artifacts contain only the UAS and the identity required by
// native acquisition, not duplicate telemetry or runner logs.
func historyUsageFiles(repository string, run HistoricalRun, seed int64) (map[string][]byte, error) {
	session, err := historySession(repository, run, seed)
	if err != nil {
		return nil, err
	}
	versions := historyComponentVersions(repository)
	info, err := json.Marshal(map[string]any{
		"repository": repository, "run_id": run.ID, "run_attempt": run.Attempt, "engine_id": "copilot", "engine_name": "GitHub Copilot CLI",
		"agent_version": versions.agent, "firewall_version": versions.firewall, "awmg_version": versions.gateway,
	})
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"aw_info.json": info, "aw_session.jsonl": session}, nil
}

func historyUsageArchive(repository string, run HistoricalRun, seed int64) ([]byte, error) {
	files, err := historyUsageFiles(repository, run, seed)
	if err != nil {
		return nil, err
	}
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for _, name := range []string{"aw_info.json", "aw_session.jsonl"} {
		entry, err := archive.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := entry.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return content.Bytes(), nil
}

func (s Scenario) serveHistoryRunArtifacts(writer http.ResponseWriter, request *http.Request, repository, rawID string) {
	writer.Header().Set("Content-Type", "application/json")
	_, _, run, ok := s.historyRunByID(repository, rawID)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	// Only the usage ZIP is implemented. Filter this singleton before paging;
	// do not advertise extra artifacts or next links for unsupported archives.
	artifacts := []any{}
	if name := request.URL.Query().Get("name"); name == "" || name == "usage" {
		at, expired := s.History.usageArtifactExpiry(run)
		artifacts = append(artifacts, map[string]any{
			"id": run.ID, "name": "usage", "expired": expired,
			"created_at": run.CreatedAt.UTC(), "expires_at": at,
			"workflow_run": map[string]any{"id": run.ID},
		})
	}
	start, end, _, valid := historyPage(request, len(artifacts))
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "invalid run artifacts pagination")
		return
	}
	body, err := json.Marshal(map[string]any{"total_count": len(artifacts), "artifacts": artifacts[start:end]})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact listing")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func (s Scenario) serveHistoryArtifactDetail(writer http.ResponseWriter, request *http.Request, repository, rawID string) {
	writer.Header().Set("Content-Type", "application/json")
	index, offset, run, ok := s.historyRunByID(repository, rawID)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	// Measure the same ZIP as the download route, not independently sampled
	// metadata. Expiry gates downloads, but does not erase artifact metadata.
	archive, err := historyUsageArchive(s.historyRepositoryName(index), run, s.Seed)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic usage archive")
		return
	}
	expiresAt, expired := s.History.usageArtifactExpiry(run)
	// Link back to the simulator API even if ZIP downloads use a separate
	// storage origin. Both the root route and its GHES alias serve this path.
	scheme := "http"
	if request.TLS != nil || request.URL.Scheme == "https" {
		scheme = "https"
	}
	endpoint := url.URL{Scheme: scheme, Host: request.Host, Path: request.URL.Path}
	body, err := json.Marshal(map[string]any{
		"id": run.ID, "name": "usage", "node_id": base64.StdEncoding.EncodeToString([]byte("08:Artifact" + rawID)),
		"size_in_bytes": len(archive), "digest": fmt.Sprintf("sha256:%x", sha256.Sum256(archive)),
		"url": endpoint.String(), "archive_download_url": endpoint.String() + "/zip",
		"created_at": run.CreatedAt.UTC(), "updated_at": run.CreatedAt.UTC(), "expires_at": expiresAt, "expired": expired,
		"workflow_run": map[string]any{
			"id": run.ID, "repository_id": index, "head_repository_id": index,
			"head_branch": historyDefaultBranch, "head_sha": s.historyRunSHA(index, offset),
		},
	})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact metadata")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func (s Scenario) serveHistoryArtifactDownload(writer http.ResponseWriter, request *http.Request, repository string, parts []string, storageOrigin string) {
	writer.Header().Set("Content-Type", "application/json")
	if len(parts) != 2 || parts[1] != "zip" {
		writeNotFound(writer)
		return
	}
	index, _, run, ok := s.historyRunByID(repository, parts[0])
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, expired := s.History.usageArtifactExpiry(run); expired {
		writeHistoryRunsError(writer, http.StatusGone, errHistoryArtifactExpired.Error())
		return
	}
	if storageOrigin != "" {
		writer.Header().Set("Location", storageOrigin+historyArtifactStoragePrefix+s.historyRepositoryName(index)+"/"+strconv.FormatInt(run.ID, 10)+".zip")
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusFound)
		return
	}
	s.serveHistoryUsageZIP(writer, request, index, run, false)
}

func (s Scenario) serveHistoryUsageZIP(writer http.ResponseWriter, request *http.Request, repositoryIndex int, run HistoricalRun, storage bool) {
	archive, err := historyUsageArchive(s.historyRepositoryName(repositoryIndex), run, s.Seed)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic usage archive")
		return
	}
	writer.Header().Set("Content-Type", "application/zip")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	if storage {
		writer.Header().Set("ETag", strongETag(archive))
		http.ServeContent(writer, request, "usage.zip", time.Time{}, bytes.NewReader(archive))
		return
	}
	_, _ = writer.Write(archive) //nolint:gosec // G705: generated synthetic ZIP served as nosniff application/zip, not HTML.
}
