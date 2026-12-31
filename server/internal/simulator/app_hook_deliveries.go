package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// appHookDeliveriesDocs documents GET /app/hook/deliveries.
const appHookDeliveriesDocs = "https://docs.github.com/rest/apps/webhooks#list-deliveries-for-an-app-webhook"

const (
	// appHookDeliveriesPageSize is GitHub's default page size for this listing.
	appHookDeliveriesPageSize = 30
	// appHookDeliveryRetention bounds the delivery log to the newest webhook
	// deliveries, like GitHub's short delivery-history retention, so a page read
	// costs the same however large the scenario is.
	appHookDeliveryRetention = 3000
	// appHookDeliveryCursorPrefix versions the opaque cursor "v1_{delivery id}",
	// which names the first delivery of the page it selects.
	appHookDeliveryCursorPrefix = "v1_"
	appHookDeliveryStream       = uint64(0x686f6f6b64656c76)
	appHookDeliveryIDBase       = int64(41_000_000_000)
)

// Structural fixture parameters for the synthetic delivery log. They are not
// fitted: no GitHub App delivery-log evidence exists in the mined gh-aw
// activity, so these are rounded plausible values for the shapes below.
const (
	// appHookArrivalMeanSeconds is the mean of the exponential gap between
	// consecutive webhook arrivals (a Poisson arrival process).
	appHookArrivalMeanSeconds = 18.0
	// appHookDurationMedianSeconds and appHookDurationSigma parameterize the
	// log-normal receiver response time, in seconds.
	appHookDurationMedianSeconds = 0.45
	appHookDurationSigma         = 0.55
	// appHookFailedDurationSeconds is the floor of a failed delivery, which
	// waits on the receiver before giving up.
	appHookFailedDurationSeconds = 5.0
	// appHookIDGapSuccess is the success probability of the geometric gap
	// between consecutive delivery IDs; IDs are global to GitHub, so an App's
	// own deliveries leave gaps (mean 1/p - 1 skipped IDs).
	appHookIDGapSuccess = 0.3
)

// appHookDelivery is one row of the synthetic delivery log.
type appHookDelivery struct {
	index        int
	id           int64
	guid         string
	deliveredAt  time.Time
	duration     float64
	statusCode   int
	status       string
	event        string
	action       string
	installation any
	repository   any
}

// webhookDeliveryTotal is the number of webhook deliveries Generate emits for
// the scenario, counted without building their payloads.
func (s Scenario) webhookDeliveryTotal() int {
	total := 1 + (s.Repositories+99)/100
	if s.CreateRepositories {
		total++
	}
	total += s.Repositories * (s.EventsPerRepository + s.IssueEventsPerRepository)
	if s.RemoveRepositories {
		total++
	}
	for _, enabled := range []bool{s.ArchiveRepositories, s.UnarchiveRepositories, s.RenameRepositories, s.DeleteRepositories} {
		if enabled {
			total++
		}
	}
	return total
}

// webhookDeliveryKind names the event and action of the index-th delivery in
// Generate's order: installation, one installation_repositories batch per 100
// repositories, an optional repository creation, workflow_run completions,
// issues events cycling opened/closed/reopened/edited, then the optional
// removal and repository lifecycle events. workflow reports the one-based
// position among workflow_run events, or zero.
func (s Scenario) webhookDeliveryKind(index int) (event, action string, workflow int) {
	if index == 0 {
		return "installation", "created", 0
	}
	index--
	batches := (s.Repositories + 99) / 100
	if index < batches {
		return "installation_repositories", "added", 0
	}
	index -= batches
	if s.CreateRepositories {
		if index == 0 {
			return "repository", "created", 0
		}
		index--
	}
	workflows := s.Repositories * s.EventsPerRepository
	if index < workflows {
		return "workflow_run", "completed", index + 1
	}
	index -= workflows
	issues := s.Repositories * s.IssueEventsPerRepository
	if index < issues {
		return "issues", []string{"opened", "closed", "reopened", "edited"}[(index%s.IssueEventsPerRepository)%4], 0
	}
	index -= issues
	if s.RemoveRepositories {
		if index == 0 {
			return "installation_repositories", "removed", 0
		}
		index--
	}
	lifecycle := []string{}
	for _, entry := range []struct {
		enabled bool
		action  string
	}{{s.ArchiveRepositories, "archived"}, {s.UnarchiveRepositories, "unarchived"},
		{s.RenameRepositories, "renamed"}, {s.DeleteRepositories, "deleted"}} {
		if entry.enabled {
			lifecycle = append(lifecycle, entry.action)
		}
	}
	return "repository", lifecycle[index], 0
}

// appHookDeliveryLog builds the retained delivery log newest first: the last
// appHookDeliveryRetention webhooks Generate emits. Each row draws from its
// own PCG stream keyed by the scenario seed and the generation index, so rows
// keep their values whatever the page or retention window, and the feature
// leaves every other draw unchanged. Arrival gaps are exponential, response
// times log-normal, and IDs descend by geometric gaps from a seed-derived
// newest ID. Workflow deliveries the scenario drops (DropEvery) failed at the
// receiver: they log 503 after a timeout-scale wait instead of 202.
func (s Scenario) appHookDeliveryLog() []appHookDelivery {
	total := s.webhookDeliveryTotal()
	count := min(total, appHookDeliveryRetention)
	log := make([]appHookDelivery, 0, count)
	at := orgRepoAsOf(s)
	// #nosec G115,G404 -- reproducible simulation, not security.
	head := rand.New(rand.NewPCG(uint64(s.Seed)^appHookDeliveryStream, 0))
	id := appHookDeliveryIDBase + int64(head.IntN(1_000_000))
	for index := total - 1; index >= total-count; index-- {
		// #nosec G115,G404 -- reproducible simulation, not security.
		rng := rand.New(rand.NewPCG(uint64(s.Seed)^appHookDeliveryStream, uint64(index)+1))
		event, action, workflow := s.webhookDeliveryKind(index)
		failed := workflow > 0 && s.DropEvery > 0 && workflow%s.DropEvery == 0
		duration := appHookDurationMedianSeconds * math.Exp(appHookDurationSigma*rng.NormFloat64())
		statusCode, status := http.StatusAccepted, "Accepted"
		if failed {
			duration += appHookFailedDurationSeconds
			statusCode, status = http.StatusServiceUnavailable, "Service Unavailable"
		}
		row := appHookDelivery{
			index: index, id: id, guid: deliveryID(s.Seed, index), deliveredAt: at,
			duration: math.Round(min(duration, 30)*100) / 100, statusCode: statusCode, status: status,
			event: event, action: action,
		}
		if event != "installation" {
			row.installation = int64(historyInstallationID)
		}
		switch event {
		case "workflow_run", "issues":
			row.repository = int64(appHookRepository(rng, s.Distribution, s.Repositories) + 1)
		case "repository":
			row.repository = int64(1)
		}
		log = append(log, row)
		// Step back to the previous arrival and ID.
		at = at.Add(-time.Duration(rng.ExpFloat64() * appHookArrivalMeanSeconds * float64(time.Second)).Truncate(time.Millisecond))
		id -= 1 + int64(math.Log(1-rng.Float64())/math.Log(1-appHookIDGapSuccess))
	}
	return log
}

// serveAppHookDeliveries serves GET /app/hook/deliveries, the App's webhook
// delivery log read with its JWT. Rows are the scenario's own webhooks (the
// guid equals the X-GitHub-Delivery header Generate signs), newest first, with
// GitHub's summary fields. Pages are cursor-based: per_page defaults to 30 (at
// most 100), the Link header carries rel="next" with an opaque cursor
// "v1_{id}" naming the next page's first delivery, and a cursor past the
// retained log yields an empty page. redelivery is validated as a boolean and
// otherwise ignored, since the synthetic log holds no redeliveries. A missing
// bearer is 401, other methods 405, a malformed pagination value 400, and the
// entity tag supports conditional reads. Delivery detail and redelivery
// (/app/hook/deliveries/{id}[/attempts]) are explicit 404s. Row values are an
// unfitted structural fixture; see the parameter comments above.
func (s Scenario) serveAppHookDeliveries(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeJSONStatus(writer, http.StatusMethodNotAllowed, map[string]any{
			"message": "Method Not Allowed", "documentation_url": appHookDeliveriesDocs, "status": "405",
		})
		return
	}
	if authorizationToken(request) == "" {
		writeJSONStatus(writer, http.StatusUnauthorized, map[string]any{
			"message": "A JSON web token could not be decoded", "documentation_url": appHookDeliveriesDocs, "status": "401",
		})
		return
	}
	invalid := func(message string) {
		writeJSONStatus(writer, http.StatusBadRequest, map[string]any{
			"message": message, "documentation_url": appHookDeliveriesDocs, "status": "400",
		})
	}
	query := request.URL.Query()
	size := appHookDeliveriesPageSize
	if value := query.Get("per_page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			invalid("Invalid pagination")
			return
		}
		size = parsed
	}
	if value := query.Get("redelivery"); value != "" {
		if _, err := strconv.ParseBool(value); err != nil {
			invalid("Invalid redelivery filter")
			return
		}
	}
	cursorID := int64(math.MaxInt64)
	if value := query.Get("cursor"); value != "" {
		parsed, err := strconv.ParseInt(strings.TrimPrefix(value, appHookDeliveryCursorPrefix), 10, 64)
		if !strings.HasPrefix(value, appHookDeliveryCursorPrefix) || err != nil || parsed < 1 {
			invalid("Invalid cursor")
			return
		}
		cursorID = parsed
	}
	log := s.appHookDeliveryLog()
	start := 0
	for start < len(log) && log[start].id > cursorID {
		start++
	}
	end := min(start+size, len(log))
	rows := make([]map[string]any, 0, end-start)
	for _, delivery := range log[start:end] {
		rows = append(rows, map[string]any{
			"id": delivery.id, "guid": delivery.guid,
			"delivered_at": delivery.deliveredAt.Format(time.RFC3339), "redelivery": false,
			"duration": delivery.duration, "status": delivery.status, "status_code": delivery.statusCode,
			"event": delivery.event, "action": delivery.action,
			"installation_id": delivery.installation, "repository_id": delivery.repository,
			"throttled_at": nil,
		})
	}
	if end < len(log) {
		appHookDeliveriesLink(writer, request, log[end].id)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic delivery")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// appHookDeliveriesLink writes rel="next" pointing at the delivery that opens
// the next page, preserving other query parameters and any API path prefix.
func appHookDeliveriesLink(writer http.ResponseWriter, request *http.Request, next int64) {
	base := url.URL{Scheme: "http", Host: request.Host, Path: request.URL.Path, RawPath: request.URL.RawPath}
	if prefix, ok := request.Context().Value(apiPathPrefixKey{}).(string); ok {
		base.Path = prefix + base.Path
	}
	if request.TLS != nil {
		base.Scheme = "https"
	}
	parameters := request.URL.Query()
	parameters.Set("cursor", appHookDeliveryCursorPrefix+strconv.FormatInt(next, 10))
	base.RawQuery = parameters.Encode()
	writer.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next"`, base.String()))
}

// serveAppHookDeliveriesNotFound answers the delivery detail and redelivery
// routes, which the simulator does not implement, with an explicit 404.
func serveAppHookDeliveriesNotFound(writer http.ResponseWriter) {
	writer.Header().Set("Content-Type", "application/json")
	writeNotFound(writer)
}

// appHookRepository mirrors selectRepository's distributions for the PCG
// stream, so the delivery log's repository skew follows the scenario's.
func appHookRepository(rng *rand.Rand, distribution string, count int) int {
	switch distribution {
	case "hot":
		hotCount := max(1, count/100)
		if rng.Float64() < 0.8 {
			return rng.IntN(hotCount)
		}
		return rng.IntN(count)
	case "long-tail":
		return min(count-1, int(math.Pow(rng.Float64(), 4)*float64(count)))
	default:
		return rng.IntN(count)
	}
}
