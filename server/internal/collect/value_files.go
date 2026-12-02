package collect

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"

	"github.com/githubnext/gh-cao/server/internal/logger"
)

const localValueLockName = "value-local"

var (
	ErrLocalValueBusy = errors.New("a local Value computation is already running")

	errLocalValueNotBounded = errors.New("local Value input is not a bounded regular file")
	errLocalValueGrew       = errors.New("local Value input grew beyond its byte budget")

	valueFilesLog = logger.New("cao:collect:value-files")
)

// checkLocalValueFile admits only regular files within the byte budget so a
// symlink, directory, or oversized file is never opened.
func checkLocalValueFile(info fs.FileInfo, maxBytes int64) error {
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		valueFilesLog.Printf("local value input rejected: regular=%t size=%d max=%d", info.Mode().IsRegular(), info.Size(), maxBytes)
		return errLocalValueNotBounded
	}
	return nil
}

// readLocalValueBounded reads at most maxBytes from reader and fails when the
// source holds more, which detects a file that grew after it was checked.
func readLocalValueBounded(reader io.Reader, maxBytes int64) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > maxBytes {
		valueFilesLog.Printf("local value input grew beyond budget: max=%d", maxBytes)
		return nil, errLocalValueGrew
	}
	return content, nil
}

func readLocalValueFile(ctx context.Context, path string, maxBytes int64) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if err := checkLocalValueFile(info, maxBytes); err != nil {
		return nil, err
	}
	file, err := os.Open(path) // #nosec G304 -- confined snapshot or private output path, size checked before reading.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	content, err := readLocalValueBounded(file, maxBytes)
	if err != nil {
		return nil, err
	}
	return content, ctx.Err()
}
