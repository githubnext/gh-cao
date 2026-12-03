package valueprocedure

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

// History resolves the default-branch commit a reading samples.
type History interface {
	// FirstParentBefore returns the newest first-parent ancestor of tip whose
	// committer time is not after at, or "" when none exists.
	FirstParentBefore(ctx context.Context, tip string, at time.Time) (string, error)
}

// ParseDefinition strictly decodes one reviewed declaration and returns its
// gh-aw-value digest: SHA-256 over the exact reviewed bytes, so any edit is a
// different, unreviewed measure.
func ParseDefinition(content []byte) (Definition, string, error) {
	var def Definition
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&def); err != nil {
		return Definition{}, "", fmt.Errorf("decode value declaration: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return Definition{}, "", errors.New("value declaration must contain exactly one JSON object")
	}
	sum := sha256.Sum256(content)
	return def, "sha256:" + hex.EncodeToString(sum[:]), nil
}

// Backfill returns the weekly readings for [start, end] at tip. Readings in
// previous whose cutoff still resolves to the same commit are reused; at most
// budget new commits are measured, so long histories converge across runs.
// complete is false when cutoffs remain unread; they stay absent, not zero.
func Backfill(ctx context.Context, source Source, history History, evaluator Evaluator, tip string,
	start, end time.Time, previous []WeeklyReading, budget int,
) (weekly []WeeklyReading, complete bool, err error) {
	known := make(map[string]*json.Number, len(previous))
	for _, reading := range previous {
		known[reading.At+"\x00"+reading.SHA] = reading.Value
	}
	measured := map[string]*json.Number{}
	complete = true
	for _, cutoff := range evaluator.Cutoffs(start, end) {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		at := formatInstant(cutoff)
		sha, err := history.FirstParentBefore(ctx, tip, cutoff)
		if err != nil {
			return nil, false, fmt.Errorf("resolve %s: %w", at, err)
		}
		if sha == "" {
			continue
		}
		value, reused := known[at+"\x00"+sha]
		if !reused {
			if value, reused = measured[sha]; !reused {
				if budget <= 0 {
					complete = false
					continue
				}
				budget--
				snapshot, err := evaluator.Measure(ctx, source, sha)
				if err != nil {
					return nil, false, fmt.Errorf("measure %s: %w", sha, err)
				}
				if snapshot.Value != nil {
					number := json.Number(strconv.FormatFloat(*snapshot.Value, 'f', -1, 64))
					value = &number
				}
				measured[sha] = value
			}
		}
		weekly = append(weekly, WeeklyReading{At: at, SHA: sha, Value: value})
	}
	return weekly, complete, nil
}

// MeasuredReport assembles a configured report from natively collected
// weekly readings. Delivery, adoption and attribution evidence that was not
// collected is declared unavailable rather than empty.
func MeasuredReport(def Definition, digest, repository, workflow string, start, end, observed time.Time,
	weekly []WeeklyReading, complete bool,
) Report {
	report := Report{SchemaVersion: "1", MeasurementStatus: "configured", Start: formatInstant(start),
		End: formatInstant(end), ObservedAt: formatInstant(observed), Weekly: weekly}
	m := &report.Measurement
	m.ID, m.Name, m.Unit, m.Direction, m.Digest, m.Evaluator = def.ID, def.Name, def.Unit, def.Direction, digest, def.Evaluator
	m.Repository, m.Workflow = repository, workflow
	report.Lifecycle.Coverage = "unavailable"
	report.Limitations = append(report.Limitations,
		"Delivery, adoption and pull request attribution are not collected natively yet; they are unavailable, not zero")
	if !complete {
		report.Limitations = append(report.Limitations,
			"Weekly backfill is still in progress; unread cutoffs are unavailable, not zero")
	}
	return report
}
