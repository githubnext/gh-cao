package collect

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/logger"
)

var inventoryLog = logger.New("cao:collect:lake-inventory")

func (l Lake) forgetInventoryRepository(repository string) error {
	content, err := os.ReadFile(l.InventoryPath()) // #nosec G304 -- fixed evidence-lake inventory path.
	if errors.Is(err, os.ErrNotExist) {
		inventoryLog.Printf("inventory forget skipped: reason=no_inventory")
		return nil
	}
	if err != nil {
		return err
	}
	updated, removed, err := removeInventoryRepository(content, repository)
	if err != nil {
		inventoryLog.Printf("inventory forget rejected: reason=invalid_inventory")
		return err
	}
	if removed == 0 {
		inventoryLog.Printf("inventory forget skipped: reason=repository_absent")
		return nil
	}
	if err := WriteFileAtomic(l.InventoryPath(), updated); err != nil {
		return err
	}
	inventoryLog.Printf("inventory forgot repository rows: removed=%d", removed)
	return nil
}

// removeInventoryRepository drops every repository and workflow row owned by
// repository from the inventory document and reports how many rows were
// removed. Each source may be a bare row array or an envelope with a rows array.
func removeInventoryRepository(content []byte, repository string) ([]byte, int, error) {
	var sources map[string]json.RawMessage
	if err := json.Unmarshal(content, &sources); err != nil {
		return nil, 0, err
	}
	removed := 0
	for _, name := range []string{"repositories", "workflows"} {
		raw, exists := sources[name]
		if !exists {
			continue
		}
		var envelope map[string]json.RawMessage
		var rows []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &rows); err != nil {
			if err := json.Unmarshal(raw, &envelope); err != nil {
				return nil, 0, err
			}
			if err := json.Unmarshal(envelope["rows"], &rows); err != nil {
				return nil, 0, err
			}
		}
		kept := make([]map[string]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			var owner, repo string
			if err := json.Unmarshal(row["organization"], &owner); err != nil {
				return nil, 0, err
			}
			if err := json.Unmarshal(row["repository"], &repo); err != nil {
				return nil, 0, err
			}
			if strings.EqualFold(strings.TrimSpace(owner)+"/"+strings.TrimSpace(repo), repository) {
				removed++
				continue
			}
			kept = append(kept, row)
		}
		raw, err := json.Marshal(kept)
		if err != nil {
			return nil, 0, err
		}
		if envelope != nil {
			envelope["rows"] = raw
			raw, err = json.Marshal(envelope)
			if err != nil {
				return nil, 0, err
			}
		}
		sources[name] = raw
	}
	if removed == 0 {
		return content, 0, nil
	}
	updated, err := json.Marshal(sources)
	if err != nil {
		return nil, 0, err
	}
	return updated, removed, nil
}
