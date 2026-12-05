package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// localSecret matches the hex secrets this AppHost generates. Hex keeps the
// values safe to embed in PostgreSQL URLs without escaping and satisfies the
// provision-local runtime password contract.
var localSecret = regexp.MustCompile(`^[a-f0-9]{64}$`)

func randomHex(size int) (string, error) { //nolint:unparam // Callers state each secret length explicitly.
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "", errors.New("generate local secret")
	}
	return hex.EncodeToString(buffer), nil
}

// loadOrCreateSecret returns the secret stored at path, creating it with
// owner-only permissions on first use. A malformed or over-permissive file
// fails closed instead of being silently replaced, because the persistent
// PostgreSQL volume was initialized with the original value.
func loadOrCreateSecret(path string) (string, error) {
	info, err := os.Stat(path)
	switch {
	case err == nil:
		if info.Mode().Perm()&0o077 != 0 {
			return "", fmt.Errorf("%s must not be readable by other users; run chmod 600 on it", path)
		}
		content, readErr := os.ReadFile(path) //nolint:gosec // AppHost-owned secret path under the repository cache.
		if readErr != nil {
			return "", fmt.Errorf("read %s: %w", path, readErr)
		}
		secret := strings.TrimSpace(string(content))
		if !localSecret.MatchString(secret) {
			return "", fmt.Errorf("%s does not contain a 64-character hex secret", path)
		}
		return secret, nil
	case !errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("inspect %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	secret, err := randomHex(32)
	if err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // AppHost-owned secret path under the repository cache.
	if err != nil {
		return "", fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := file.WriteString(secret + "\n"); err != nil {
		_ = file.Close()
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return secret, nil
}
