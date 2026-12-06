// Command generate-assets compiles the compact Azure parameter contract for offline native CLI use.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// generate compiles the compact profile parameter contract. Container Apps
// templates are produced at generation time by `aspire publish`, and their
// requirement contract is defined in Go (parameters.go).
func generate() error {
	return compileCompact()
}

func compileCompact() error {
	return compileContract("assets/compact/main.generated.json", map[string]string{
		"main.bicep":              "assets/compact/main.bicep",
		"postgres.bicep":          "assets/compact/postgres.bicep",
		"vm-host.bicep":           "assets/azure/host.bicep",
		"host-init.yaml":          "assets/azure/host-init.yaml",
		"host-init-postgres.yaml": "assets/azure/host-init-postgres.yaml",
	})
}

func compileContract(destination string, sources map[string]string) (err error) {
	stage, err := os.MkdirTemp(".", ".cao-topology-contract-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()
	for target, source := range sources {
		content, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, target), content, 0o600); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "bicep", "build", filepath.Join(stage, "main.bicep"), "--no-restore", "--stdout")
	command.Stderr = os.Stderr
	content, err := command.Output()
	if err != nil {
		return fmt.Errorf("compile %s Azure parameter contract with official Bicep CLI: %w", destination, err)
	}
	if !json.Valid(content) {
		return fmt.Errorf("bicep compiler returned invalid ARM JSON")
	}
	return os.WriteFile(destination, content, 0o644)
}
