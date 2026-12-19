package simulator

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
)

// The tag list is a structural fixture layered on the compiler release history,
// not a fit to mined workflow activity: gh-aw logs carry no Git tags. Every
// published release has a tag, and a small share of tags (rounded prior for a
// tool repository that occasionally pushes a tag whose release is never
// published) has no release at all, so release lookup by tag must tolerate
// tags that answer 404.
const tagOnlyP = 0.06 // P(an extra tag without a release follows a release tag)

type compilerTag struct {
	name   string
	commit string
}

// compilerTagHistory returns the gh-aw tags newest first. It uses its own PCG
// stream so enabling it leaves every release and run draw unchanged.
func compilerTagHistory(seed int64) []compilerTag {
	releases := compilerReleaseHistory(seed)
	rng := rand.New(rand.NewPCG(uint64(seed)^0x7461676c697374, 0x74616773)) // #nosec G115,G404 -- reproducible simulation, not security.
	tags := make([]compilerTag, 0, len(releases)+len(releases)/10)
	for i, release := range releases {
		tags = append(tags, compilerTag{name: release.tag, commit: tagCommitSHA(seed, release.tag)})
		if rng.Float64() < tagOnlyP {
			name := fmt.Sprintf("build-%d", len(releases)-i)
			tags = append(tags, compilerTag{name: name, commit: tagCommitSHA(seed, name)})
		}
	}
	return tags
}

func tagCommitSHA(seed int64, name string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "simulator/tag/%d/%s", seed, name))
	return hex.EncodeToString(sum[:])[:40]
}

func (t compilerTag) body() map[string]any {
	base := "https://api.github.com/repos/" + historyCompilerRepository
	return map[string]any{
		"name":        t.name,
		"zipball_url": base + "/zipball/refs/tags/" + url.PathEscape(t.name),
		"tarball_url": base + "/tarball/refs/tags/" + url.PathEscape(t.name),
		"commit":      map[string]any{"sha": t.commit, "url": base + "/commits/" + t.commit},
		"node_id":     "REF_" + t.commit[:16],
	}
}

// serveTagList serves GET /repos/github/gh-aw/tags with the GitHub default page
// size of 30, a 100-entry cap, a next Link, and an entity tag. The route is
// time-independent, as is the release list.
func (s Scenario) serveTagList(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || !validReleaseListQuery(query) {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid or unsupported tag list query")
		return
	}
	tags := compilerTagHistory(s.Seed)
	start, end, page, valid := historyPageWithDefault(query, len(tags), 30)
	if !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Invalid tag pagination")
		return
	}
	rows := make([]map[string]any, 0, end-start)
	for _, tag := range tags[start:end] {
		rows = append(rows, tag.body())
	}
	if end < len(tags) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(rows)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic tag list")
		return
	}
	writeConditionalJSON(writer, request, body)
}
