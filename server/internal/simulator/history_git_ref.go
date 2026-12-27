package simulator

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (s Scenario) serveHistoryGitRef(writer http.ResponseWriter, request *http.Request, repository string, parts []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.historyGitRepository(repository)
	// Synthetic history has one branch, not tags, prefix matching, or
	// arbitrary side branches. Do not invent a head for any other selector.
	// The work-queue branch exists only once a repository has admitted work.
	// Campaign memory lives on memory/<campaign> branches of the control
	// repository once an orchestrator has persisted state.
	var sha, name string
	if ok && len(parts) == 2 && parts[0] == "heads" {
		name = parts[1]
		switch parts[1] {
		case historyDefaultBranch:
			sha = s.historyRevisionSHA(index, 0)
		case historyWorkQueueBranch:
			_, sha = s.historyWorkQueueBranch(index)
		}
	} else if campaign, memory := strings.CutPrefix(strings.Join(parts, "/"), "heads/"+historyMemoryBranchPrefix); ok && memory {
		name = historyMemoryBranchPrefix + campaign
		_, sha = s.historyMemoryBranch(index, campaign)
	}
	if sha == "" {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	ref := "heads/" + name
	base := "https://api.github.com/repos/" + repository + "/git/"
	body, err := json.Marshal(map[string]any{
		"ref": "refs/" + ref,
		// The ref identity survives a repository rename; its URL does not.
		"node_id": base64.StdEncoding.EncodeToString(fmt.Appendf(nil, "simulator:Ref:%d:%s", index, ref)),
		"url":     base + "ref/" + ref,
		"object":  map[string]string{"type": "commit", "sha": sha, "url": base + "commits/" + sha},
	})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Git ref")
		return
	}
	writeConditionalJSON(writer, request, body)
}
