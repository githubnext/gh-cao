package topology

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const deploymentTemplate = "deploy.bicep"

var aspireDeploymentModules = []string{
	"aspire/main.bicep",
	"aspire/db-provision/db-provision.bicep",
	"aspire/dashboard/dashboard.bicep",
	"aspire/collector/collector.bicep",
	"aspire/backfill/backfill.bicep",
}

var bicepParameterPattern = regexp.MustCompile(`(?m)^param\s+([A-Za-z_][A-Za-z0-9_]*)\b`)

func validAspirePath(name string) bool {
	return strings.HasPrefix(name, "aspire/") && fs.ValidPath(name) && path.Clean(name) == name && !strings.Contains(name, "\\")
}

// hashAspire records every published aspire/** file. Symlinks and other
// non-regular entries are rejected so the reviewed bundle is self-contained.
func hashAspire(ctx context.Context, directory string) (map[string]string, error) {
	hashes := map[string]string{}
	root := filepath.Join(directory, "aspire")
	if info, err := os.Lstat(root); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("aspire publish did not produce an aspire directory")
	}
	err := filepath.WalkDir(root, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		relative, err := filepath.Rel(directory, filename)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() || !validAspirePath(name) {
			return fmt.Errorf("aspire publish produced a non-regular or unsupported entry: %s", name)
		}
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(content)
		hashes[name] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := requireAspireModules(hashes); err != nil {
		return nil, err
	}
	return hashes, nil
}

// readAspireManifest reads the recorded aspire/** digests from manifest.json.
func readAspireManifest(directory string) (map[string]string, error) {
	filename := filepath.Join(directory, "manifest.json")
	info, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return nil, fmt.Errorf("manifest.json must be a regular file at most 4 MiB")
	}
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Aspire map[string]string `json:"aspire"`
	}
	if err := json.Unmarshal(content, &manifest); err != nil {
		return nil, fmt.Errorf("invalid manifest.json: %w", err)
	}
	for name, digest := range manifest.Aspire {
		if !validAspirePath(name) || !match(`^[a-f0-9]{64}$`, digest) {
			return nil, fmt.Errorf("invalid aspire manifest entry: %s", name)
		}
	}
	if err := requireAspireModules(manifest.Aspire); err != nil {
		return nil, err
	}
	return manifest.Aspire, nil
}

func requireAspireModules(hashes map[string]string) error {
	for _, name := range aspireDeploymentModules {
		if _, exists := hashes[name]; !exists {
			return fmt.Errorf("aspire publication is missing %s", name)
		}
	}
	return nil
}

// The composition template owns the reviewed parameter surface. Bicep checks
// the bindings from this surface to the separately published modules.
func verifyDeploymentParameters(template, parameters []byte) error {
	declared := map[string]bool{}
	for _, match := range bicepParameterPattern.FindAllSubmatch(template, -1) {
		declared[string(match[1])] = true
	}
	var document struct {
		Parameters map[string]json.RawMessage `json:"parameters"`
	}
	if err := json.Unmarshal(parameters, &document); err != nil {
		return err
	}
	unknown := []string{}
	for name := range document.Parameters {
		if !declared[name] {
			unknown = append(unknown, name)
		}
	}
	slices.Sort(unknown)
	if len(unknown) > 0 {
		return fmt.Errorf("parameters.json names parameters not declared by %s: %s", deploymentTemplate, strings.Join(unknown, ", "))
	}
	return nil
}
