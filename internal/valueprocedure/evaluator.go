// Package valueprocedure ports the reviewed gh-aw-value measurement evaluators
// so the CAO server can reproduce gh aw value readings from immutable Git
// objects. Only allowlisted evaluators exist; anything else fails closed.
package valueprocedure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
)

// TreeEntry is one recursive Git tree entry at an immutable commit.
type TreeEntry struct {
	Path string
	Mode string
	Kind string
	SHA  string
	Size int
}

// Source reads immutable Git objects. Implementations must verify object
// identity; evaluators treat returned content as authoritative.
type Source interface {
	// Tree lists entries recursively under the literal path prefixes; no prefixes means the whole tree.
	Tree(ctx context.Context, commit string, prefixes ...string) ([]TreeEntry, error)
	Blob(ctx context.Context, sha string) ([]byte, error)
}

// Prefetcher is an optional Source capability that fetches many blobs in
// bounded batches before evaluators read them one at a time.
type Prefetcher interface {
	Prefetch(ctx context.Context, shas []string) error
}

// Definition is a reviewed gh-aw-value measure definition.
type Definition struct {
	Version   int             `json:"version"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Unit      string          `json:"unit"`
	Direction string          `json:"direction"`
	Evaluator string          `json:"evaluator"`
	Config    json.RawMessage `json:"config"`
}

// Snapshot is one reading. A nil Value is unavailable, never zero.
type Snapshot struct {
	SHA         string        `json:"sha"`
	Value       *float64      `json:"value"`
	LargestFile string        `json:"largest_file,omitempty"`
	GoTests     *GoTestCounts `json:"go_tests,omitempty"`
	Coverage    *Coverage     `json:"coverage,omitempty"`
}

// Evaluator measures one immutable commit.
type Evaluator interface {
	Definition() Definition
	// Cutoffs returns the reading times gh aw value samples for the window.
	Cutoffs(start, end time.Time) []time.Time
	Measure(ctx context.Context, source Source, sha string) (Snapshot, error)
}

// ErrExternalScan marks evaluators that need tooling outside reviewed Git transport.
var ErrExternalScan = errors.New("evaluator_requires_external_scan")

// Evaluator identifiers ported from gh-aw-value.
const (
	FileLinesEvaluator      = "git-max-file-lines-v1"
	GoParallelEvaluator     = "git-go-test-parallel-first-v1"
	SchemaCoverageEvaluator = "schema-example-coverage-v1"
	DeadcodeEvaluator       = "go-deadcode-scan-v1"
)

const maxBlobBytes = 32 << 20

// New returns the allowlisted evaluator for def or fails closed.
func New(def Definition) (Evaluator, error) {
	if def.Version != 1 || def.ID == "" || def.Name == "" {
		return nil, errors.New("value measure needs version 1, an id and a name")
	}
	switch def.Evaluator {
	case FileLinesEvaluator:
		var c fileLinesConfig
		if err := decodeConfig(def.Config, &c); err != nil {
			return nil, err
		}
		return newFileLines(def, c)
	case GoParallelEvaluator:
		var c struct {
			Weekday string `json:"weekday"`
		}
		if err := decodeConfig(def.Config, &c); err != nil {
			return nil, err
		}
		return newGoParallel(def, c.Weekday)
	case SchemaCoverageEvaluator:
		var c schemaCoverageConfig
		if err := decodeConfig(def.Config, &c); err != nil {
			return nil, err
		}
		return newSchemaCoverage(def, c)
	case DeadcodeEvaluator:
		return nil, ErrExternalScan
	default:
		return nil, fmt.Errorf("unreviewed value evaluator %q", def.Evaluator)
	}
}

func decodeConfig(raw json.RawMessage, target any) error {
	if len(raw) == 0 {
		return errors.New("value measure needs a config object")
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid value measure config: %w", err)
	}
	return nil
}

func parseWeekday(name string) (time.Weekday, error) {
	for day := time.Sunday; day <= time.Saturday; day++ {
		if day.String() == name {
			return day, nil
		}
	}
	return 0, errors.New("snapshot measurement needs an explicit weekly cutoff day")
}

// weeklyCutoffs samples every seven days from start and always includes end.
func weeklyCutoffs(start, end time.Time) []time.Time {
	var result []time.Time
	for at := start; !end.Before(start); at = at.AddDate(0, 0, 7) {
		if !at.Before(end) {
			return append(result, end)
		}
		result = append(result, at)
	}
	return result
}

// weekdayCutoffs samples each scheduled weekday inside the window.
func weekdayCutoffs(day time.Weekday, start, end time.Time) []time.Time {
	first := start.AddDate(0, 0, (int(day)-int(start.Weekday())+7)%7)
	last := end.AddDate(0, 0, -(int(end.Weekday())-int(day)+7)%7)
	var result []time.Time
	for at := first; !at.After(last); at = at.AddDate(0, 0, 7) {
		result = append(result, at)
	}
	return result
}

func validRepositoryPath(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.HasPrefix(value, "/") &&
		!strings.HasPrefix(value, "../") && !strings.ContainsAny(value, "\x00\\") && path.Clean(value) == value
}

func regularFile(entry TreeEntry) bool {
	return entry.Kind == "blob" && (entry.Mode == "100644" || entry.Mode == "100755")
}

// blobCache inspects each blob object once across cutoffs.
type blobCache[T any] struct {
	values  map[string]T
	inspect func(path string, content []byte) (T, error)
}

func newBlobCache[T any](inspect func(string, []byte) (T, error)) *blobCache[T] {
	return &blobCache[T]{values: make(map[string]T), inspect: inspect}
}

// prefetch asks a batching Source for the selected entries not yet inspected.
func (c *blobCache[T]) prefetch(ctx context.Context, source Source, entries []TreeEntry) error {
	prefetcher, ok := source.(Prefetcher)
	if !ok {
		return nil
	}
	var missing []string
	for _, entry := range entries {
		if _, cached := c.values[entry.SHA]; !cached {
			missing = append(missing, entry.SHA)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return prefetcher.Prefetch(ctx, missing)
}

func (c *blobCache[T]) get(ctx context.Context, source Source, entry TreeEntry) (T, error) {
	if value, ok := c.values[entry.SHA]; ok {
		return value, nil
	}
	var zero T
	if entry.Size < 0 || entry.Size > maxBlobBytes {
		return zero, errors.New("unsupported Git blob size")
	}
	content, err := source.Blob(ctx, entry.SHA)
	if err != nil {
		return zero, err
	}
	value, err := c.inspect(entry.Path, content)
	if err != nil {
		return zero, fmt.Errorf("inspect %s: %w", entry.Path, err)
	}
	if len(c.values) >= 65536 {
		clear(c.values)
	}
	c.values[entry.SHA] = value
	return value, nil
}
