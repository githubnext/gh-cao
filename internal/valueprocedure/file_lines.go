package valueprocedure

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

type fileLinesConfig struct {
	Directory     string `json:"directory"`
	Suffix        string `json:"suffix"`
	ExcludeSuffix string `json:"exclude_suffix"`
	Weekday       string `json:"weekday"`
}

type fileLines struct {
	def     Definition
	config  fileLinesConfig
	weekday time.Weekday
	cache   *blobCache[int]
}

func newFileLines(def Definition, config fileLinesConfig) (*fileLines, error) {
	if !validRepositoryPath(config.Directory) {
		return nil, errors.New("maximum-file-lines needs a literal repository directory")
	}
	if def.Unit != "lines" || def.Direction != "lower_is_better" || config.Suffix == "" ||
		strings.ContainsAny(config.Suffix+config.ExcludeSuffix, "/\\\x00") {
		return nil, errors.New("maximum-file-lines needs native lines, lower_is_better and literal filename suffixes")
	}
	day, err := parseWeekday(config.Weekday)
	if err != nil {
		return nil, err
	}
	return &fileLines{def, config, day, newBlobCache(func(_ string, content []byte) (int, error) {
		return bytes.Count(content, []byte{'\n'}), nil
	})}, nil
}

func (m *fileLines) Definition() Definition { return m.def }
func (m *fileLines) Cutoffs(start, end time.Time) []time.Time {
	return weekdayCutoffs(m.weekday, start, end)
}

func (m *fileLines) Measure(ctx context.Context, source Source, sha string) (Snapshot, error) {
	snapshot := Snapshot{SHA: sha}
	entries, err := source.Tree(ctx, sha, m.config.Directory)
	if err != nil {
		return snapshot, err
	}
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
		return !regularFile(entry) || !strings.HasPrefix(entry.Path, m.config.Directory+"/") ||
			!strings.HasSuffix(entry.Path, m.config.Suffix) ||
			m.config.ExcludeSuffix != "" && strings.HasSuffix(entry.Path, m.config.ExcludeSuffix)
	})
	if err := m.cache.prefetch(ctx, source, entries); err != nil {
		return snapshot, err
	}
	for _, entry := range entries {
		lines, err := m.cache.get(ctx, source, entry)
		if err != nil {
			return snapshot, err
		}
		value := float64(lines)
		if snapshot.Value == nil || value > *snapshot.Value || value == *snapshot.Value && entry.Path < snapshot.LargestFile {
			snapshot.Value, snapshot.LargestFile = &value, entry.Path
		}
	}
	return snapshot, nil
}
