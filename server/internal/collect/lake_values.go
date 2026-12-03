package collect

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/operationalvalue"
)

func (l Lake) filterOperationalValues(keep func(string) bool) error {
	if err := operationalvalue.FilterRepositories(l.operationalValuesPath(), keep); err != nil {
		return err
	}
	if err := operationalvalue.FilterCollectionRepositories(filepath.Join(l.ShardDirectory(), "workflow-values-collections.jsonl"), keep); err != nil {
		return err
	}
	// Normalized files are disposable, potentially shared projections, not
	// independent evidence. Drop an affected file as a unit and let compaction
	// regenerate it from the preserved raw sources, rather than editing hashes,
	// metadata, or unrelated records in a published snapshot.
	removed := 0
	for _, directory := range []string{
		l.RunsDirectory(), l.RecordsDirectory(),
		filepath.Join(l.RunsDirectory(), ".payloads"),
		filepath.Join(l.RecordsDirectory(), ".payloads"),
	} {
		count, err := discardWithdrawnDerivedFiles(directory, keep)
		removed += count
		if err != nil {
			return err
		}
	}
	lakeLog.Printf("operational values filtered: derived_files_removed=%d", removed)
	return nil
}

// discardWithdrawnDerivedFiles removes each regular .jsonl file in directory
// that contains an operational value for a repository keep rejects, and
// returns how many files it removed. A missing directory has nothing to drop.
func discardWithdrawnDerivedFiles(directory string, keep func(string) bool) (int, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		discard, err := containsWithdrawnValue(path, keep)
		if err != nil {
			return removed, err
		}
		if !discard {
			continue
		}
		if err := os.Remove(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return removed, fmt.Errorf("remove derived operational values: %w", err)
		}
		removed++
	}
	return removed, nil
}

func containsWithdrawnValue(path string, keep func(string) bool) (bool, error) {
	file, err := os.Open(path) // #nosec G304 -- discovered normalized evidence-lake file.
	if err != nil {
		return false, err
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), 16<<20)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		withdrawn, err := lineWithdrawsValue(scanner.Bytes(), keep)
		if err != nil || withdrawn {
			return withdrawn, err
		}
	}
	return false, scanner.Err()
}

// lineWithdrawsValue reports whether one normalized evidence line is an
// operational value record for a repository keep rejects. Other lines are
// never withdrawn; a malformed value line fails closed.
func lineWithdrawsValue(line []byte, keep func(string) bool) (bool, error) {
	var item struct {
		Kind       string `json:"kind"`
		Collection string `json:"collection"`
		Record     struct {
			RepositoryID string `json:"repositoryId"`
		} `json:"record"`
	}
	if err := json.Unmarshal(line, &item); err != nil {
		lakeLog.Printf("normalized evidence rejected: reason=invalid_json")
		return false, errors.New("invalid normalized evidence while erasing operational values")
	}
	if item.Kind != "record" || item.Collection != "operationalValues" && item.Collection != "workflowValueCollections" {
		return false, nil
	}
	coordinate, found := strings.CutPrefix(item.Record.RepositoryID, "repository:")
	coordinate = strings.ReplaceAll(coordinate, "%2F", "/")
	repository, err := NormalizeRepository(coordinate)
	if !found || err != nil {
		lakeLog.Printf("normalized evidence rejected: reason=invalid_repository")
		return false, errors.New("invalid normalized operational value repository")
	}
	return !keep(repository), nil
}
