package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

const (
	// historyControlIndex is the control repository: simulator/repo-00001
	// owns the synthetic campaigns in server/aspire/simulator-inventory.json.
	historyControlIndex = 1
	// historyMemoryBranchPrefix is the gh-aw repo-memory branch namespace.
	historyMemoryBranchPrefix = "memory/"
	historyMemoryRuns         = 6
)

// historyMemoryCampaigns are the synthetic campaigns whose orchestrators have
// persisted repo-memory. docs-quality is installed but has never persisted
// state, so its branch is absent exactly as for a real campaign that has not
// yet written memory. The identifiers match the inventory's campaigns.
var historyMemoryCampaigns = []string{"build-health", "dependency-refresh"}

type historyMemoryFile struct {
	path    string
	content []byte
}

// historyMemoryBranch returns the files an orchestrator persisted on the
// memory/<campaign> branch of the control repository and that branch's head
// commit, or nil when the campaign has not published memory. Each hourly
// orchestrator run records the bounded advisory dispatch state gh-aw repo
// memory is documented to hold: the targets considered, the decision taken and
// when. Times are deterministic in the seed and precede the scenario's AsOf.
func (s Scenario) historyMemoryBranch(index int, campaign string) ([]historyMemoryFile, string) {
	if index != historyControlIndex || !slices.Contains(historyMemoryCampaigns, campaign) || s.History == nil {
		return nil, ""
	}
	asOf, err := time.Parse(time.RFC3339, s.History.AsOf)
	if err != nil {
		return nil, ""
	}
	seed := uint64(s.Seed) // #nosec G115 -- reproducible simulation, not security.
	for _, r := range campaign {
		seed = seed*131 + uint64(r) // #nosec G115 -- a rune ranged from a string is never negative.
	}
	rng := rand.New(rand.NewPCG(seed^0x3e30c5, uint64(index))) // #nosec G404 -- reproducible simulation, not security.
	targets := min(max(s.Repositories-1, 0), 4)

	type decision struct {
		Repository string `json:"repository"`
		Decision   string `json:"decision"`
		Reason     string `json:"reason"`
	}
	type run struct {
		At         string     `json:"at"`
		Considered int        `json:"considered"`
		Decisions  []decision `json:"decisions"`
	}
	reasons := []struct{ decision, reason string }{
		{"skipped", "campaign-disabled"}, {"skipped", "already-tracked"}, {"deferred", "review-mode"},
	}
	var history bytes.Buffer
	var last run
	for n := historyMemoryRuns; n >= 1; n-- {
		current := run{At: asOf.Add(-time.Duration(n)*time.Hour + time.Duration(rng.IntN(600))*time.Second).UTC().Format(time.RFC3339), Decisions: []decision{}}
		for target := 0; target < targets; target++ {
			choice := reasons[rng.IntN(len(reasons))]
			current.Decisions = append(current.Decisions, decision{
				Repository: s.historyRepositoryName(historyControlIndex + 1 + target), Decision: choice.decision, Reason: choice.reason})
		}
		current.Considered = len(current.Decisions)
		line, _ := json.Marshal(current)
		history.Write(line)
		history.WriteByte('\n')
		last = current
	}
	state, _ := json.MarshalIndent(map[string]any{
		"version": 1, "campaign": campaign, "updated_at": last.At, "last_run": last}, "", "  ")
	notes := fmt.Sprintf("# %s dispatch notes\n\nAdvisory state only; never policy or target authority.\n\n"+
		"- Last orchestrator run: %s\n- Targets considered: %d\n- Retained runs: %d\n", campaign, last.At, last.Considered, historyMemoryRuns)

	files := []historyMemoryFile{
		{"dispatch-history.jsonl", history.Bytes()},
		{"dispatch-state.json", append(state, '\n')},
		{"notes.md", []byte(notes)},
	}
	var identity strings.Builder
	for _, file := range files {
		identity.WriteString(file.path + "\x00" + string(file.content) + "\x00")
	}
	return files, historyGitObjectSHA("history-memory-commit", campaign, identity.String())
}

func (s Scenario) historyMemoryTreeSHA(index int, campaign string) string {
	files, commit := s.historyMemoryBranch(index, campaign)
	if files == nil {
		return ""
	}
	return historyGitObjectSHA("history-memory-tree", campaign, commit)
}

// historyMemoryNodes lists a campaign's memory files as Git tree nodes.
func historyMemoryNodes(files []historyMemoryFile) []historyGitNode {
	nodes := make([]historyGitNode, 0, len(files))
	for _, file := range files {
		nodes = append(nodes, historyGitNode{path: file.path, sha: historyBlobSHA(string(file.content)), size: len(file.content)})
	}
	return nodes
}
