package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ExtensionUpdateStatus is the owning CLI's view of published gh cao releases.
type ExtensionUpdateStatus struct {
	Current         string `json:"current"`
	Channel         string `json:"channel"`
	Latest          string `json:"latest,omitempty"`
	LatestURL       string `json:"latestUrl,omitempty"`
	Prerelease      bool   `json:"prerelease,omitempty"`
	UpdateAvailable bool   `json:"updateAvailable"`
	Updatable       bool   `json:"updatable"`
	Reason          string `json:"reason,omitempty"`
	CheckError      string `json:"checkError,omitempty"`
	CheckedAt       string `json:"checkedAt"`
}

// ExtensionUpdateRequest confirms the release channel and exact version.
type ExtensionUpdateRequest struct {
	Channel string `json:"channel"`
	Version string `json:"version"`
}

// ExtensionUpdateAccepted reports an installed release and pending restart.
type ExtensionUpdateAccepted struct {
	Version    string `json:"version"`
	Restarting bool   `json:"restarting"`
}

func validExtensionChannel(channel string) bool {
	return channel == "latest" || channel == "prerelease"
}

// extensionUpdateAdapter returns the local adapter when the owning CLI
// supports gh cao updates. Hosted deployments never expose this control.
func (a *App) extensionUpdateAdapter(response http.ResponseWriter, request *http.Request) (string, bool) {
	connection := a.operatorConnection()
	if a.oauth != nil || connection == nil || !connection.ExtensionUpdates || !validOperatorAdapterURL(connection.AdapterURL) {
		writeError(request.Context(), response, http.StatusNotFound, "gh cao update control is unavailable")
		return "", false
	}
	return connection.AdapterURL, true
}

// forwardLocalOperator expects a target built from a validated loopback adapter URL.
func forwardLocalOperator(ctx context.Context, method, target string, body []byte) (int, []byte, error) {
	// #nosec G704 -- callers admit only the validated loopback adapter URL.
	forward, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		forward.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	defer client.CloseIdleConnections()
	result, err := client.Do(forward) // #nosec G704 -- the target is the validated loopback adapter.
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = result.Body.Close() }()
	content, err := io.ReadAll(io.LimitReader(result.Body, 64<<10))
	return result.StatusCode, content, err
}

func writeExtensionAdapterError(ctx context.Context, response http.ResponseWriter, status int, content []byte, fallback string) {
	message := strings.TrimSpace(string(content))
	if message == "" || len(message) > 512 {
		message = fallback
	}
	switch status {
	case http.StatusBadRequest, http.StatusConflict, http.StatusServiceUnavailable:
	default:
		status = http.StatusBadGateway
	}
	writeError(ctx, response, status, message)
}

// extensionUpdateStatus asks the owning CLI whether a newer gh cao release is
// published on the selected channel.
func (a *App) extensionUpdateStatus(response http.ResponseWriter, request *http.Request) {
	adapter, ok := a.extensionUpdateAdapter(response, request)
	if !ok {
		return
	}
	channel := request.URL.Query().Get("channel")
	if channel == "" {
		channel = "latest"
	}
	if !validExtensionChannel(channel) {
		writeError(request.Context(), response, http.StatusBadRequest, "channel must be latest or prerelease")
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 45*time.Second)
	defer cancel()
	status, content, err := forwardLocalOperator(ctx, http.MethodGet, adapter+"/extension?channel="+url.QueryEscape(channel), nil)
	if err != nil {
		writeError(request.Context(), response, http.StatusBadGateway, "local gh cao process is unavailable")
		return
	}
	if status != http.StatusOK {
		writeExtensionAdapterError(request.Context(), response, status, content, "gh cao releases could not be checked")
		return
	}
	var result ExtensionUpdateStatus
	if json.Unmarshal(content, &result) != nil {
		writeError(request.Context(), response, http.StatusBadGateway, "local gh cao process returned an invalid update status")
		return
	}
	response.Header().Set("Cache-Control", "no-store")
	writeJSON(response, http.StatusOK, result)
}

// installExtensionUpdate asks the owning CLI to install the confirmed release
// and restart the local dashboard on the same listener.
func (a *App) installExtensionUpdate(response http.ResponseWriter, request *http.Request) {
	adapter, ok := a.extensionUpdateAdapter(response, request)
	if !ok {
		return
	}
	var update ExtensionUpdateRequest
	if json.NewDecoder(http.MaxBytesReader(response, request.Body, 4096)).Decode(&update) != nil ||
		!validExtensionChannel(update.Channel) || update.Version == "" || len(update.Version) > 64 {
		writeError(request.Context(), response, http.StatusBadRequest, "invalid gh cao update request")
		return
	}
	body, err := json.Marshal(update)
	if err != nil {
		writeError(request.Context(), response, http.StatusInternalServerError, "gh cao update request could not be created")
		return
	}
	// Release downloads can outlast the default write timeout.
	_ = http.NewResponseController(response).SetWriteDeadline(time.Now().Add(6 * time.Minute))
	ctx, cancel := context.WithTimeout(request.Context(), 6*time.Minute)
	defer cancel()
	status, content, err := forwardLocalOperator(ctx, http.MethodPost, adapter+"/extension/update", body)
	if err != nil {
		writeError(request.Context(), response, http.StatusBadGateway, "local gh cao process is unavailable")
		return
	}
	if status != http.StatusAccepted {
		writeExtensionAdapterError(request.Context(), response, status, content, "gh cao update failed")
		return
	}
	var accepted ExtensionUpdateAccepted
	if json.Unmarshal(content, &accepted) != nil || accepted.Version == "" {
		writeError(request.Context(), response, http.StatusBadGateway, "local gh cao process returned an invalid update result")
		return
	}
	serverLog.PrintfContext(request.Context(), "gh cao update installed; restart requested")
	response.Header().Set("Cache-Control", "no-store")
	writeJSON(response, http.StatusAccepted, accepted)
}
