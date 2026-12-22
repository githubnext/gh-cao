// Package declaration recognizes explicit native gh-aw work queue settings.
package declaration

import (
	"encoding/json"
	"errors"
	"unicode/utf8"
)

const Path = ".github/workflows/aw.json"
const MaxBytes = 1024 * 1024

// Read extracts only an explicit work_queue object, without interpreting it.
func Read(config []byte) (string, error) {
	if len(config) > MaxBytes || !utf8.Valid(config) {
		return "", errors.New("aw.json failed size or UTF-8 validation")
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(config, &document); err != nil || document == nil {
		return "", errors.New("aw.json must be a JSON object")
	}
	queue, declared := document["work_queue"]
	if !declared {
		return "", nil
	}
	if len(queue) == 0 || queue[0] != '{' {
		return "", errors.New("aw.json work_queue must be a JSON object")
	}
	return string(queue), nil
}
