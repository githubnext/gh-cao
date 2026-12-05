package simulator

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var errHistoryArtifactNotFound = errors.New("unknown synthetic artifact")

// Historical usage artifacts contain only the UAS and the identity required by
// native acquisition, not duplicate telemetry or runner logs.
func historyUsageFiles(repository string, run HistoricalRun) (map[string][]byte, error) {
	var session bytes.Buffer
	encoder := json.NewEncoder(&session)
	events := []struct {
		Type string
		Data map[string]any
	}{
		{"session.format", map[string]any{"version": 1}},
		{"workflow.info", map[string]any{"runId": fmt.Sprint(run.ID), "engineId": "copilot", "model": "synthetic-model"}},
		{"session.start", map[string]any{"sessionId": fmt.Sprintf("synthetic-%d", run.ID), "sourceEngine": "copilot", "model": "synthetic-model"}},
		{"mcp.configuration", map[string]any{"servers": []any{map[string]any{
			"serverName": "github", "transport": "stdio", "tools": []string{"get_file_contents"},
		}}}},
		{"mcp.tool_call", map[string]any{"serverName": "github", "toolName": "get_file_contents",
			"toolCallId": "synthetic-call", "status": "success", "durationMs": 12, "inputSize": 32, "outputSize": 256}},
		{"firewall.http_access", map[string]any{"host": "api.github.com", "method": "GET", "status": 200, "bytes": 256, "durationMs": 12}},
		{"skill.invoked", map[string]any{"name": "synthetic-review", "source": "repository", "success": true}},
		{"usage.report", map[string]any{"requestId": fmt.Sprintf("synthetic-%d", run.ID), "provider": "copilot",
			"model": "synthetic-model", "aic": 0.25, "totalAic": 0.25,
			"usage": map[string]any{"inputTokens": 100, "outputTokens": 25}}},
		{"session.result", map[string]any{"status": run.Conclusion, "numTurns": 1, "durationMs": 1000, "totalCostUsd": 0.01}},
		{"execution.result", map[string]any{"outcome": run.Conclusion, "exitCode": 0, "durationMs": 1000}},
	}
	for _, event := range events {
		if err := encoder.Encode(map[string]any{
			"type": event.Type, "data": event.Data, "timestamp": run.CreatedAt,
			"provenance": map[string]any{"component": "collector", "phase": "agent"},
		}); err != nil {
			return nil, err
		}
	}
	info, err := json.Marshal(map[string]any{
		"repository": repository, "run_id": run.ID, "run_attempt": run.Attempt, "engine_id": "copilot", "engine_name": "GitHub Copilot CLI",
	})
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"aw_info.json": info, "aw_session.jsonl": session.Bytes()}, nil
}

func historyUsageArchive(repository string, run HistoricalRun) ([]byte, error) {
	files, err := historyUsageFiles(repository, run)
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
	return historyUsageArchive(repositoryName(index-1), s.History.Run(index-1, offset))
}
