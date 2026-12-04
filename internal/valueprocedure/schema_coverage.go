package valueprocedure

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type schemaCoverageConfig struct {
	Schema   string   `json:"schema"`
	Examples []string `json:"examples"`
}

// Coverage records which top-level schema fields appear as Markdown line keys.
type Coverage struct {
	Covered int      `json:"covered"`
	Fields  []string `json:"fields"`
	Missing []string `json:"missing"`
}

type schemaCoverage struct {
	def    Definition
	config schemaCoverageConfig
	keys   *blobCache[[]string]
}

func newSchemaCoverage(def Definition, config schemaCoverageConfig) (*schemaCoverage, error) {
	if def.Unit != "fields" || def.Direction != "higher_is_better" || !validRepositoryPath(config.Schema) || len(config.Examples) == 0 {
		return nil, errors.New("schema example coverage needs fields, higher_is_better, a schema path and example paths")
	}
	for _, example := range config.Examples {
		if !validRepositoryPath(example) {
			return nil, errors.New("schema example coverage needs literal example paths")
		}
	}
	return &schemaCoverage{def, config, newBlobCache(markdownLineKeys)}, nil
}

func (m *schemaCoverage) Definition() Definition { return m.def }
func (*schemaCoverage) Cutoffs(start, end time.Time) []time.Time {
	return weeklyCutoffs(start, end)
}

func (m *schemaCoverage) Measure(ctx context.Context, source Source, sha string) (Snapshot, error) {
	coverage := &Coverage{Fields: []string{}, Missing: []string{}}
	snapshot := Snapshot{SHA: sha, Coverage: coverage}
	schemaEntries, err := source.Tree(ctx, sha, m.config.Schema)
	if err != nil {
		return snapshot, err
	}
	index := slices.IndexFunc(schemaEntries, func(entry TreeEntry) bool { return entry.Path == m.config.Schema && entry.Kind == "blob" })
	if index < 0 {
		return snapshot, fmt.Errorf("schema %s is missing at %s", m.config.Schema, sha)
	}
	content, err := source.Blob(ctx, schemaEntries[index].SHA)
	if err != nil {
		return snapshot, err
	}
	var document struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(content, &document); err != nil {
		return snapshot, fmt.Errorf("read schema at %s: %w", sha, err)
	}
	if len(document.Properties) == 0 {
		return snapshot, fmt.Errorf("empty schema population at %s is unavailable, not zero coverage", sha)
	}
	for field := range document.Properties {
		coverage.Fields = append(coverage.Fields, field)
	}
	slices.Sort(coverage.Fields)
	examples, err := source.Tree(ctx, sha, m.config.Examples...)
	if err != nil {
		return snapshot, err
	}
	examples = slices.DeleteFunc(examples, func(entry TreeEntry) bool { return !strings.HasSuffix(entry.Path, ".md") })
	found := len(examples) > 0
	examples = slices.DeleteFunc(examples, func(entry TreeEntry) bool { return !regularFile(entry) })
	if err := m.keys.prefetch(ctx, source, examples); err != nil {
		return snapshot, err
	}
	have := make(map[string]struct{})
	for _, entry := range examples {
		keys, err := m.keys.get(ctx, source, entry)
		if err != nil {
			return snapshot, err
		}
		for _, key := range keys {
			have[key] = struct{}{}
		}
	}
	if !found {
		return snapshot, fmt.Errorf("missing Markdown inventory at %s", sha)
	}
	for _, field := range coverage.Fields {
		if _, covered := have[field]; covered {
			coverage.Covered++
		} else {
			coverage.Missing = append(coverage.Missing, field)
		}
	}
	value := float64(coverage.Covered)
	snapshot.Value = &value
	return snapshot, nil
}

// markdownLineKeys mirrors `git grep -h -o -E '^[^:[:space:]]+:'`, which skips binary blobs.
func markdownLineKeys(_ string, content []byte) ([]string, error) {
	if bytes.IndexByte(content[:min(len(content), 8000)], 0) >= 0 {
		return nil, nil
	}
	var keys []string
	for line := range bytes.SplitSeq(content, []byte{'\n'}) {
		end := bytes.IndexFunc(line, func(r rune) bool { return r == ':' || posixSpace(r) })
		if end > 0 && line[end] == ':' {
			keys = append(keys, string(line[:end]))
		}
	}
	return keys, nil
}

func posixSpace(r rune) bool {
	return r == ' ' || r >= '\t' && r <= '\r'
}
