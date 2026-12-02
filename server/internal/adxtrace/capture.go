package adxtrace

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type candidate struct {
	run, directory, day string
	attempt             int64
}

func sourceFile(root *os.Root, name string, limit int64) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("trace source is not a regular file")
	}
	if info.Size() > limit {
		return nil, errSourceSize
	}
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > limit {
		return nil, errSourceSize
	}
	return content, nil
}

var errSourceSize = errors.New("trace source exceeds eligibility size")

func (w *Worker) Capture(ctx context.Context, repository, logs, shardPrefix string) error {
	return CaptureEvidence(ctx, w.spool.config, repository, logs, shardPrefix, w.now, func(e Evidence, reason string) error {
		return w.spool.admit(ctx, e, reason, e.CapturedAt)
	})
}

// CaptureSession admits an already identity-checked, exact-attempt session.
// The acquisition adapter must verify the adjacent aw_info before this call.
// Approval, redaction, immutable versions and source-gap semantics are shared
// with Capture; no Activity lake or artifact directory is consulted.
func (w *Worker) CaptureSession(ctx context.Context, repository, runID string, attempt int64, completed time.Time, content []byte, gap string) error {
	if !slices.Contains(w.spool.config.Repositories, repository) {
		return nil
	}
	if _, err := strconv.ParseUint(runID, 10, 64); err != nil || runID == "0" || attempt <= 0 || completed.IsZero() {
		return errors.New("native trace admission requires exact completed-run identity")
	}
	switch gap {
	case "", "missing-session", "ambiguous-session", "artifact-identity-gap":
	default:
		return errors.New("invalid native trace source-gap classification")
	}
	at := w.now()
	c := candidate{run: runID, attempt: attempt, day: completed.UTC().Format(time.DateOnly)}
	e := Evidence{ID: digest([]byte(fmt.Sprintf("%s\x00%s\x00%d", repository, runID, attempt))),
		Repository: repository, RunID: runID, Attempt: attempt, Day: c.day, CapturedAt: at,
		PolicyDigest: policyDigest(w.spool.config.Policy)}
	if gap == "" {
		if int64(len(content)) > w.spool.config.MaxTraceBytes {
			gap = "size-exclusion"
		} else {
			e, gap = projectCandidate(w.spool.config, repository, c, content, at, e)
		}
	}
	return w.spool.admit(ctx, e, gap, at)
}

// CaptureEvidence shares the authorized acquisition and artifact identity checks
// with independently configured destinations. The callback must durably admit.
func CaptureEvidence(ctx context.Context, config Config, repository, logs, shardPrefix string, now func() time.Time, admit func(Evidence, string) error) error {
	if !slices.Contains(config.Repositories, repository) {
		return nil // An explicitly narrower export scope does not widen collection.
	}
	shards, err := os.OpenRoot(filepath.Dir(shardPrefix))
	if err != nil {
		return err
	}
	defer func() { _ = shards.Close() }()
	entries, err := fs.ReadDir(shards.FS(), ".")
	if err != nil {
		return err
	}
	candidates := map[string]candidate{}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), filepath.Base(shardPrefix)) || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		file, err := shards.Open(entry.Name())
		if err != nil {
			return err
		}
		err = readCandidates(ctx, file, repository, logs, candidates, config.MaxEntries)
		_ = file.Close()
		if err != nil {
			return err
		}
	}
	root, err := os.OpenRoot(logs)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	keys := make([]string, 0, len(candidates))
	for key := range candidates {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	reasons := map[string]int{}
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return err
		}
		e, reason, err := captureCandidate(config, root, repository, candidates[key], now())
		if err != nil {
			return err
		}
		if err := admit(e, reason); err != nil {
			return err
		}
		reasons[reason]++
	}
	cacheLog.Printf("captured trace evidence: candidates=%d projected=%d excluded=%d", len(keys), reasons[""], len(keys)-reasons[""])
	return nil
}

// captureCandidate classifies one candidate run. A non-empty reason marks an
// evidence record that carries identity only; err is reserved for I/O failures.
func captureCandidate(config Config, root *os.Root, repository string, c candidate, at time.Time) (Evidence, string, error) {
	placeholder := Evidence{ID: digest([]byte(repository + "\x00" + c.run + "\x00" + strconv.FormatInt(c.attempt, 10))),
		Repository: repository, RunID: c.run, Attempt: c.attempt, Day: c.day, CapturedAt: at,
		PolicyDigest: policyDigest(config.Policy)}
	path, info, reason, err := artifactPath(root, c.directory)
	if err != nil {
		return Evidence{}, "", err
	}
	if reason == "" && (scalar(info["run_id"]) != c.run ||
		scalar(info["run_attempt"]) != strconv.FormatInt(c.attempt, 10) ||
		strings.ToLower(scalar(info["repository"])) != repository) {
		reason = "artifact-identity-gap"
	}
	if reason != "" {
		return placeholder, reason, nil
	}
	content, err := sourceFile(root, path, config.MaxTraceBytes)
	switch {
	case errors.Is(err, errSourceSize):
		return placeholder, "size-exclusion", nil
	case err != nil:
		return Evidence{}, "", err
	}
	e, reason := projectCandidate(config, repository, c, content, at, placeholder)
	return e, reason, nil
}

func projectCandidate(config Config, repository string, c candidate, content []byte, at time.Time, placeholder Evidence) (Evidence, string) {
	e, err := Project(config, repository, c.run, c.day, c.attempt, content, at)
	if err != nil {
		return placeholder, "invalid-source"
	}
	return e, ""
}

func readCandidates(ctx context.Context, reader io.Reader, repository, logs string, out map[string]candidate, limit int) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 32<<20)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var item struct {
			Kind string         `json:"kind"`
			Run  map[string]any `json:"run"`
		}
		// Shards carry additional envelope fields not part of trace capture.
		decoder := json.NewDecoder(strings.NewReader(scanner.Text()))
		decoder.UseNumber()
		if err := decoder.Decode(&item); err != nil {
			return errors.New("invalid collection shard for trace frame")
		}
		key, value, ok, err := parseRunCandidate(item.Kind, item.Run, repository, logs)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		stored, err := mergeCandidate(out, key, value)
		if err != nil {
			return err
		}
		if stored && len(out) > limit {
			cacheLog.Printf("trace candidates rejected: reason=capacity limit=%d", limit)
			return ErrCapacity
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	cacheLog.Printf("read trace candidates: candidates=%d", len(out))
	return nil
}

// parseRunCandidate validates one collection shard record and derives its
// candidate key. ok is false for records that are not completed runs.
func parseRunCandidate(kind string, r map[string]any, repository, logs string) (key string, c candidate, ok bool, err error) {
	if kind != "run" || scalar(r["status"]) != "completed" {
		return "", candidate{}, false, nil
	}
	repo := strings.ToLower(scalar(r["repository"]))
	if !strings.Contains(repo, "/") {
		repo = strings.ToLower(scalar(r["organization"])) + "/" + repo
	}
	if repo != repository {
		return "", candidate{}, false, errors.New("out-of-scope run in trace frame")
	}
	id := scalar(r["run_id"])
	if id == "" {
		id = scalar(r["database_id"])
	}
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		return "", candidate{}, false, errors.New("invalid trace run identity")
	}
	attempt, err := strconv.ParseInt(scalar(r["run_attempt"]), 10, 64)
	if err != nil || attempt < 1 {
		return "", candidate{}, false, errors.New("trace frame requires an exact run attempt")
	}
	completed := scalar(r["completed_at"])
	if completed == "" {
		completed = scalar(r["updated_at"])
	}
	closed, err := time.Parse(time.RFC3339Nano, completed)
	if err != nil {
		return "", candidate{}, false, errors.New("trace frame requires a recorded completed-run timestamp")
	}
	directory := "run-" + id
	if location, present := r["logs_path"]; present {
		value, ok := location.(string)
		if !ok || strings.TrimSpace(value) == "" {
			return "", candidate{}, false, errors.New("invalid trace source directory")
		}
		directory = value
		if filepath.IsAbs(directory) {
			directory, err = filepath.Rel(logs, directory)
			if err != nil {
				return "", candidate{}, false, err
			}
		}
	}
	directory = filepath.Clean(directory)
	if directory == ".." || strings.HasPrefix(directory, ".."+string(filepath.Separator)) {
		directory = ""
	}
	key = id + ":" + strconv.FormatInt(attempt, 10)
	return key, candidate{id, directory, closed.UTC().Format(time.DateOnly), attempt}, true, nil
}

// mergeCandidate reconciles a repeated run attempt with the candidate already
// recorded for key. stored reports whether out now holds value; a candidate
// without a source directory never replaces one that has it, and two distinct
// source directories for one attempt are ambiguous.
func mergeCandidate(out map[string]candidate, key string, value candidate) (stored bool, err error) {
	if old, ok := out[key]; ok && old != value {
		if old.directory != "" && value.directory == "" {
			return false, nil
		}
		if old.directory == value.directory && old.day == value.day {
			return false, nil
		}
		if old.directory != "" && value.directory != "" {
			cacheLog.Printf("trace candidates rejected: reason=ambiguous_attempt")
			return false, errors.New("ambiguous run attempt in trace frame")
		}
	}
	out[key] = value
	return true, nil
}

func artifactPath(root *os.Root, directory string) (string, map[string]any, string, error) {
	if directory == "" {
		return "", nil, "artifact-directory-gap", nil
	}
	entries, err := fs.ReadDir(root.FS(), filepath.ToSlash(directory))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil, "artifact-unavailable", nil
	}
	if err != nil {
		return "", nil, "", err
	}
	var paths []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return "", nil, "artifact-symlink", nil
		}
		if !entry.IsDir() && entry.Name() == "aw_session.jsonl" {
			paths = append(paths, filepath.Join(directory, entry.Name()))
		} else if entry.IsDir() && (entry.Name() == "usage" || strings.HasSuffix(entry.Name(), "-usage")) {
			candidate := filepath.Join(directory, entry.Name(), "aw_session.jsonl")
			if _, err := root.Stat(candidate); err == nil {
				paths = append(paths, candidate)
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", nil, "", err
			}
		}
	}
	if len(paths) != 1 {
		return "", nil, "artifact-unavailable-or-ambiguous", nil
	}
	var info map[string]any
	for _, location := range []string{filepath.Join(filepath.Dir(paths[0]), "aw_info.json"), filepath.Join(directory, "aw_info.json")} {
		content, err := sourceFile(root, location, 1<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, "", err
		}
		if err := decode(content, &info); err != nil {
			//nolint:nilerr // Invalid evidence is a durable source gap, not a service failure.
			return "", nil, "artifact-identity-gap", nil
		}

		return paths[0], info, "", nil
	}
	return "", nil, "artifact-identity-gap", nil
}
