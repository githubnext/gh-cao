package simulator

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"time"
)

// The compiler release history is a structural fixture, not a fit to mined
// workflow activity: gh-aw logs carry no release timing. The parameters below
// are rounded priors for a busy tool repository (stable releases every day or
// two, release candidates ahead of most minor versions) and are checked only
// for reproducibility and for matching their own stated family.
const (
	releaseCountMedian   = 180.0 // log-normal median number of listed releases
	releaseCountSigma    = 0.35  // log-normal sigma of the listed release count
	releaseMinCount      = 101   // more than one 100-entry page, so paging is exercised
	releaseMaxCount      = 400
	releaseGapMedianDays = 0.9 // log-normal median spacing between adjacent releases
	releaseGapSigma      = 1.1 // log-normal sigma of the spacing
	releaseMinGap        = 5 * time.Minute
	releaseLeadNoneP     = 0.5 // P(no release candidate is pending after the newest stable)
	releaseMinorRCP      = 0.9 // P(a minor release was preceded by candidates)
	releasePatchRCP      = 0.08
	releaseRCContinueP   = 0.5 // geometric continuation of the candidate count
	releaseMaxRC         = 4
	releasePatchTopMean  = 3 // mean extra patches on an older minor line
	releaseMaxPatchTop   = 12
)

type compilerRelease struct {
	tag         string
	prerelease  bool
	publishedAt time.Time
}

func (r compilerRelease) body() map[string]any {
	if !r.prerelease && r.tag == HistoryLatestCompiler {
		return historyCompilerRelease()
	}
	return map[string]any{
		"tag_name":     r.tag,
		"name":         "Synthetic compiler release",
		"html_url":     "https://github.com/" + historyCompilerRepository + "/releases/tag/" + r.tag,
		"published_at": r.publishedAt.UTC().Format(time.RFC3339),
		"draft":        false, // drafts are visible only to writers, never to read-only installations
		"prerelease":   r.prerelease,
	}
}

// compilerReleaseHistory returns the gh-aw releases newest first, as GitHub
// orders them. The stable fixture release is always listed (after any pending
// release candidates), so "latest" is the first stable entry. It uses its own
// PCG stream, so enabling it leaves every other draw unchanged.
func compilerReleaseHistory(seed int64) []compilerRelease {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x72656c65617365, 0x6c697374)) // #nosec G115,G404 -- reproducible simulation, not security.
	count := int(math.Round(releaseCountMedian * math.Exp(releaseCountSigma*rng.NormFloat64())))
	count = min(max(count, releaseMinCount), releaseMaxCount)

	releases := make([]compilerRelease, 0, count+releaseMaxRC)
	candidates := func(minor, patch int, p float64) {
		if rng.Float64() >= p {
			return
		}
		n := 1
		for n < releaseMaxRC && rng.Float64() < releaseRCContinueP {
			n++
		}
		for i := n; i >= 1; i-- {
			releases = append(releases, compilerRelease{tag: fmt.Sprintf("v0.%d.%d-rc.%d", minor, patch, i), prerelease: true})
		}
	}

	// Release candidates for the next minor line were published after the stable fixture.
	if rng.Float64() >= releaseLeadNoneP {
		candidates(compilerMinor+1, 0, 1)
	}
	latest := len(releases)
	minor, patch := compilerMinor, compilerPatch
	for len(releases) < count+latest && minor >= 0 {
		releases = append(releases, compilerRelease{tag: fmt.Sprintf("v0.%d.%d", minor, patch)})
		rcp := releasePatchRCP
		if patch == 0 {
			rcp = releaseMinorRCP
		}
		candidates(minor, patch, rcp)
		if patch > 0 {
			patch--
			continue
		}
		minor--
		patch = 1
		for patch < releaseMaxPatchTop && rng.Float64() < 1-1.0/(1+releasePatchTopMean) {
			patch++
		}
	}

	// Log-normal spacing anchored at the fixture publication time.
	anchor := historyCompilerPublishedAt
	gaps := make([]time.Duration, len(releases))
	for i := 1; i < len(gaps); i++ {
		days := releaseGapMedianDays * math.Exp(releaseGapSigma*rng.NormFloat64())
		gaps[i] = max(time.Duration(days*float64(24*time.Hour)), releaseMinGap)
	}
	at := anchor
	for i := latest - 1; i >= 0; i-- { // newer than the stable fixture
		at = at.Add(gaps[i+1])
		releases[i].publishedAt = at
	}
	releases[latest].publishedAt = anchor
	at = anchor
	for i := latest + 1; i < len(releases); i++ {
		at = at.Add(-gaps[i])
		releases[i].publishedAt = at
	}
	return releases
}

// serveReleaseList serves GET /repos/github/gh-aw/releases with the GitHub
// default page size of 30, a 100-entry cap, a next Link, and an entity tag.
func (s Scenario) serveReleaseList(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || !validReleaseListQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported release list query")
		return
	}
	releases := compilerReleaseHistory(s.Seed)
	start, end, page, valid := historyPageWithDefault(query, len(releases), 30)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid release pagination")
		return
	}
	rows := make([]map[string]any, 0, end-start)
	for _, release := range releases[start:end] {
		rows = append(rows, release.body())
	}
	if end < len(releases) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic release list")
		return
	}
	writeConditionalJSON(writer, request, body)
}

func validReleaseListQuery(query url.Values) bool {
	for key, values := range query {
		if len(values) != 1 || values[0] == "" || (key != "page" && key != "per_page") {
			return false
		}
	}
	return true
}
