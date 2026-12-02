package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

const dashboardPostgresImage = "docker.io/library/postgres:16-alpine"
const dashboardPostgresLabel = "io.githubnext.cao.dashboard.postgres"

type dashboardEngine struct {
	name string
	run  func(context.Context, ...string) ([]byte, error)
}

type dashboardEngineState string

const (
	dashboardEngineMissing     dashboardEngineState = "missing"
	dashboardEngineNotRunning  dashboardEngineState = "not-running"
	dashboardEngineUnavailable dashboardEngineState = "unavailable"
)

type dashboardEngineFailure struct {
	name  string
	state dashboardEngineState
	err   error
}

type dashboardEngineCommandError struct {
	engine  string
	command string
	cause   error
}

func (failure *dashboardEngineCommandError) Error() string {
	return fmt.Sprintf("%s %s failed: %v", failure.engine, failure.command, failure.cause)
}

func (failure *dashboardEngineCommandError) Unwrap() error {
	return failure.cause
}

type dashboardEngineSelectionError struct {
	selected string
	goos     string
	failures []dashboardEngineFailure
}

func (failure *dashboardEngineSelectionError) Error() string {
	details := make([]string, 0, len(failure.failures))
	for _, engine := range failure.failures {
		details = append(details, engine.err.Error()+"\n"+
			dashboardEngineHelp(failure.goos, engine.name, engine.state == dashboardEngineMissing))
	}
	if failure.selected != "" {
		alternative := "podman"
		if failure.selected == "podman" {
			alternative = "docker"
		}
		return fmt.Sprintf("%s is not usable for managed PostgreSQL; select --container-engine %s or supply a pre-provisioned --postgres-url: %s\n%s",
			failure.selected, alternative, strings.Join(details, "\n"), dashboardPostgresHelp(failure.goos))
	}
	return fmt.Sprintf("no usable local container engine for managed PostgreSQL: %s\n%s",
		strings.Join(details, "\n"), dashboardPostgresHelp(failure.goos))
}

func (failure *dashboardEngineSelectionError) Unwrap() []error {
	causes := make([]error, 0, len(failure.failures))
	for _, engine := range failure.failures {
		causes = append(causes, engine.err)
	}
	return causes
}

func (failure *dashboardEngineSelectionError) terminalMessage(styled bool) string {
	return formatDashboardEngineSelectionError(failure, styled)
}

type dashboardPostgresState struct {
	Version         int    `json:"version"`
	Engine          string `json:"engine"`
	Owner           string `json:"owner"`
	ContainerID     string `json:"containerId"`
	RuntimePassword string `json:"runtimePassword"`
}

type dashboardPostgresContainer struct {
	ID     string `json:"Id"`
	Config struct {
		Image  string
		Labels map[string]string
	}
	State           struct{ Running bool }
	Mounts          []struct{ Type, Name, Source, Destination string }
	NetworkSettings struct {
		Ports map[string][]struct {
			HostIP   string `json:"HostIp"`
			HostPort string
		}
	}
}

type dashboardEngineOutput struct{ bytes.Buffer }

func (output *dashboardEngineOutput) Write(value []byte) (int, error) {
	if output.Len()+len(value) > 1<<20 {
		return 0, errors.New("container engine output exceeded its 1 MiB budget")
	}
	return output.Buffer.Write(value)
}

func newDashboardEngine(name string) (dashboardEngine, error) {
	binary, err := exec.LookPath(name)
	if err != nil {
		return dashboardEngine{}, fmt.Errorf("%s is not available on PATH: %w", name, err)
	}
	return dashboardEngine{name: name, run: func(ctx context.Context, args ...string) ([]byte, error) {
		var output, diagnostic dashboardEngineOutput
		command := exec.CommandContext(ctx, binary, args...)
		command.Stdout, command.Stderr = &output, &diagnostic
		if err := command.Run(); err != nil {
			return nil, &dashboardEngineCommandError{engine: name, command: args[0], cause: err}
		}
		return output.Bytes(), nil
	}}, nil
}

func dashboardLocalEngineEndpoint(endpoint string) bool {
	if strings.HasPrefix(endpoint, "unix://") || strings.HasPrefix(endpoint, "npipe://") {
		return true
	}
	address, err := url.Parse(endpoint)
	return err == nil && net.ParseIP(address.Hostname()) != nil && net.ParseIP(address.Hostname()).IsLoopback()
}

func (engine dashboardEngine) verifyLocal(ctx context.Context) error {
	if engine.name == "docker" {
		endpoint := os.Getenv("DOCKER_HOST")
		if endpoint == "" || os.Getenv("DOCKER_CONTEXT") != "" {
			content, err := engine.run(ctx, "context", "inspect", "--format", "{{json .Endpoints.docker.Host}}")
			if err != nil {
				return err
			}
			if err := json.Unmarshal(bytes.TrimSpace(content), &endpoint); err != nil {
				return errors.New("docker did not identify its local endpoint")
			}
		}
		if !dashboardLocalEngineEndpoint(endpoint) {
			return errors.New("managed PostgreSQL requires a local Docker endpoint")
		}
	} else {
		if endpoint := os.Getenv("CONTAINER_HOST"); endpoint != "" && !dashboardLocalEngineEndpoint(endpoint) {
			return errors.New("managed PostgreSQL requires a local Podman endpoint")
		}
		content, err := engine.run(ctx, "system", "connection", "list", "--format", "json")
		if err != nil {
			return err
		}
		var connections []struct {
			Name    string
			Default bool
			URI     string
		}
		if err := json.Unmarshal(content, &connections); err != nil {
			return errors.New("podman did not identify its local connections")
		}
		selected := os.Getenv("CONTAINER_CONNECTION")
		if selected != "" && os.Getenv("CONTAINER_HOST") != "" {
			return errors.New("managed PostgreSQL requires an unambiguous local Podman connection")
		}
		found := selected == ""
		for _, connection := range connections {
			if (selected == "" && connection.Default) || (selected != "" && connection.Name == selected) {
				found = true
				if dashboardLocalEngineEndpoint(connection.URI) {
					continue
				}
				return errors.New("managed PostgreSQL cannot use a remote Podman connection")
			}
		}
		if !found {
			return errors.New("the selected Podman connection is unavailable")
		}
	}
	format := "{{.OSType}}"
	if engine.name == "podman" {
		format = "{{.Host.OS}}"
	}
	content, err := engine.run(ctx, "info", "--format", format)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(content)) != "linux" {
		return errors.New("managed PostgreSQL requires a local Linux container engine")
	}
	return nil
}

func validDashboardContainerEngine(name string) bool {
	return name == "docker" || name == "podman"
}

// resolveDashboardContainerEngine applies flag > CAO_CONTAINER_ENGINE > automatic selection.
func resolveDashboardContainerEngine(flag string, changed bool) (string, error) {
	if changed {
		if !validDashboardContainerEngine(flag) {
			return "", errors.New("--container-engine must be docker or podman")
		}
		return flag, nil
	}
	if selected, present := os.LookupEnv("CAO_CONTAINER_ENGINE"); present {
		if !validDashboardContainerEngine(selected) {
			return "", errors.New("CAO_CONTAINER_ENGINE must be docker or podman")
		}
		return selected, nil
	}
	return "", nil
}

func selectDashboardEngine(ctx context.Context, name string) (dashboardEngine, error) {
	if name != "" && !validDashboardContainerEngine(name) {
		return dashboardEngine{}, errors.New("container engine must be docker or podman")
	}
	names := []string{"docker", "podman"}
	if name != "" {
		names = []string{name}
	}
	failures := make([]dashboardEngineFailure, 0, len(names))
	for _, candidate := range names {
		engine, err := newDashboardEngine(candidate)
		if err == nil {
			probe, cancel := context.WithTimeout(ctx, 10*time.Second)
			err = engine.verifyLocal(probe)
			cancel()
		}
		if err == nil {
			return engine, nil
		}
		failures = append(failures, dashboardEngineFailure{
			name: candidate, state: classifyDashboardEngineFailure(err), err: err,
		})
	}
	return dashboardEngine{}, &dashboardEngineSelectionError{
		selected: name,
		goos:     runtime.GOOS,
		failures: failures,
	}
}

func classifyDashboardEngineFailure(err error) dashboardEngineState {
	if errors.Is(err, exec.ErrNotFound) {
		return dashboardEngineMissing
	}
	var command *dashboardEngineCommandError
	if errors.As(err, &command) && command.command == "info" {
		return dashboardEngineNotRunning
	}
	return dashboardEngineUnavailable
}

func dashboardEngineHelp(goos, engine string, missing bool) string {
	var help []string
	if missing {
		switch goos {
		case "windows":
			id := "Docker.DockerDesktop"
			if engine == "podman" {
				id = "RedHat.Podman"
			}
			help = append(help, "Native Windows 11+ route: Windows does not include a Linux container engine. "+
				"Install with WinGet in Command Prompt or PowerShell: winget install --exact --id "+id+
				". If winget is unavailable, update App Installer through Microsoft Store. "+
				"Docker Desktop requires a paid subscription for larger organizations; "+
				"Podman (RedHat.Podman) is a free alternative used with --container-engine podman.")
		case "darwin":
			command := "brew install --cask docker-desktop"
			if engine == "podman" {
				command = "brew install podman"
			}
			help = append(help, "macOS: install with Homebrew: "+command+
				". If brew is unavailable, set up Homebrew using your organization's approved procedure.")
		case "linux":
			if engine == "docker" {
				help = append(help, "Linux: install Docker Engine using your distribution's package manager "+
					"(Debian/Ubuntu: sudo apt update && sudo apt install docker.io). "+
					"For other distributions, follow https://docs.docker.com/engine/install/ "+
					"and use the package-repository instructions, not the convenience script.")
			} else {
				help = append(help, "Linux: install Podman using your distribution's package manager: "+
					"Debian/Ubuntu: sudo apt update && sudo apt install podman; "+
					"Fedora/RHEL: sudo dnf install podman; Arch: sudo pacman -S podman; "+
					"openSUSE: sudo zypper install podman.")
			}
		default:
			help = append(help, "Install "+engine+" using your operating system's package manager.")
		}
		help = append(help, "After installation, reopen the terminal so PATH is refreshed.")
	}
	if engine == "docker" {
		switch goos {
		case "windows":
			help = append(help, "Start Docker Desktop and wait until the engine is ready. "+
				"Use the WSL 2 backend and Linux containers, not Windows containers.")
		case "darwin":
			help = append(help, "Start Docker Desktop and wait until the engine is ready.")
		case "linux":
			help = append(help, "Start Docker Engine (systemd: sudo systemctl start docker) "+
				"and ensure your user has permission to access it; do not run gh cao as root.")
		}
		help = append(help, "Check docker context show and docker info; select a local Linux engine, not a remote context.")
	} else {
		if goos == "windows" || goos == "darwin" {
			help = append(help, "Initialize a local Linux VM with podman machine init (only if none exists), "+
				"then run podman machine start.")
			if goos == "windows" {
				help = append(help, "Use Podman's WSL provider.")
			}
		}
		help = append(help, "Check podman system connection list and podman info; the selected endpoint must be "+
			"unix://, npipe://, or use a numeric loopback address (127.0.0.1 or [::1]). "+
			"Hostnames, including ssh://localhost, are not accepted by the managed PostgreSQL check. "+
			"If a local machine reports localhost, configure its connection to use the numeric loopback address "+
			"while preserving its port, identity and socket path.")
	}
	if goos == "windows" {
		help = append(help, dashboardWindowsWSLHelp())
	}
	return strings.Join(help, "\n")
}

func dashboardWindowsWSLHelp() string {
	return "WSL 2 prerequisite: if missing, install with winget install --exact --id Microsoft.WSL. " +
		"Enable Windows Subsystem for Linux and Virtual Machine Platform in 'Turn Windows features on or off' " +
		"(administrator approval required), enable hardware virtualization in BIOS/UEFI, " +
		"and restart Windows after enabling features."
}

func dashboardPostgresHelp(goos string) string {
	help := "A separate PostgreSQL installation is NOT required with Docker/Podman; gh cao provisions it automatically. " +
		"No dependency installation is performed by this check.\n" +
		"Alternative: install native PostgreSQL using a package manager"
	switch goos {
	case "windows":
		help = "Windows 11+ native route: install Docker Desktop (winget install --exact --id Docker.DockerDesktop) " +
			"or Podman (winget install --exact --id RedHat.Podman), start it, and rerun gh cao dashboard " +
			"from this Command Prompt; both use WSL 2. " +
			"Alternative WSL 2 route (run CAO inside Linux): " +
			"run winget install --exact --id Microsoft.WSL and " +
			"winget install --exact --id Canonical.Ubuntu.2404. " + dashboardWindowsWSLHelp() +
			" Run wsl --set-default-version 2 before launching Ubuntu. " +
			"Inside Ubuntu, run sudo apt update && sudo apt install gh podman, " +
			"authenticate with gh auth login, install the CAO extension with gh extension install githubnext/gh-cao, " +
			"then run gh cao dashboard --container-engine podman " +
			"with your original repository flags from your Linux home directory. " +
			"Inside WSL, use the Linux gh and CAO installed there, not the Windows .exe files.\n" + help
		help += " (Windows 11+: winget install --exact --id PostgreSQL.PostgreSQL.16)"
	case "darwin":
		help += " (macOS: brew install postgresql@16)"
	case "linux":
		help += " (Debian/Ubuntu: sudo apt install postgresql; Fedora/RHEL: sudo dnf install postgresql-server; " +
			"Arch: sudo pacman -S postgresql; openSUSE: sudo zypper install postgresql-server)"
	}
	return help + ", start the database service, and provision the CAO owner/runtime roles before supplying " +
		"--postgres-url or CAO_POSTGRES_URL. Installing PostgreSQL alone does not configure dashboard storage. " +
		"See https://github.com/githubnext/gh-cao/blob/main/server/POSTGRES.md for database provisioning. " +
		"Then rerun gh cao dashboard with your original flags."
}

func dashboardPostgresSecret() (string, error) {
	var value [32]byte
	_, err := rand.Read(value[:])
	return hex.EncodeToString(value[:]), err
}

func readDashboardPostgresState(filename string) (dashboardPostgresState, error) {
	var state dashboardPostgresState
	info, err := os.Lstat(filename)
	if err != nil {
		return state, err
	}
	if !info.Mode().IsRegular() || !dashboardIsPrivate(filename, info) || info.Size() > 4096 {
		return state, errors.New("managed PostgreSQL state must be a private regular file")
	}
	content, err := os.ReadFile(filename)
	if err != nil {
		return state, err
	}
	if json.Unmarshal(content, &state) != nil || state.Version != 1 ||
		len(state.Owner) != 64 || len(state.RuntimePassword) != 64 ||
		state.Engine != "docker" && state.Engine != "podman" {
		return state, errors.New("managed PostgreSQL state is invalid")
	}
	return state, nil
}

func writeDashboardPostgresState(filename string, state dashboardPostgresState) error {
	content, err := json.Marshal(state)
	if err != nil {
		return err
	}
	temporary := filename + ".tmp"
	file, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(temporary) }()
	if err := dashboardSecurePrivate(temporary, false); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, filename)
}

func (engine dashboardEngine) inspectPostgres(ctx context.Context, id string) (dashboardPostgresContainer, error) {
	var value dashboardPostgresContainer
	content, err := engine.run(ctx, "container", "inspect", id)
	if err != nil {
		return value, err
	}
	var containers []dashboardPostgresContainer
	if json.Unmarshal(content, &containers) != nil || len(containers) != 1 || containers[0].ID == "" {
		return value, errors.New("managed PostgreSQL container identity is unavailable")
	}
	return containers[0], nil
}

// dashboardPostgresGOOS selects the managed data layout; tests override it.
var dashboardPostgresGOOS = runtime.GOOS

// dashboardPostgresData identifies where managed PostgreSQL keeps its cluster.
type dashboardPostgresData struct {
	Source string
	Volume bool
}

func dashboardPostgresName(directory string) string {
	digest := sha256.Sum256([]byte(directory))
	return fmt.Sprintf("gh-cao-postgres-%x", digest[:12])
}

// dashboardPostgresDataLocation bind-mounts the cache on POSIX hosts. Windows
// bind mounts cross Docker Desktop/Podman file sharing, which rejects
// PostgreSQL's ownership and 0700 requirements and reports translated sources,
// so Windows uses an owner-labelled engine volume instead.
func dashboardPostgresDataLocation(goos, directory string) dashboardPostgresData {
	if goos == "windows" {
		return dashboardPostgresData{Source: dashboardPostgresName(directory) + "-data", Volume: true}
	}
	return dashboardPostgresData{Source: filepath.Join(directory, "data")}
}

func validateDashboardPostgresOwnership(container dashboardPostgresContainer, state dashboardPostgresState, data dashboardPostgresData) error {
	if container.Config.Labels[dashboardPostgresLabel] != state.Owner || container.Config.Image != dashboardPostgresImage ||
		state.ContainerID != "" && container.ID != state.ContainerID {
		return errors.New("the PostgreSQL container is not owned by this dashboard cache")
	}
	found := false
	for _, mount := range container.Mounts {
		if mount.Destination == "/var/lib/postgresql/data" {
			if data.Volume {
				found = mount.Type == "volume" && mount.Name == data.Source
			} else {
				found = mount.Type == "bind" && filepath.Clean(mount.Source) == filepath.Clean(data.Source)
			}
		}
	}
	if !found {
		return errors.New("managed PostgreSQL requires its private cache bind mount")
	}
	return nil
}

func validateDashboardPostgresContainer(container dashboardPostgresContainer, state dashboardPostgresState, data dashboardPostgresData) (string, error) {
	if err := validateDashboardPostgresOwnership(container, state, data); err != nil {
		return "", err
	}
	ports := container.NetworkSettings.Ports["5432/tcp"]
	if len(ports) != 1 || ports[0].HostIP != "127.0.0.1" {
		return "", errors.New("managed PostgreSQL requires a single loopback port")
	}
	port, err := strconv.ParseUint(ports[0].HostPort, 10, 16)
	if err != nil || port == 0 {
		return "", errors.New("managed PostgreSQL did not publish a valid local port")
	}
	return ports[0].HostPort, nil
}

func startDashboardPostgres(ctx context.Context, engine dashboardEngine, directory string) (string, string, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", "", err
	}
	if info, err := os.Lstat(directory); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", "", errors.New("managed PostgreSQL requires a real private cache directory")
	}
	if err := dashboardSecurePrivate(directory, true); err != nil {
		return "", "", err
	}
	lock := filepath.Join(directory, "setup.lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		return "", "", errors.New("managed PostgreSQL setup is already locked; do not remove another process's lock")
	}
	defer func() { _ = os.Remove(lock) }()
	filename := filepath.Join(directory, "state.json")
	state, err := readDashboardPostgresState(filename)
	if errors.Is(err, os.ErrNotExist) {
		state = dashboardPostgresState{Version: 1, Engine: engine.name}
		state.Owner, err = dashboardPostgresSecret()
		if err == nil {
			state.RuntimePassword, err = dashboardPostgresSecret()
		}
		if err == nil {
			err = writeDashboardPostgresState(filename, state)
		}
	}
	if err != nil {
		return "", "", err
	}
	if state.Engine != engine.name {
		return "", "", errors.New("this dashboard cache belongs to another container engine; select it or use a different --cache-dir")
	}
	passwordFile := filepath.Join(directory, "password")
	if info, err := os.Lstat(passwordFile); err == nil && (!info.Mode().IsRegular() || !dashboardIsPrivate(passwordFile, info)) {
		return "", "", errors.New("managed PostgreSQL credentials must be a private regular file")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}
	adminPassword, err := os.ReadFile(passwordFile)
	if errors.Is(err, os.ErrNotExist) && state.ContainerID == "" {
		secret, secretErr := dashboardPostgresSecret()
		if secretErr != nil {
			return "", "", secretErr
		}
		adminPassword = []byte(secret)
		err = writeDashboardPrivateFile(passwordFile, adminPassword)
	}
	if err != nil || len(adminPassword) != 64 {
		return "", "", errors.New("the managed PostgreSQL administrator credential is unavailable")
	}
	data := dashboardPostgresDataLocation(dashboardPostgresGOOS, directory)
	mount := data.Source + ":/var/lib/postgresql/data"
	if !data.Volume {
		if err := os.MkdirAll(data.Source, 0o700); err != nil {
			return "", "", err
		}
		if info, err := os.Lstat(data.Source); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", "", errors.New("managed PostgreSQL data must be a real cache directory")
		}
		mount += ":Z"
	}
	name := dashboardPostgresName(directory)
	if state.ContainerID == "" {
		// Listing by exact name distinguishes absence from a daemon/permission failure.
		content, err := engine.run(ctx, "container", "ls", "--all", "--filter", "name=^"+name+"$", "--format", "{{.ID}}")
		if err != nil {
			return "", "", err
		}
		if strings.TrimSpace(string(content)) == "" {
			if data.Volume {
				if err := engine.ensureDashboardPostgresVolume(ctx, data.Source, state.Owner); err != nil {
					return "", "", err
				}
			}
			if _, err := engine.run(ctx, "image", "inspect", dashboardPostgresImage); err != nil {
				if _, err := engine.run(ctx, "pull", "--quiet", dashboardPostgresImage); err != nil {
					return "", "", err
				}
			}
			_, err = engine.run(ctx, "run", "--detach", "--name", name,
				"--label", dashboardPostgresLabel+"="+state.Owner,
				"--publish", "127.0.0.1::5432",
				"--volume", mount,
				"--volume", passwordFile+":/run/secrets/postgres:ro,Z",
				"--env", "POSTGRES_DB=cao_dashboard", "--env", "POSTGRES_USER=cao_bootstrap",
				"--env", "POSTGRES_PASSWORD_FILE=/run/secrets/postgres",
				dashboardPostgresImage, "postgres", "-c", "max_locks_per_transaction=512")
			if err != nil {
				return "", "", err
			}
		}
	}
	container, err := engine.inspectPostgres(ctx, name)
	if err != nil {
		return "", "", err
	}
	if err := validateDashboardPostgresOwnership(container, state, data); err != nil {
		return "", "", err
	}
	if !container.State.Running {
		if _, err := engine.run(ctx, "start", container.ID); err != nil {
			return "", "", err
		}
	}
	state.ContainerID = container.ID
	if err := writeDashboardPostgresState(filename, state); err != nil {
		return "", "", err
	}
	ready, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var port string
	for {
		container, err = engine.inspectPostgres(ready, state.ContainerID)
		if err == nil {
			port, err = validateDashboardPostgresContainer(container, state, data)
		}
		if err != nil {
			return "", "", err
		}
		if _, err := engine.run(ready, "exec", state.ContainerID, "pg_isready", "-h", "127.0.0.1", "-U", "cao_bootstrap", "-d", "cao_dashboard"); err == nil {
			break
		}
		select {
		case <-ready.Done():
			return "", "", errors.New("managed PostgreSQL did not become ready before its deadline")
		case <-time.After(250 * time.Millisecond):
		}
	}
	address := &url.URL{Scheme: "postgres", Host: net.JoinHostPort("127.0.0.1", port), Path: "/cao_dashboard"}
	address.User = url.UserPassword("cao_bootstrap", string(adminPassword))
	address.RawQuery = "sslmode=disable"
	return address.String(), state.RuntimePassword, nil
}

// ensureDashboardPostgresVolume creates the owner-labelled data volume, or
// adopts it only when an earlier run from this cache created it.
func (engine dashboardEngine) ensureDashboardPostgresVolume(ctx context.Context, volume, owner string) error {
	content, err := engine.run(ctx, "volume", "ls", "--quiet", "--filter", "name="+volume)
	if err != nil {
		return err
	}
	if !slices.Contains(strings.Fields(string(content)), volume) {
		_, err = engine.run(ctx, "volume", "create", "--label", dashboardPostgresLabel+"="+owner, volume)
		return err
	}
	content, err = engine.run(ctx, "volume", "inspect", "--format", "{{json .Labels}}", volume)
	if err != nil {
		return err
	}
	var labels map[string]string
	if json.Unmarshal(bytes.TrimSpace(content), &labels) != nil || labels[dashboardPostgresLabel] != owner {
		return errors.New("the PostgreSQL data volume is not owned by this dashboard cache")
	}
	return nil
}

func writeDashboardPrivateFile(filename string, content []byte) error {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := dashboardSecurePrivate(filename, false); err != nil {
		_ = file.Close()
		_ = os.Remove(filename)
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}

func preflightDashboardPostgres(ctx context.Context, options *dashboardOptions) error {
	if strings.TrimSpace(options.postgresURL) != "" || options.postgresEngine != nil {
		return nil
	}
	probe, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	engine, err := selectDashboardEngine(probe, options.containerEngine)
	if err != nil {
		return err
	}
	options.postgresEngine = &engine
	return nil
}

func configureDashboardPostgres(ctx context.Context, server, cache, namespace, supplied, engineName string) (string, error) {
	return configureDashboardPostgresPrepared(ctx, server, cache, namespace, supplied, engineName, nil)
}

func configureDashboardPostgresPrepared(ctx context.Context, server, cache, namespace, supplied, engineName string, selected *dashboardEngine) (string, error) {
	if strings.TrimSpace(supplied) != "" {
		return supplied, nil
	}
	setup, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var engine dashboardEngine
	if selected == nil {
		var err error
		engine, err = selectDashboardEngine(setup, engineName)
		if err != nil {
			return "", err
		}
	} else {
		engine = *selected
	}
	directory := filepath.Join(cache, "postgres")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	if info, err := os.Lstat(directory); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("managed PostgreSQL provisioning requires its own cache directory")
	}
	lock := filepath.Join(directory, "provision.lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		return "", errors.New("managed PostgreSQL provisioning is already in progress")
	}
	defer func() { _ = os.Remove(lock) }()
	admin, password, err := startDashboardPostgres(setup, engine, directory)
	if err != nil {
		return "", err
	}
	command := exec.CommandContext(setup, server, "database", "provision-local", "--namespace", namespace)
	command.Env = append(dashboardServerEnvironment(), "CAO_DATABASE_ADMIN_URL="+admin,
		"CAO_LOCAL_POSTGRES_RUNTIME_PASSWORD="+password)
	var diagnostic dashboardEngineOutput
	command.Stderr = &diagnostic
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("cannot provision the managed PostgreSQL runtime: %w: %s", err, strings.TrimSpace(diagnostic.String()))
	}
	address, err := url.Parse(admin)
	if err != nil {
		return "", err
	}
	address.User = url.UserPassword("cao_dashboard_runtime", password)
	parameters := address.Query()
	parameters.Set("search_path", "cao")
	address.RawQuery = parameters.Encode()
	return address.String(), nil
}

func ensureDashboardCacheIgnored(cache string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(root, cache)
	if err != nil || relative == ".." || strings.HasPrefix(filepath.ToSlash(relative), "../") {
		return nil
	}
	if relative == "." {
		return errors.New("--cache-dir must be a dedicated directory, not the working directory")
	}
	pattern := "/" + strings.NewReplacer(`\`, `\\`, " ", `\ `, "[", `\[`, "]", `\]`,
		"*", `\*`, "?", `\?`, "#", `\#`, "!", `\!`).Replace(filepath.ToSlash(relative)) + "/"
	if strings.HasPrefix(filepath.ToSlash(relative), ".github/cao/dashboard/") {
		pattern = "/.github/cao/dashboard/"
	}
	filename := filepath.Join(root, ".gitignore")
	if info, err := os.Lstat(filename); err == nil && !info.Mode().IsRegular() {
		return errors.New("dashboard cache requires a regular .gitignore file")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	content, err := os.ReadFile(filename)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, line := range strings.Split(string(content), "\n") {
		if line == pattern || line == strings.TrimPrefix(pattern, "/") {
			return nil
		}
	}
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString("\n" + pattern + "\n")
	return errors.Join(writeErr, file.Close())
}
