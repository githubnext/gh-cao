package simulator

import (
	"container/heap"
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// List only issue publications present in the historical UAS generator. The
// simulator does not model ordinary issues, PRs-as-issues, or later closures.
func (s Scenario) serveHistoryIssues(writer http.ResponseWriter, request *http.Request, repository string) {
	writer.Header().Set("Content-Type", "application/json")
	index, exists := s.repositoryIndex(repository)
	if !exists || (index == 1 && s.RemoveRepositories) {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	total := 0
	if s.History != nil {
		total = s.History.Days * s.History.RunsPerDay
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	start, end, page, valid := historyPageWithDefault(query, total, 30)
	if err != nil || !valid || !validHistoryIssueQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported synthetic issue list query")
		return
	}
	issues := make([]map[string]any, 0, end-start)
	if query.Get("state") != "closed" && start < end {
		position := 0
		for issue := range s.historyIssues(request.Context(), index, repository, query.Get("direction") != "asc") {
			if position == end {
				historyLink(writer, request, page)
				break
			}
			if position >= start {
				issues = append(issues, historySafeOutputObject(repository, "issues", "create_issue", issue.number, issue.publishedAt))
			}
			position++
		}
	}
	if request.Context().Err() != nil {
		return
	}
	body, err := json.Marshal(issues)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic issue timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func validHistoryIssueQuery(query url.Values) bool {
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return false
		}
		switch key {
		case "page", "per_page":
			// Validated by the shared pagination parser.
		case "state":
			if v := values[0]; v != "open" && v != "all" && v != "closed" {
				return false
			}
		case "sort":
			if v := values[0]; v != "created" && v != "updated" {
				return false
			}
		case "direction":
			if v := values[0]; v != "asc" && v != "desc" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

type historyIssuePublication struct {
	number      int64
	publishedAt time.Time
}

// Visit runs chronologically, retaining only publications that a later visit
// might outrank. This allows small first pages without materializing the repo
// history. Emission is strict at the boundary so ties sort by issue number.
func (s Scenario) historyIssues(ctx context.Context, index int, repository string, newestFirst bool) iter.Seq[historyIssuePublication] {
	return func(yield func(historyIssuePublication) bool) {
		pending := &historyIssueHeap{newestFirst: newestFirst}
		total := s.History.Days * s.History.RunsPerDay
		for scan := range total {
			if ctx.Err() != nil {
				return
			}
			offset := scan
			if !newestFirst {
				offset = total - 1 - scan
			}
			run := s.HistoricalRun(index-1, offset)
			// Publication is after run creation and before run completion.
			// historyCompletionLag bounds elapsed time for successful runs.
			bound := run.CreatedAt
			if newestFirst {
				bound = bound.Add(historyCompletionLag)
			}
			for pending.Len() > 0 {
				next := pending.items[0].publishedAt
				if (newestFirst && !next.After(bound)) || (!newestFirst && !next.Before(bound)) {
					break
				}
				if !yield(heap.Pop(pending).(historyIssuePublication)) {
					return
				}
			}
			if historySafeOutputKind(run, s.Seed) == "create_issue" {
				publishedAt := historySafeOutputTime(repository, run, s.Seed, "create_issue")
				heap.Push(pending, historyIssuePublication{run.ID, publishedAt})
			}
		}
		for pending.Len() > 0 && ctx.Err() == nil {
			if !yield(heap.Pop(pending).(historyIssuePublication)) {
				return
			}
		}
	}
}

type historyIssueHeap struct {
	items       []historyIssuePublication
	newestFirst bool
}

func (h historyIssueHeap) Len() int      { return len(h.items) }
func (h historyIssueHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h historyIssueHeap) Less(i, j int) bool {
	a, b := h.items[i], h.items[j]
	order := a.publishedAt.Compare(b.publishedAt)
	if order == 0 {
		return a.number < b.number
	}
	if h.newestFirst {
		return order > 0
	}
	return order < 0
}

func (h *historyIssueHeap) Push(v any) { h.items = append(h.items, v.(historyIssuePublication)) }
func (h *historyIssueHeap) Pop() any {
	last := len(h.items) - 1
	v := h.items[last]
	h.items = h.items[:last]
	return v
}
