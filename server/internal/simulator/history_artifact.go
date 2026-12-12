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

const (
	defaultArtifactRetentionDays = 90
	// Usage IDs are run IDs and history is capped at 5,000,000 runs.
	// Reserve a separate positive ID range without renumbering usage artifacts.
	historyReceiptIDBase = 10_000_000
	historyReceiptName   = "safe-outputs-items"
	historyReceiptMember = "safe-output-items.jsonl"
)

var errHistoryArtifactExpired = errors.New("synthetic usage artifact has expired")

// Retention is a scenario policy, not a random outcome. Keep expired metadata
// visible for discovery while refusing downloads at or after the cutoff.
func (h History) historyArchiveExpiry(run HistoricalRun) (time.Time, bool) {
	return h.historyArchiveExpiryAt(run.CreatedAt.UTC())
}

func (h History) historyArchiveExpiryAt(created time.Time) (at time.Time, expired bool) {
	days := h.ArtifactRetentionDays
	if days == 0 {
		days = defaultArtifactRetentionDays
	}
	at = created.Add(time.Duration(days) * 24 * time.Hour)
	asOf, _ := time.Parse(time.RFC3339, h.AsOf)
	return at, !asOf.Before(at)
}

func (s Scenario) historyArtifactTimes(run HistoricalRun) (created, expires time.Time, expired bool) {
	created = run.CreatedAt.UTC()
	if run.ID == s.History.RerunWithoutUsageID {
		// The retained archive was uploaded at the end of the first attempt.
		created = historyRunUpdatedAt(run.firstAttempt(), s.Seed)
	}
	expires, expired = s.History.historyArchiveExpiryAt(created)
	return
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
	return historyArtifactZIP(files, "aw_info.json", "aw_session.jsonl")
}

func historyArtifactZIP(files map[string][]byte, names ...string) ([]byte, error) {
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for _, name := range names {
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

type historyArtifact struct {
	id   int64
	name string
	kind string // applied output kind for receipt archives only
}

func usageHistoryArtifact(run HistoricalRun) historyArtifact {
	return historyArtifact{id: run.ID, name: "usage"}
}

func (s Scenario) historyReceiptArtifact(index int, run HistoricalRun) (historyArtifact, bool) {
	// Do not advertise a receipt for a withdrawn output. Reuse the exact
	// publication draw from the UAS and issue/PR routes, not a second rate.
	if index == 1 && s.RemoveRepositories {
		return historyArtifact{}, false
	}
	kind := historySafeOutputKind(run, s.Seed)
	if kind == "" {
		return historyArtifact{}, false
	}
	return historyArtifact{id: historyReceiptIDBase + run.ID, name: historyReceiptName, kind: kind}, true
}

func (s Scenario) historyArtifactByID(repository, rawID string) (int, int, HistoricalRun, historyArtifact, bool) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || rawID != strconv.FormatInt(id, 10) {
		return 0, 0, HistoricalRun{}, historyArtifact{}, false
	}
	if id <= historyReceiptIDBase {
		index, offset, run, ok := s.historyRunByID(repository, rawID)
		return index, offset, run.firstAttempt(), usageHistoryArtifact(run), ok
	}
	index, offset, run, ok := s.historyRunByID(repository, strconv.FormatInt(id-historyReceiptIDBase, 10))
	if !ok {
		return 0, 0, HistoricalRun{}, historyArtifact{}, false
	}
	artifact, ok := s.historyReceiptArtifact(index, run)
	return index, offset, run, artifact, ok
}

func (a historyArtifact) archive(repository string, run HistoricalRun, seed int64) ([]byte, error) {
	if a.kind == "" {
		return historyUsageArchive(repository, run, seed)
	}
	return historyArtifactZIP(a.receiptFiles(repository, run), historyReceiptMember)
}

func (a historyArtifact) receiptFiles(repository string, run HistoricalRun) map[string][]byte {
	return map[string][]byte{historyReceiptMember: []byte(historySafeOutput(repository, run, a.kind) + "\n")}
}

func historyArtifactDigest(archive []byte) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256(archive))
}

func (s Scenario) serveHistoryRunArtifacts(writer http.ResponseWriter, request *http.Request, repository, rawID string) {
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

	var artifacts []historyArtifact
	name := request.URL.Query().Get("name")
	if name == "" || name == "usage" {
		artifacts = append(artifacts, usageHistoryArtifact(run))
	}
	if name == "" || name == historyReceiptName {
		if receipt, exists := s.historyReceiptArtifact(index, run); exists {
			artifacts = append(artifacts, receipt)
		}
	}
	start, end, page, valid := historyPage(request, len(artifacts))
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "invalid run artifacts pagination")
		return
	}
	if end < len(artifacts) {
		historyLink(writer, request, page)
	}
	items := make([]map[string]any, 0, end-start)
	for _, artifact := range artifacts[start:end] {
		if artifact.kind != "" {
			detailPath := fmt.Sprintf("/repos/%s/actions/artifacts/%d", repository, artifact.id)
			item, err := s.historyArtifactMetadata(request, detailPath, index, offset, run, artifact)
			if err != nil {
				writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic receipt archive")
				return
			}
			items = append(items, item)
			continue
		}
		// Artifact discovery is run-scoped, even when the latest attempt
		// did not publish anything. Do not generate a ZIP to list it.
		created, expires, expired := s.historyArtifactTimes(run.firstAttempt())
		items = append(items, map[string]any{
			"id": artifact.id, "name": artifact.name, "expired": expired,
			"created_at": created, "expires_at": expires,
			"workflow_run": map[string]any{"id": run.ID},
		})
	}
	body, err := json.Marshal(map[string]any{"total_count": len(artifacts), "artifacts": items})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact listing")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func (s Scenario) serveHistoryArtifactDetail(writer http.ResponseWriter, request *http.Request, repository, rawID string) {
	writer.Header().Set("Content-Type", "application/json")
	index, offset, run, artifact, ok := s.historyArtifactByID(repository, rawID)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	metadata, err := s.historyArtifactMetadata(request, request.URL.Path, index, offset, run, artifact)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact archive")
		return
	}
	body, err := json.Marshal(metadata)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact metadata")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func (s Scenario) historyArtifactMetadata(request *http.Request, detailPath string, index, offset int, run HistoricalRun, artifact historyArtifact) (map[string]any, error) {
	// Measure the same ZIP as the download route, not independently sampled
	// metadata. Expiry gates downloads, but does not erase artifact metadata.
	archive, err := artifact.archive(s.historyRepositoryName(index), run, s.Seed)
	if err != nil {
		return nil, err
	}
	createdAt, expiresAt, expired := s.historyArtifactTimes(run)
	// Link back to the simulator API even if ZIP downloads use a separate
	// storage origin. Both the root route and its GHES alias serve this path.
	scheme := "http"
	if request.TLS != nil || request.URL.Scheme == "https" {
		scheme = "https"
	}
	endpoint := url.URL{Scheme: scheme, Host: request.Host, Path: detailPath}
	return map[string]any{
		"id": artifact.id, "name": artifact.name, "node_id": base64.StdEncoding.EncodeToString([]byte("08:Artifact" + strconv.FormatInt(artifact.id, 10))),
		"size_in_bytes": len(archive), "digest": historyArtifactDigest(archive),
		"url": endpoint.String(), "archive_download_url": endpoint.String() + "/zip",
		"created_at": createdAt, "updated_at": createdAt, "expires_at": expiresAt, "expired": expired,
		"workflow_run": map[string]any{
			"id": run.ID, "repository_id": index, "head_repository_id": index,
			"head_branch": historyDefaultBranch, "head_sha": s.historyRunSHA(index, offset),
		},
	}, nil
}

func (s Scenario) serveHistoryArtifactDownload(writer http.ResponseWriter, request *http.Request, repository string, parts []string, storageOrigin string) {
	writer.Header().Set("Content-Type", "application/json")
	if len(parts) != 2 || parts[1] != "zip" {
		writeNotFound(writer)
		return
	}
	index, _, run, artifact, ok := s.historyArtifactByID(repository, parts[0])
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, _, expired := s.historyArtifactTimes(run); expired {
		writeHistoryArtifactExpired(writer, artifact)
		return
	}
	if storageOrigin != "" {
		writer.Header().Set("Location", storageOrigin+historyArtifactStoragePrefix+s.historyRepositoryName(index)+"/"+parts[0]+".zip")
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusFound)
		return
	}
	s.serveHistoryArtifactZIP(writer, request, index, run, artifact, false)
}

func writeHistoryArtifactExpired(writer http.ResponseWriter, artifact historyArtifact) {
	if artifact.kind == "" {
		writeHistoryRunsError(writer, http.StatusGone, errHistoryArtifactExpired.Error())
		return
	}
	writeHistoryRunsError(writer, http.StatusGone, "synthetic safe-output receipt has expired")
}

func (s Scenario) serveHistoryArtifactZIP(writer http.ResponseWriter, request *http.Request, repositoryIndex int, run HistoricalRun, artifact historyArtifact, storage bool) {
	archive, err := artifact.archive(s.historyRepositoryName(repositoryIndex), run, s.Seed)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic artifact archive")
		return
	}
	writer.Header().Set("Content-Type", "application/zip")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	if storage {
		writer.Header().Set("ETag", strongETag(archive))
		http.ServeContent(writer, request, artifact.name+".zip", time.Time{}, bytes.NewReader(archive))
		return
	}
	if artifact.kind != "" {
		writeConditionalBody(writer, request, "application/zip", archive)
		return
	}
	_, _ = writer.Write(archive) //nolint:gosec // G705: generated synthetic ZIP served as nosniff application/zip, not HTML.
}
