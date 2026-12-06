package topology

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Publisher renders the Container Apps infrastructure into output without
// deploying it. profile is the AppHost CAO_ASPIRE_DEPLOYMENT value.
type Publisher interface {
	Publish(ctx context.Context, output, profile string) error
}

// AspireCLI publishes the Go AppHost with the Aspire CLI. Parameters receive
// placeholders only; reviewed values are supplied by parameters.json.
type AspireCLI struct {
	AppHost     string
	Diagnostics io.Writer
}

const aspirePlaceholder = "PLACEHOLDER"

func (a AspireCLI) Publish(ctx context.Context, output, profile string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if profile != "azure-container-apps" && profile != "full-azure" {
		return fmt.Errorf("unsupported Aspire publish profile: %s", profile)
	}
	if filepath.Base(a.AppHost) != "apphost.go" {
		return fmt.Errorf("aspire publish requires the CAO Go AppHost (apphost.go), got %q", a.AppHost)
	}
	appHost, err := filepath.Abs(a.AppHost)
	if err != nil {
		return err
	}
	if info, err := os.Stat(appHost); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("aspire AppHost must be an existing regular file: %s", appHost)
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return err
	}
	executable, err := exec.LookPath("aspire")
	if err != nil {
		return fmt.Errorf("container apps generation requires the Aspire CLI on PATH: %w; install it from https://aspire.dev/get-started/install-cli/", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "publish", "--apphost", appHost, "-o", output, "--non-interactive", "--nologo")
	command.Dir = filepath.Dir(appHost)
	command.Env = append(os.Environ(), "CAO_ASPIRE_DEPLOYMENT="+profile)
	for _, name := range AppHostParameters {
		command.Env = append(command.Env, "Parameters__"+name+"="+aspirePlaceholder)
	}
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("aspire publish failed for %s: %w\n%s", profile, errors.Join(err, ctx.Err()),
			strings.TrimSpace(strings.Join([]string{stdout.String(), stderr.String()}, "\n")))
	}
	diagnostics := a.Diagnostics
	if diagnostics == nil {
		diagnostics = os.Stderr
	}
	if _, err := stderr.WriteTo(diagnostics); err != nil {
		return fmt.Errorf("write Aspire diagnostics: %w", err)
	}
	return nil
}
