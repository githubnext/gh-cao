package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func printDashboardStartup(output io.Writer, repositories []string, namespace string, window time.Duration) {
	_, _ = io.WriteString(output, formatDashboardStartup(repositories, namespace, window, TerminalColorEnabled(output)))
}

func formatDashboardStartup(repositories []string, namespace string, window time.Duration, styled bool) string {
	palette := newTerminalPalette(styled)
	var output strings.Builder
	output.WriteString(palette.accent("◆ CAO dashboard · " + strings.Join(repositories, ", ")))
	output.WriteString("\n  Last ")
	output.WriteString(formatDashboardWindow(window))
	output.WriteString(" of activity · cached artifacts reused · history backfills in the background\n")
	output.WriteString(palette.dim("  PostgreSQL namespace: " + namespace))
	output.WriteString("\n")
	return output.String()
}

func printDashboardReady(output io.Writer, address string, repositories []string, cache string, options dashboardOptions) {
	_, _ = io.WriteString(output, formatDashboardReady(address, repositories, cache, options, TerminalColorEnabled(output)))
}

func formatDashboardReady(address string, repositories []string, cache string, options dashboardOptions, styled bool) string {
	palette := newTerminalPalette(styled)
	maintenance := "dashboard-confirmed commands execute through the local queue; no terminal prompt"
	if runtime.GOOS == "windows" {
		maintenance = "copy-only on Windows; copy confirmed commands from the dashboard into this terminal"
	}
	var output strings.Builder
	output.WriteString("\n")
	output.WriteString(palette.success("✓ CAO dashboard is ready"))
	output.WriteString("\n  ")
	// Keep this byte-contiguous for launchers that parse the readiness URL.
	output.WriteString(palette.accent("Dashboard: " + address))
	output.WriteString("\n")
	writeDashboardReadyField(&output, palette, "Repositories", strings.Join(repositories, ", "))
	writeDashboardReadyField(&output, palette, "Cache", cache)
	refresh := "every " + formatDashboardRefresh(options.refresh)
	if len(repositories) > 1 || options.uiManaged {
		refresh = formatDashboardRefresh(options.refresh) + " idle per rotation · minimum 2s per repository, plus collection and quota waits"
	}
	writeDashboardReadyField(&output, palette, "Refresh", refresh)
	writeDashboardReadyField(&output, palette, "Session", formatDashboardSession(options.duration)+" · Ctrl+C to stop · cache kept")
	writeDashboardReadyField(&output, palette, "Maintenance", maintenance)
	writeDashboardReadyField(&output, palette, "Ingestion", "resumable history discovery; progress and quota pauses appear in the data tooltip")
	writeDashboardReadyField(&output, palette, "Coverage", "partial recent activity; uncollected evidence is unavailable")
	if options.sessionArchive {
		writeDashboardReadyField(&output, palette, "Session archive",
			fmt.Sprintf("%s (DuckDB %s)", filepath.Join(cache, "session-archive"), options.duckDB))
		output.WriteString(palette.dim("    Query with POST /api/v1/session-archive/query and the dashboard bearer token."))
		output.WriteString("\n")
		output.WriteString(palette.dim("    Archived session content follows the approved policy."))
		output.WriteString("\n")
	}
	output.WriteString("\n")
	return output.String()
}

func writeDashboardReadyField(output *strings.Builder, palette terminalPalette, label, value string) {
	output.WriteString("  ")
	output.WriteString(palette.bold(label + ":"))
	output.WriteString(" ")
	output.WriteString(value)
	output.WriteString("\n")
}

func formatDashboardWindow(value time.Duration) string {
	if value > 0 && value%(24*time.Hour) == 0 {
		return formatDashboardUnit(int64(value/(24*time.Hour)), "day", "days")
	}
	return formatDashboardDuration(value)
}

func formatDashboardRefresh(value time.Duration) string {
	if value > 0 && value%time.Minute == 0 {
		return formatDashboardUnit(int64(value/time.Minute), "min", "min")
	}
	return formatDashboardDuration(value)
}

func formatDashboardSession(value time.Duration) string {
	if value > 0 && value%time.Hour == 0 {
		return formatDashboardUnit(int64(value/time.Hour), "hour", "hours")
	}
	return formatDashboardDuration(value)
}

func formatDashboardDuration(value time.Duration) string {
	if value > 0 && value%time.Hour == 0 {
		return formatDashboardUnit(int64(value/time.Hour), "hour", "hours")
	}
	if value > 0 && value%time.Minute == 0 {
		return formatDashboardUnit(int64(value/time.Minute), "min", "min")
	}
	return value.String()
}

func formatDashboardUnit(value int64, singular, plural string) string {
	unit := plural
	if value == 1 {
		unit = singular
	}
	return fmt.Sprintf("%d %s", value, unit)
}

type dashboardRecoveryAction struct {
	label   string
	command string
}

func formatDashboardEngineSelectionError(selection *dashboardEngineSelectionError, styled bool) string {
	palette := newTerminalPalette(styled)
	var output strings.Builder
	output.WriteString(palette.failure("✗ " + dashboardEngineFailureHeadline(selection)))
	output.WriteString("\n\n")
	output.WriteString("  The dashboard stores data in PostgreSQL, which CAO can run in a local Docker or Podman container.\n")
	for _, failure := range selection.failures {
		_, _ = fmt.Fprintf(&output, "  %-7s %s\n", failure.name, dashboardEngineFailureStatus(failure.state))
	}
	output.WriteString("\n  Fix with one of:\n")
	for _, action := range dashboardEngineRecoveryActions(selection) {
		_, _ = fmt.Fprintf(&output, "    %-25s ", action.label)
		output.WriteString(palette.command(action.command))
		output.WriteString("\n")
	}
	output.WriteString("\n")
	output.WriteString(palette.dim("  Details:"))
	output.WriteString("\n")
	for _, failure := range selection.failures {
		output.WriteString(palette.dim(fmt.Sprintf("    %s: %v", failure.name, failure.err)))
		output.WriteString("\n")
	}
	return strings.TrimSuffix(output.String(), "\n")
}

func dashboardEngineFailureHeadline(selection *dashboardEngineSelectionError) string {
	if selection.selected != "" && len(selection.failures) == 1 {
		switch selection.failures[0].state {
		case dashboardEngineMissing:
			return "Can't start the dashboard: " + selection.selected + " is not installed"
		case dashboardEngineNotRunning:
			return "Can't start the dashboard: " + selection.selected + " is not running"
		default:
			return "Can't start the dashboard: " + selection.selected + " is not usable"
		}
	}
	allMissing := len(selection.failures) > 0
	hasNotRunning := false
	for _, failure := range selection.failures {
		allMissing = allMissing && failure.state == dashboardEngineMissing
		hasNotRunning = hasNotRunning || failure.state == dashboardEngineNotRunning
	}
	if allMissing {
		return "Can't start the dashboard: no container engine is installed"
	}
	if hasNotRunning {
		return "Can't start the dashboard: no container engine is running"
	}
	return "Can't start the dashboard: no usable local container engine"
}

func dashboardEngineFailureStatus(state dashboardEngineState) string {
	switch state {
	case dashboardEngineMissing:
		return "not installed"
	case dashboardEngineNotRunning:
		return "installed, not running"
	default:
		return "installed, unavailable"
	}
}

func dashboardEngineRecoveryActions(selection *dashboardEngineSelectionError) []dashboardRecoveryAction {
	actions := make([]dashboardRecoveryAction, 0, len(selection.failures)+2)
	for _, failure := range selection.failures {
		actions = append(actions, dashboardEngineRecoveryAction(selection.goos, failure))
	}
	if selection.selected != "" {
		alternative := "podman"
		if selection.selected == "podman" {
			alternative = "docker"
		}
		actions = append(actions, dashboardRecoveryAction{
			label:   "Try " + dashboardEngineDisplayName(alternative),
			command: "gh cao dashboard --container-engine " + alternative,
		})
	}
	actions = append(actions, dashboardRecoveryAction{
		label:   "Use your own PostgreSQL",
		command: "gh cao dashboard --postgres-url <url>",
	})
	return actions
}

func dashboardEngineRecoveryAction(goos string, failure dashboardEngineFailure) dashboardRecoveryAction {
	engineName := dashboardEngineDisplayName(failure.name)
	switch failure.state {
	case dashboardEngineMissing:
		switch goos {
		case "windows":
			id := "Docker.DockerDesktop"
			if failure.name == "podman" {
				id = "RedHat.Podman"
			}
			return dashboardRecoveryAction{"Install " + engineName, "winget install --exact --id " + id}
		case "darwin":
			command := "brew install --cask docker-desktop"
			if failure.name == "podman" {
				command = "brew install podman"
			}
			return dashboardRecoveryAction{"Install " + engineName, command}
		case "linux":
			command := "sudo apt install docker.io"
			if failure.name == "podman" {
				command = "sudo apt install podman"
			}
			return dashboardRecoveryAction{"Install " + engineName, command}
		default:
			return dashboardRecoveryAction{"Install " + engineName, failure.name + " --help"}
		}
	case dashboardEngineNotRunning:
		if failure.name == "docker" {
			switch goos {
			case "windows":
				return dashboardRecoveryAction{"Start Docker Desktop", `start "" "C:\Program Files\Docker\Docker\Docker Desktop.exe"`}
			case "darwin":
				return dashboardRecoveryAction{"Start Docker Desktop", "open -a Docker"}
			case "linux":
				return dashboardRecoveryAction{"Start Docker", "sudo systemctl start docker"}
			}
		}
		if failure.name == "podman" && (goos == "windows" || goos == "darwin") {
			return dashboardRecoveryAction{"Start Podman", "podman machine start"}
		}
		return dashboardRecoveryAction{"Check " + engineName, failure.name + " info"}
	default:
		return dashboardRecoveryAction{"Check " + engineName, failure.name + " info"}
	}
}

func dashboardEngineDisplayName(name string) string {
	switch name {
	case "docker":
		return "Docker"
	case "podman":
		return "Podman"
	default:
		return name
	}
}
