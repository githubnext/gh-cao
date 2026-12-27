package simulator

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

const (
	historyAwConfigPath       = ".github/workflows/aw.json"
	historyWorkQueueLedger    = "work-queue.jsonl"
	historyWorkQueueBranch    = "work-queue"
	historyWorkQueueMaxItems  = 6
	historyWorkQueueMinItems  = 3
	historyWorkQueueSpanHours = 72
)

// historyWorkQueueDeclared reports whether a repository's aw.json carries an
// explicit work_queue object. Half of a fleet adopts gh-aw work queues.
func historyWorkQueueDeclared(index int) bool { return index%2 == 1 }

// historyWorkQueueInitialized reports whether a declaring repository has
// published the work-queue branch. A repository that declared a queue but has
// not yet admitted work has no ledger, exactly as in a real fleet.
func historyWorkQueueInitialized(index int) bool {
	return historyWorkQueueDeclared(index) && index%4 == 1
}

func historyAwConfig(index int) []byte {
	if historyWorkQueueDeclared(index) {
		return []byte(`{"strict":true,"work_queue":{"pools":{"default":{"concurrency":2}}}}`)
	}
	return []byte(`{"strict":true}`)
}

type historyLedgerOperation struct {
	Kind       string `json:"kind"`
	WorkID     string `json:"work_id,omitempty"`
	ClaimID    string `json:"claim_id,omitempty"`
	DispatchID string `json:"dispatch_id,omitempty"`
}

type historyLedgerTransaction struct {
	Version    int                      `json:"version"`
	ID         string                   `json:"id"`
	Previous   *string                  `json:"previous"`
	At         int64                    `json:"at"`
	Operations []historyLedgerOperation `json:"operations"`
}

// historyWorkQueueLedgerBytes renders a gh-aw protocol v6 work-queue.jsonl with
// a continuous transaction chain: each work item is admitted, claimed (some
// claims are cancelled and retried) and mostly completed, and the newest items
// stay available or claimed. Times are deterministic in the seed and precede
// the scenario's AsOf.
func (s Scenario) historyWorkQueueLedgerBytes(index int) []byte {
	asOf, err := time.Parse(time.RFC3339, s.History.AsOf)
	if err != nil {
		return nil
	}
	rng := rand.New(rand.NewPCG(uint64(s.Seed)^0x5b1e3d, uint64(index))) // #nosec G115,G404 -- reproducible simulation, not security.
	items := historyWorkQueueMinItems + rng.IntN(historyWorkQueueMaxItems-historyWorkQueueMinItems+1)
	now := asOf.Add(-historyWorkQueueSpanHours * time.Hour).UnixMilli()
	var previous *string
	transactions := 0
	var out bytes.Buffer
	emit := func(operations ...historyLedgerOperation) {
		now += 1000 + rng.Int64N(120_000)
		id := fmt.Sprintf("tx-%04d", transactions)
		transactions++
		line, _ := json.Marshal(historyLedgerTransaction{Version: 6, ID: id, Previous: previous, At: now, Operations: operations})
		out.Write(line)
		out.WriteByte('\n')
		previous = &id
	}
	claims := 0
	for item := 0; item < items; item++ {
		work := fmt.Sprintf("work-%03d", item)
		emit(historyLedgerOperation{Kind: "Work", WorkID: work})
		attempts := 1
		if rng.IntN(4) == 0 {
			attempts = 2 // The first dispatch was released and the work retried.
		}
		fate := rng.IntN(10) // 0-6 completed, 7 claimed, 8-9 left available.
		for attempt := 1; attempt <= attempts; attempt++ {
			if fate >= 8 && attempt == attempts && attempts == 1 {
				break
			}
			claims++
			claim := fmt.Sprintf("claim-%03d", claims)
			dispatch := fmt.Sprintf("dispatch-%03d", claims)
			emit(historyLedgerOperation{Kind: "Claim", WorkID: work, ClaimID: claim, DispatchID: dispatch})
			switch {
			case attempt < attempts:
				emit(historyLedgerOperation{Kind: "ClaimCancellation", WorkID: work, ClaimID: claim})
			case fate <= 6:
				emit(historyLedgerOperation{Kind: "Completion", WorkID: work, ClaimID: claim, DispatchID: dispatch})
			}
		}
	}
	return out.Bytes()
}

// historyWorkQueueBranch returns the ledger published on the work-queue branch
// and that branch's head commit, or nil when the repository has not published
// the branch. The Git Data API exposes the same branch the Contents API serves.
func (s Scenario) historyWorkQueueBranch(index int) ([]byte, string) {
	if !historyWorkQueueInitialized(index) {
		return nil, ""
	}
	ledger := s.historyWorkQueueLedgerBytes(index)
	if ledger == nil {
		return nil, ""
	}
	return ledger, historyGitObjectSHA("history-work-queue-commit", historyWorkQueueBranch, string(ledger))
}

func historyWorkQueueTreeSHA(index int) string {
	return historyGitObjectSHA("history-work-queue-tree", historyWorkQueueLedger, string(historyAwConfig(index)))
}

func isHistoryContentsFile(path string) bool {
	return path == historyAwConfigPath || path == historyWorkQueueLedger
}

// serveHistoryContentsFile serves the two files native inventory reads through
// the Contents API: the default-branch aw.json work-queue declaration and the
// work-queue branch ledger. Other files keep the existing fallbacks.
func (s Scenario) serveHistoryContentsFile(writer http.ResponseWriter, request *http.Request, repository, path string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.historyGitRepository(repository)
	if !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	ref := request.URL.Query().Get("ref")
	raw := strings.EqualFold(strings.TrimSpace(request.Header.Get("Accept")), "application/vnd.github.raw+json")
	if path == historyWorkQueueLedger {
		if ref != historyWorkQueueBranch || !historyWorkQueueInitialized(index) {
			writeNotFound(writer)
			return
		}
		ledger := s.historyWorkQueueLedgerBytes(index)
		if ledger == nil {
			writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic work queue ledger")
			return
		}
		if raw {
			writeConditionalBody(writer, request, "application/vnd.github.raw+json", ledger)
			return
		}
		writeHistoryContentsFile(writer, request, path, ledger)
		return
	}
	name, _ := strings.CutPrefix(repository, "simulator/repo-")
	switch ref {
	case "", historyDefaultBranch, historyCommitSHA(strings.TrimSuffix(name, "-renamed")):
	default:
		writeNotFound(writer)
		return
	}
	if raw {
		writeConditionalBody(writer, request, "application/vnd.github.raw+json", historyAwConfig(index))
		return
	}
	writeHistoryContentsFile(writer, request, path, historyAwConfig(index))
	return
}

func writeHistoryContentsFile(writer http.ResponseWriter, request *http.Request, path string, content []byte) {
	body, err := json.Marshal(map[string]any{"type": "file", "encoding": "base64", "name": path[strings.LastIndex(path, "/")+1:],
		"path": path, "size": len(content), "content": base64.StdEncoding.EncodeToString(content)})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic contents file")
		return
	}
	writeConditionalJSON(writer, request, body)
}
