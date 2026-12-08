package simulator

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

var errHistoryArtifactNotFound = errors.New("unknown synthetic artifact")

// Historical usage artifacts contain only the UAS and the identity required by
// native acquisition, not duplicate telemetry or runner logs.
func historyUsageFiles(repository string, run HistoricalRun, seed int64) (map[string][]byte, error) {
	session, err := historySession(repository, run, seed)
	if err != nil {
		return nil, err
	}
	info, err := json.Marshal(map[string]any{
		"repository": repository, "run_id": run.ID, "run_attempt": run.Attempt, "engine_id": "copilot", "engine_name": "GitHub Copilot CLI",
		"agent_version": historyAgentVersion, "firewall_version": historyFirewallVersion, "awmg_version": historyGatewayVersion,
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

func (s Scenario) historyArtifact(name, resource string) ([]byte, error) {
	id, found := strings.CutSuffix(resource, "/zip")
	index, err := s.historyRepository(name)
	if !found || err != nil {
		return nil, errHistoryArtifactNotFound
	}
	offset, ok := historyRunOffset(id, index, s.History.Days*s.History.RunsPerDay)
	if !ok {
		return nil, errHistoryArtifactNotFound
	}
	return historyUsageArchive(s.historyRepositoryName(index), s.HistoricalRun(index-1, offset), s.Seed)
}
