package cli

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
)

// dashboardAccessTokenEnvironment carries the loopback access token to the
// server child and across an in-place restart, keeping it out of argv.
const dashboardAccessTokenEnvironment = "CAO_DASHBOARD_ACCESS_TOKEN"

// dashboardRestart asks the dashboard command to replace this process with
// the freshly installed release while keeping the listener and access token,
// so open browser tabs reconnect without signing in again.
type dashboardRestart struct {
	executable  string
	listen      string
	accessToken string
}

func (r *dashboardRestart) Error() string {
	return "the local dashboard is restarting after a gh cao update"
}

// dashboardAccessToken reuses a token inherited from a restart, removing it
// from this process environment, or creates a fresh capability.
func dashboardAccessToken() (string, error) {
	if token := os.Getenv(dashboardAccessTokenEnvironment); len(token) >= 32 {
		_ = os.Unsetenv(dashboardAccessTokenEnvironment)
		return token, nil
	}
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("create dashboard access token: %w", err)
	}
	return hex.EncodeToString(data), nil
}

// dashboardRestartArguments rebuilds argv for the new binary, pinning the
// previously bound listener so the dashboard URL stays stable.
func dashboardRestartArguments(executable string, args []string, listen string) []string {
	return append(append([]string{executable}, slices.Clone(args)...), "--listen", listen)
}

func dashboardRestartEnvironment(environment []string, token string) []string {
	result := slices.DeleteFunc(slices.Clone(environment), func(value string) bool {
		return len(value) > len(dashboardAccessTokenEnvironment) && value[:len(dashboardAccessTokenEnvironment)+1] == dashboardAccessTokenEnvironment+"="
	})
	return append(result, dashboardAccessTokenEnvironment+"="+token)
}
