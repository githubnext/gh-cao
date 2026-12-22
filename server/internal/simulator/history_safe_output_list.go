package simulator

import (
	"cmp"
	"container/heap"
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"slices"
	"time"
)

// List only publications present in the historical UAS generator, filtered by
// their deterministic disposition. The simulator does not model ordinary
// issues and PRs or PRs-as-issues.
func (s Scenario) serveHistorySafeOutputList(writer http.ResponseWriter, request *http.Request, repository, category string) {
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
	label := "issue"
	if category == "pulls" {
		label = "pull request"
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	start, end, page, valid := historyPageWithDefault(query, total, 30)
	if err != nil || !valid || !validHistorySafeOutputQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported synthetic "+label+" list query")
		return
	}
	objects := make([]map[string]any, 0, end-start)
	state := query.Get("state")
	if start < end {
		kind := historySafeOutputKindForCategory(category)
		direction := query.Get("direction")
		// For pull requests GitHub defaults to ascending when sort is not created.
		if category == "pulls" && direction == "" && query.Get("sort") == "updated" {
			direction = "asc"
		}
		publications := s.historyPublications(request.Context(), index, repository, kind, direction != "asc")
		if query.Get("sort") == "updated" {
			// A disposition updates the object after publication, so the
			// creation-ordered stream cannot page by update time.
			publications = historyPublicationsByUpdate(publications, direction != "asc")
		}
		position := 0
		for publication := range publications {
			if (state == "open" || state == "") && publication.disposition != nil ||
				state == "closed" && publication.disposition == nil {
				continue
			}
			if position == end {
				historyLink(writer, request, page)
				break
			}
			if position >= start {
				objects = append(objects, historySafeOutputObject(s.Seed, repository, category, kind, publication.number, publication.publishedAt, publication.disposition))
			}
			position++
		}
	}
	if request.Context().Err() != nil {
		return
	}
	body, err := json.Marshal(objects)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic "+label+" timestamp")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func validHistorySafeOutputQuery(query url.Values) bool {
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

type historyPublication struct {
	number      int64
	publishedAt time.Time
	disposition *historyDisposition
}

// Visit runs in creation order (forward or backward), retaining only
// publications that a later visit might outrank. This allows small first
// pages without materializing the repository's full history. Emission is
// strict at the boundary so equal publication times sort by object number.
func (s Scenario) historyPublications(ctx context.Context, index int, repository, kind string, newestFirst bool) iter.Seq[historyPublication] {
	return func(yield func(historyPublication) bool) {
		pending := &historyPublicationHeap{newestFirst: newestFirst}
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
				if !yield(heap.Pop(pending).(historyPublication)) {
					return
				}
			}
			if historySafeOutputKind(run, s.Seed) == kind {
				publishedAt := historySafeOutputTime(repository, run, s.Seed, kind)
				heap.Push(pending, historyPublication{run.ID, publishedAt, s.historySafeOutputDisposition(run, kind, publishedAt)})
			}
		}
		for pending.Len() > 0 && ctx.Err() == nil {
			if !yield(heap.Pop(pending).(historyPublication)) {
				return
			}
		}
	}
}

func (p historyPublication) updatedAt() time.Time {
	if p.disposition != nil {
		return p.disposition.at
	}
	return p.publishedAt
}

func historyPublicationsByUpdate(source iter.Seq[historyPublication], newestFirst bool) iter.Seq[historyPublication] {
	return func(yield func(historyPublication) bool) {
		var all []historyPublication
		for publication := range source {
			all = append(all, publication)
		}
		slices.SortStableFunc(all, func(a, b historyPublication) int {
			order := a.updatedAt().Compare(b.updatedAt())
			if order == 0 {
				order = cmp.Compare(a.number, b.number)
			} else if newestFirst {
				order = -order
			}
			return order
		})
		for _, publication := range all {
			if !yield(publication) {
				return
			}
		}
	}
}

type historyPublicationHeap struct {
	items       []historyPublication
	newestFirst bool
}

func (h historyPublicationHeap) Len() int      { return len(h.items) }
func (h historyPublicationHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h historyPublicationHeap) Less(i, j int) bool {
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

func (h *historyPublicationHeap) Push(v any) { h.items = append(h.items, v.(historyPublication)) }
func (h *historyPublicationHeap) Pop() any {
	last := len(h.items) - 1
	v := h.items[last]
	h.items = h.items[:last]
	return v
}
