package simulator

import (
	"bytes"
	"encoding/json"
	"testing"
)

// A failed session ends on the GitHub MCP error that stopped the agent, with
// the paired execution completion marked unsuccessful; successful and other
// sessions never report MCP errors.
func TestHistoryMcpFailuresOnlyEndFailedSessions(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var failedSessions, errored int
	for repo := range 2 {
		for offset := range 600 {
			run := scenario.HistoricalRun(repo, offset)
			trace, _, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			failure := run.Conclusion != nil && *run.Conclusion == "failure"
			outcome := map[string]bool{}
			var mcp []string
			var errors int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct {
						ToolCallID string
						Status     any
						Success    *bool
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "mcp.tool_call":
					mcp = append(mcp, event.Data.ToolCallID)
					if status, _ := event.Data.Status.(string); status == "error" {
						errors++
						outcome[event.Data.ToolCallID] = false
					} else if status == "success" {
						outcome[event.Data.ToolCallID] = true
					} else {
						t.Fatalf("unexpected MCP status %q", event.Data.Status)
					}
				case "tool.execution_complete":
					if want, ok := outcome[event.Data.ToolCallID]; ok && (event.Data.Success == nil || *event.Data.Success != want) {
						t.Fatalf("completion of %s disagrees with its MCP status", event.Data.ToolCallID)
					}
				}
			}
			switch {
			case !failure && errors != 0:
				t.Fatalf("run %d without a failure conclusion reported %d MCP errors", run.ID, errors)
			case failure && len(mcp) > 0:
				failedSessions++
				if errors != 1 || outcome[mcp[len(mcp)-1]] {
					t.Fatalf("failed run %d must end on exactly one MCP error, got %d", run.ID, errors)
				}
				errored += errors
			}
		}
	}
	if failedSessions < 20 || errored != failedSessions {
		t.Fatalf("failed sessions with MCP calls = %d, errors = %d", failedSessions, errored)
	}
}
