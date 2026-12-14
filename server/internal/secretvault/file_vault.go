package secretvault

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ReadFile reads a bounded secret file from a confined parent directory using
// os.OpenRoot.
//
// Confinement invariants:
//   - The parent directory must exist and (on POSIX systems) must either not
//     be group- or world-writable (mode & 0o022 == 0) or reside on a read-only
//     filesystem mount (EROFS, such as Kubernetes read-only Secret/Projected
//     tmpfs mounts), blocking writable shared scratch dirs such as /tmp.
//   - Opening through os.OpenRoot permits atomic intra-directory projections
//     (such as Kubernetes Secret ..data/<key> symlinks) while rejecting any
//     symlink or path traversal that escapes the mount directory.
//   - The target must be a regular non-empty file of at most MaxSecretBytes
//     whose POSIX permissions grant neither group write nor any world access
//     (mode & 0o027 == 0, accepting 0400, 0440, and 0600).
func ReadFile(path string) ([]byte, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" || strings.ContainsRune(trimmed, 0) {
		return nil, errors.New("invalid secret file path")
	}
	cleaned := filepath.Clean(trimmed)
	dir := filepath.Dir(cleaned)
	base := filepath.Base(cleaned)
	if base == "" || base == "." || base == ".." || base == string(filepath.Separator) {
		return nil, errors.New("invalid secret file path")
	}
	data, found, err := readFromRoot(dir, base, true)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("secret file does not exist")
	}
	return data, nil
}

// ValidateFile verifies that path satisfies ReadFile's confinement, regular
// file, size, and permission invariants without retaining the secret bytes.
func ValidateFile(path string) error {
	data, err := ReadFile(path)
	Wipe(data)
	return err
}

// ReadFromDir reads an optional secret named fileName inside a confined vault
// directory (such as CAO_SECRET_VAULT_DIR or systemd CREDENTIALS_DIRECTORY).
// If the directory itself is missing, unreadable, or insecurely permissioned,
// an error is returned; if the directory is valid and confined but fileName is
// absent, (nil, false, nil) is returned.
func ReadFromDir(dir, fileName string) ([]byte, bool, error) {
	trimmedDir := strings.TrimSpace(dir)
	name := strings.TrimSpace(fileName)
	if trimmedDir == "" || strings.ContainsRune(trimmedDir, 0) {
		return nil, false, errors.New("invalid secret vault directory")
	}
	if name == "" || strings.ContainsRune(name, 0) ||
		name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) {
		return nil, false, errors.New("invalid secret file name")
	}
	return readFromRoot(filepath.Clean(trimmedDir), name, false)
}

// HasFileInDir reports whether fileName exists inside dir using os.OpenRoot
// confinement without path traversal.
func HasFileInDir(dir, fileName string) bool {
	trimmedDir := strings.TrimSpace(dir)
	name := strings.TrimSpace(fileName)
	if trimmedDir == "" || strings.ContainsRune(trimmedDir, 0) ||
		name == "" || strings.ContainsRune(name, 0) ||
		name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return false
	}
	root, err := os.OpenRoot(filepath.Clean(trimmedDir))
	if err != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	_, err = root.Stat(name)
	return err == nil
}

// ValidateDir verifies that dir exists and satisfies secret vault directory
// confinement invariants.
func ValidateDir(dir string) error {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" || strings.ContainsRune(trimmed, 0) {
		return errors.New("invalid secret vault directory")
	}
	root, err := openConfinedRoot(filepath.Clean(trimmed))
	if err != nil {
		return err
	}
	return root.Close()
}

func openConfinedRoot(dir string) (*os.Root, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.New("cannot open secret vault directory")
	}
	info, err := root.Stat(".")
	if err != nil || !info.IsDir() {
		_ = root.Close()
		return nil, errors.New("invalid secret vault directory")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o022 != 0 && !isReadOnlyFilesystem(dir) {
		_ = root.Close()
		return nil, errors.New("secret vault directory must not be group- or world-writable")
	}
	return root, nil
}

func readFromRoot(dir, name string, requireFile bool) ([]byte, bool, error) {
	root, err := openConfinedRoot(dir)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = root.Close() }()

	file, err := root.Open(name)
	if err != nil {
		if !requireFile && errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, errors.New("secret file does not exist")
		}
		return nil, false, errors.New("cannot open secret file")
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return nil, false, errors.New("cannot inspect secret file")
	}
	if !info.Mode().IsRegular() {
		return nil, false, errors.New("secret file must be a regular file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o027 != 0 {
		return nil, false, fmt.Errorf("secret file permissions %04o are too permissive; group-write and world access are forbidden", info.Mode().Perm())
	}
	if info.Size() <= 0 {
		return nil, false, errors.New("secret file is empty")
	}
	if info.Size() > MaxSecretBytes {
		return nil, false, errors.New("secret file exceeds 64 KiB limit")
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxSecretBytes+1))
	if err != nil {
		return nil, false, errors.New("cannot read secret file")
	}
	if len(data) == 0 || len(data) > MaxSecretBytes {
		Wipe(data)
		return nil, false, errors.New("secret file size is out of bounds")
	}
	return data, true, nil
}
