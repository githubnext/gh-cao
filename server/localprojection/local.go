// Package localprojection projects bounded, locally acquired gh-aw evidence.
package localprojection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/model"
	"github.com/githubnext/gh-cao/server/internal/query"
)

const (
	maxInputBytes       = 128 << 20
	maxOutputBytes      = 64 << 20
	maxTotalOutputBytes = 256 << 20
	maxProjectedBytes   = query.MaxRetainedBytes
	maxProjectedRows    = 1_000_000
	timeout             = 30 * time.Second
)

// File is an already acquired artifact scoped to a single run.
type File struct {
	Path    string
	Content string
}

// Artifact contains the files selected for one run attempt.
type Artifact struct {
	RunID   string
	Attempt int
	Files   []File
}

// Input contains the selected gh-aw JSONL envelopes and their artifacts.
type Input struct {
	JSONL      string
	Artifacts  []Artifact
	LineOffset int
}

// Hydrator projects one repository's local evidence in bounded chunks and runs
// canonical convergence once across all chunks in Finish.
type Hydrator struct {
	published         time.Time
	collections       map[string][]model.Row
	seenRuns          map[string]bool
	runs              int
	projectedRows     int
	projectedBytes    int64
	maxProjectedRows  int
	maxProjectedBytes int64
}

// NewHydrator creates a chunked local hydrator sharing one publication clock.
func NewHydrator(published time.Time) *Hydrator {
	return &Hydrator{
		published:         published,
		collections:       map[string][]model.Row{},
		seenRuns:          map[string]bool{},
		maxProjectedRows:  maxProjectedRows,
		maxProjectedBytes: maxProjectedBytes,
	}
}

func (h *Hydrator) projectedRowLimit() int {
	if h.maxProjectedRows > 0 {
		return h.maxProjectedRows
	}
	return maxProjectedRows
}

func (h *Hydrator) projectedByteLimit() int64 {
	if h.maxProjectedBytes > 0 {
		return h.maxProjectedBytes
	}
	return maxProjectedBytes
}

// Add projects one bounded chunk under a per-chunk 30-second deadline and
// enforces the cumulative pre-convergence row and estimated-byte ceilings
// before retaining the chunk's rows.
func (h *Hydrator) Add(ctx context.Context, input Input) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	selection, err := localInput(ctx, input)
	if err != nil {
		return err
	}
	collections, runCount, err := collectnative.ProjectLocal(ctx, selection, h.published,
		collectnative.Limits{Bytes: maxInputBytes, LineBytes: maxInputBytes})
	if err != nil {
		return err
	}
	chunkRunIDs := make([]string, 0, len(collections["runs"]))
	for _, row := range collections["runs"] {
		id, _ := row["id"].(string)
		if h.seenRuns[id] {
			return errors.New("duplicate local gh-aw run envelope")
		}
		chunkRunIDs = append(chunkRunIDs, id)
	}
	rowLimit := h.projectedRowLimit()
	byteLimit := h.projectedByteLimit()
	chunkRows := 0
	var chunkBytes int64
	for _, rows := range collections {
		if len(rows) > rowLimit-h.projectedRows-chunkRows {
			return errors.New("local normalization projected rows exceed their bound")
		}
		chunkRows += len(rows)
		remaining := byteLimit - h.projectedBytes - chunkBytes
		estimated := query.EstimateRowsBytesWithLimit(rows, remaining)
		if estimated > remaining {
			return errors.New("local normalization projected rows exceed their bound")
		}
		chunkBytes += estimated
	}
	for _, id := range chunkRunIDs {
		h.seenRuns[id] = true
	}
	for collection, rows := range collections {
		h.collections[collection] = append(h.collections[collection], rows...)
	}
	h.runs += runCount
	h.projectedRows += chunkRows
	h.projectedBytes += chunkBytes
	return nil
}

// Finish converges all projected chunks once under a 30-second deadline and
// returns JSON-typed rows under a fixed 256 MiB encoded output ceiling
// independent of chunk count.
func (h *Hydrator) Finish(ctx context.Context) (map[string][]map[string]any, error) {
	return h.finish(ctx, maxTotalOutputBytes)
}

func (h *Hydrator) finish(ctx context.Context, outputLimit int) (map[string][]map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	converged, err := collectnative.ConvergeLocal(h.collections, h.runs,
		collectnative.Limits{Bytes: maxInputBytes, LineBytes: maxInputBytes})
	if err != nil {
		return nil, err
	}
	return jsonRows(ctx, converged, outputLimit)
}

// Hydrate projects local evidence using the same native projection as hosted
// collection. It does not read files, access the network, or open a database.
func Hydrate(ctx context.Context, input Input, published time.Time) (map[string][]map[string]any, error) {
	hydrator := NewHydrator(published)
	if err := hydrator.Add(ctx, input); err != nil {
		return nil, err
	}
	return hydrator.finish(ctx, maxOutputBytes)
}

func localInput(ctx context.Context, input Input) (collectnative.LocalInput, error) {
	selection := collectnative.LocalInput{JSONL: input.JSONL, LineOffset: input.LineOffset}
	inputBytes := 0
	if err := addBytes(&inputBytes, len(input.JSONL), maxInputBytes, "local normalization input"); err != nil {
		return collectnative.LocalInput{}, err
	}
	for _, artifact := range input.Artifacts {
		if err := ctx.Err(); err != nil {
			return collectnative.LocalInput{}, err
		}
		if err := addBytes(&inputBytes, len(artifact.RunID), maxInputBytes, "local normalization input"); err != nil {
			return collectnative.LocalInput{}, err
		}
		var selected collectnative.LocalArtifacts
		selected.Run.GithubRunID, selected.Run.Attempt = artifact.RunID, artifact.Attempt
		for _, file := range artifact.Files {
			if err := ctx.Err(); err != nil {
				return collectnative.LocalInput{}, err
			}
			if err := addBytes(&inputBytes, len(file.Path), maxInputBytes, "local normalization input"); err != nil {
				return collectnative.LocalInput{}, err
			}
			if err := addBytes(&inputBytes, len(file.Content), maxInputBytes, "local normalization input"); err != nil {
				return collectnative.LocalInput{}, err
			}
			selected.Files = append(selected.Files, collectnative.LocalFile{Path: file.Path, Content: file.Content})
		}
		selection.Artifacts = append(selection.Artifacts, selected)
	}
	return selection, nil
}

func addBytes(total *int, size, limit int, label string) error {
	if size > limit-*total {
		return fmt.Errorf("%s exceeds its bound", label)
	}
	*total += size
	return nil
}

// jsonRows retains the CLI's JSON value types and enforces the encoded output
// budget without building another copy of the complete result.
func jsonRows(ctx context.Context, collections map[string][]model.Row, limit int) (map[string][]map[string]any, error) {
	output := make(map[string][]map[string]any, len(collections))
	size := 0
	if err := addBytes(&size, 2, limit, "local normalization output"); err != nil {
		return nil, err
	}
	first := true
	for name, rows := range collections {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		key, err := json.Marshal(name)
		if err != nil {
			return nil, err
		}
		entrySize := len(key) + 1
		if !first {
			entrySize++
		}
		first = false
		if rows == nil {
			entrySize += len("null")
		} else {
			entrySize += 2 + max(0, len(rows)-1)
		}
		if err := addBytes(&size, entrySize, limit, "local normalization output"); err != nil {
			return nil, err
		}
		if rows == nil {
			output[name] = nil
			continue
		}
		result := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			content, err := json.Marshal(row)
			if err != nil {
				return nil, fmt.Errorf("encode local normalization output: %w", err)
			}
			if err := addBytes(&size, len(content), limit, "local normalization output"); err != nil {
				return nil, err
			}
			var value map[string]any
			if err := json.Unmarshal(content, &value); err != nil {
				return nil, fmt.Errorf("decode local normalization output: %w", err)
			}
			result = append(result, value)
		}
		output[name] = result
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return output, nil
}
