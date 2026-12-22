// Package workqueue reads aggregate evidence from gh-aw repository ledgers.
package workqueue

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

const Endpoint = "/contents/work-queue.jsonl?ref=work-queue"
const MediaType = "application/vnd.github.raw+json"

type Activity struct {
	Items, Claims, Finished, Timed int
	WaitSeconds, ProcessingSeconds float64
}

type work struct {
	State      string `json:"state"`
	AdmittedAt *int64 `json:"admitted_at"`
}

type claim struct {
	WorkID string `json:"work_id"`
	at     *int64
}

type transaction struct {
	Version    int     `json:"version"`
	At         *int64  `json:"at"`
	ID         string  `json:"id"`
	Previous   *string `json:"previous"`
	Operations []struct {
		Kind    string          `json:"kind"`
		WorkID  string          `json:"work_id"`
		ClaimID string          `json:"claim_id"`
		State   json.RawMessage `json:"state"`
	} `json:"operations"`
}

var errInvalid = errors.New("invalid or unsupported work queue ledger")

// Read projects retained v6 identities, not job outcomes or finish requests.
func Read(repository string, ledger []byte) (Activity, error) {
	if len(ledger) > 64<<20 {
		return Activity{}, errInvalid
	}
	works := map[string]work{}
	claims := map[string]claim{}
	seen := map[string]bool{}
	var result Activity
	tip := ""
	for line := range bytes.Lines(bytes.TrimSpace(ledger)) {
		var tx transaction
		if json.Unmarshal(line, &tx) != nil || tx.Version != 6 || tx.ID == "" || seen[tx.ID] ||
			len(tx.Operations) == 0 || len(tx.Operations) > 256 ||
			(tip == "") != (tx.Previous == nil) || tx.Previous != nil && *tx.Previous != tip {
			return Activity{}, errInvalid
		}
		for _, op := range tx.Operations {
			item, exists := works[op.WorkID]
			switch op.Kind {
			case "Checkpoint":
				var state struct {
					Repository string           `json:"repository"`
					Works      map[string]work  `json:"works"`
					Claims     map[string]claim `json:"claims"`
				}
				if tip != "" || len(tx.Operations) != 1 || json.Unmarshal(op.State, &state) != nil ||
					!strings.EqualFold(state.Repository, repository) || state.Works == nil || state.Claims == nil {
					return Activity{}, errInvalid
				}
				works, claims = state.Works, state.Claims
				for id, w := range works {
					if id == "" || (w.State != "available" && w.State != "claimed" && w.State != "completed" && w.State != "cancelled") {
						return Activity{}, errInvalid
					}
				}
				for id, c := range claims {
					if _, ok := works[c.WorkID]; !ok || id == "" {
						return Activity{}, errInvalid
					}
				}
			case "Work":
				if exists || op.WorkID == "" {
					return Activity{}, errInvalid
				}
				works[op.WorkID] = work{State: "available", AdmittedAt: tx.At}
			case "Claim":
				if _, duplicate := claims[op.ClaimID]; duplicate || op.ClaimID == "" || !exists || item.State == "completed" || item.State == "cancelled" {
					return Activity{}, errInvalid
				}
				claims[op.ClaimID] = claim{WorkID: op.WorkID, at: tx.At}
				item.State = "claimed"
				works[op.WorkID] = item
			case "Completion":
				if item.State != "claimed" || claims[op.ClaimID].WorkID != op.WorkID {
					return Activity{}, errInvalid
				}
				start, claimed, end := item.AdmittedAt, claims[op.ClaimID].at, tx.At
				if start != nil && claimed != nil && end != nil && 0 <= *start && *start <= *claimed && *claimed <= *end {
					result.Timed++
					result.WaitSeconds += float64(*claimed-*start) / 1000
					result.ProcessingSeconds += float64(*end-*claimed) / 1000
				}
				item.State = "completed"
				works[op.WorkID] = item
			case "WorkCancellation":
				if !exists || item.State == "completed" {
					return Activity{}, errInvalid
				}
				item.State = "cancelled"
				works[op.WorkID] = item
			case "Observation", "Dispatch", "Bound", "ClaimCancellation", "Release", "TrackerLink", "TrackerUpdate", "WorkSteer":
				// These operations neither create identities nor complete work.
			default:
				return Activity{}, errInvalid
			}
		}
		tip = tx.ID
		seen[tip] = true
	}
	if tip == "" {
		return Activity{}, errInvalid
	}
	result.Items, result.Claims = len(works), len(claims)
	for _, item := range works {
		if item.State == "completed" {
			result.Finished++
		}
	}
	return result, nil
}
