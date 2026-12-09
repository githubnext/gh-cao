package simulator

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const historyArtifactStoragePrefix = "/synthetic-artifacts/"

// NewAPIHandlerWithArtifactRedirects opts historical artifact downloads into
// GitHub's two-hop ZIP flow. Mount the returned storage handler at a separate
// numeric-loopback HTTPS origin. Its URLs are synthetic locators, not provider
// signatures; retention still applies at both hops. Storage does not consume
// GitHub quota or share GitHub API fault windows. The ordinary local HTTP
// simulator keeps serving direct ZIPs.
func NewAPIHandlerWithArtifactRedirects(scenario Scenario, timeScale float64, storageOrigin string) (*API, http.Handler, error) {
	origin, err := url.Parse(storageOrigin)
	if err != nil || origin.Scheme != "https" || origin.User != nil || origin.ForceQuery ||
		origin.RawQuery != "" || origin.Fragment != "" || (origin.EscapedPath() != "" && origin.EscapedPath() != "/") ||
		!net.ParseIP(origin.Hostname()).IsLoopback() {
		return nil, nil, errors.New("synthetic artifact storage requires a numeric-loopback HTTPS origin")
	}
	if port, err := strconv.ParseUint(origin.Port(), 10, 16); err != nil || port == 0 {
		return nil, nil, errors.New("synthetic artifact storage requires an explicit port")
	}
	if scenario.History == nil {
		return nil, nil, errors.New("synthetic artifact redirects require scenario history")
	}
	scenario.defaults()
	api, err := newAPIHandler(scenario, timeScale, "https://"+origin.Host)
	if err != nil {
		return nil, nil, err
	}
	storage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.TLS == nil || r.Host != origin.Host {
			writeNotFound(w)
			return
		}
		scenario.serveHistoryArtifactStorage(w, r)
	})
	return api, storage, nil
}

func (s Scenario) serveHistoryArtifactStorage(w http.ResponseWriter, r *http.Request) {
	path, ok := strings.CutPrefix(r.URL.Path, historyArtifactStoragePrefix)
	parts := strings.Split(path, "/")
	if !ok || len(parts) != 3 {
		writeNotFound(w)
		return
	}
	id, ok := strings.CutSuffix(parts[2], ".zip")
	repository := parts[0] + "/" + parts[1]
	_, _, run, found := s.historyRunByID(repository, id)
	if !ok || !found {
		writeNotFound(w)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, expired := s.History.usageArtifactExpiry(run); expired {
		writeHistoryRunsError(w, http.StatusGone, errHistoryArtifactExpired.Error())
		return
	}
	s.serveHistoryUsageZIP(w, r, repository, run, true)
}

func historyArtifactETag(archive []byte) string {
	return fmt.Sprintf(`"%x"`, sha256.Sum256(archive))
}
