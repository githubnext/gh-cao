package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtensionUpdateForwardsToNativeAdapter(t *testing.T) {
	adapterPrefix := "/" + strings.Repeat("c", 48)
	var installed ExtensionUpdateRequest
	installStatus := http.StatusAccepted
	adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == adapterPrefix+"/extension":
			_ = json.NewEncoder(w).Encode(ExtensionUpdateStatus{
				Current: "v0.2.5", Channel: r.URL.Query().Get("channel"), Latest: "v0.2.14",
				UpdateAvailable: true, Updatable: true, CheckedAt: "2026-01-01T00:00:00Z",
			})
		case r.Method == http.MethodPost && r.URL.Path == adapterPrefix+"/extension/update":
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &installed)
			if installStatus != http.StatusAccepted {
				http.Error(w, "the installed gh cao extension is already up to date", installStatus)
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"version":"v0.2.14","restarting":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer adapter.Close()
	check := func(app *App, query string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		app.extensionUpdateStatus(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/extension/update"+query, nil))
		return response
	}
	install := func(app *App, body string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		app.installExtensionUpdate(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/extension/update", strings.NewReader(body)))
		return response
	}
	disabled := &App{config: Config{OperatorActions: &LocalOperatorConfig{AdapterURL: adapter.URL + adapterPrefix}}}
	if response := check(disabled, ""); response.Code != http.StatusNotFound {
		t.Fatalf("adapter without update support status = %d", response.Code)
	}
	unsafe := &App{config: Config{OperatorActions: &LocalOperatorConfig{AdapterURL: "http://example.com" + adapterPrefix, ExtensionUpdates: true}}}
	if response := install(unsafe, `{"channel":"latest","version":"v0.2.14"}`); response.Code != http.StatusNotFound || installed.Version != "" {
		t.Fatalf("non-loopback adapter status = %d installed = %#v", response.Code, installed)
	}
	app := &App{config: Config{OperatorActions: &LocalOperatorConfig{AdapterURL: adapter.URL + adapterPrefix, ExtensionUpdates: true}}}
	if response := check(app, "?channel=nightly"); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid channel status = %d", response.Code)
	}
	response := check(app, "?channel=prerelease")
	var status ExtensionUpdateStatus
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &status) != nil ||
		status.Channel != "prerelease" || !status.UpdateAvailable || status.Latest != "v0.2.14" {
		t.Fatalf("status = %d body = %s", response.Code, response.Body)
	}
	if response := install(app, `{"channel":"latest"}`); response.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed version status = %d", response.Code)
	}
	if response := install(app, `{"channel":"prerelease","version":"v0.2.14"}`); response.Code != http.StatusAccepted ||
		installed != (ExtensionUpdateRequest{Channel: "prerelease", Version: "v0.2.14"}) ||
		!strings.Contains(response.Body.String(), `"restarting":true`) {
		t.Fatalf("install status = %d installed = %#v body = %s", response.Code, installed, response.Body)
	}
	installStatus = http.StatusConflict
	if response := install(app, `{"channel":"latest","version":"v0.2.14"}`); response.Code != http.StatusConflict ||
		!strings.Contains(response.Body.String(), "already up to date") {
		t.Fatalf("conflict status = %d body = %s", response.Code, response.Body)
	}
}
