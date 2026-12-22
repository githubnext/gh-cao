package simulator

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// Prior model for the files of a synthetic safe-output pull request. The
// mined gh-aw run artifacts record the creation of a pull request but no diff
// statistics, so these parameters are an UNFITTED prior (0 observed pull
// requests in the 2026-12-22 to 2026-12-23 window), not a fitted result. They
// keep the pull request size heavy-tailed, as agent-authored diffs are: a
// log-normal file count with median 3.5 (so p5=1, p50=3-4, p95=18) and
// log-normal per-file line counts. One shared PR-level latent draw correlates
// the file count with per-file line counts. Refit when diff evidence exists.
const (
	historyPullFilesMu      = 1.25 // ln(3.5)
	historyPullFilesSigma   = 1.0
	historyPullFilesLoading = 0.6 // share of the count's latent shared with line sizes
	// GitHub lists at most 3000 files for a pull request.
	historyPullFilesMax = 3000
	// GitHub omits the patch for a diff that is too large to show.
	historyPullPatchMaxChanges = 60
)

var (
	historyPullDirectories = []string{"cmd", "internal", "pkg", "docs", "scripts", "tests", "activity", "dashboard"}
	historyPullStems       = []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet", "kilo", "lima"}
	historyPullExtensions  = []struct {
		ext    string
		weight int
	}{{"go", 45}, {"md", 15}, {"yml", 10}, {"json", 8}, {"js", 8}, {"ts", 6}, {"sh", 4}, {"txt", 4}}
)

// historyPullFile is one entry of GET /pulls/{number}/files.
type historyPullFile struct {
	Filename, PreviousFilename, Status string
	Additions, Deletions               int
	SHA                                string
}

// historyPullDiff is the whole synthetic diff of a pull request.
type historyPullDiff struct {
	Files                          []historyPullFile
	Commits                        int
	TotalAdditions, TotalDeletions int
	HeadSHA, BaseSHA               string
}

// historyPullDiffOf derives the diff deterministically from the scenario seed
// and the pull request number, with its own PCG stream.
func historyPullDiffOf(seed, number int64) historyPullDiff {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x70756c6c66696c, uint64(number))) // #nosec G115,G404 -- reproducible simulation, not security.
	shared := rng.NormFloat64()
	own := rng.NormFloat64()
	count := int(math.Floor(math.Exp(historyPullFilesMu+historyPullFilesSigma*
		(historyPullFilesLoading*shared+math.Sqrt(1-historyPullFilesLoading*historyPullFilesLoading)*own)) + 0.5))
	count = min(max(count, 1), historyPullFilesMax)
	diff := historyPullDiff{Files: make([]historyPullFile, 0, count), Commits: 1}
	for rng.Float64() < 0.3 && diff.Commits < 20 {
		diff.Commits++
	}
	diff.HeadSHA, diff.BaseSHA = historyHex(rng), historyHex(rng)
	totalWeight := 0
	for _, extension := range historyPullExtensions {
		totalWeight += extension.weight
	}
	// A PR that is large in files tends to be small per file.
	scale := math.Exp(-0.7 * shared)
	for index := range count {
		pick := rng.IntN(totalWeight)
		ext := ""
		for _, extension := range historyPullExtensions {
			if pick -= extension.weight; pick < 0 {
				ext = extension.ext
				break
			}
		}
		stem := historyPullStems[rng.IntN(len(historyPullStems))]
		dir := historyPullDirectories[rng.IntN(len(historyPullDirectories))]
		file := historyPullFile{Status: "modified", SHA: historyHex(rng),
			Filename: fmt.Sprintf("%s/%s_%03d.%s", dir, stem, index, ext)}
		switch status := rng.Float64(); {
		case status < 0.25:
			file.Status = "added"
		case status < 0.30:
			file.Status = "removed"
		case status < 0.35:
			file.Status = "renamed"
			file.PreviousFilename = fmt.Sprintf("%s/legacy_%s_%03d.%s", dir, stem, index, ext)
		}
		lines := func(median, sigma float64) int {
			return min(int(math.Floor(median*scale*math.Exp(sigma*rng.NormFloat64())+0.5)), 2000)
		}
		switch file.Status {
		case "added":
			file.Additions = max(lines(40, 1.1), 1)
		case "removed":
			file.Deletions = max(lines(30, 1.1), 1)
		case "renamed":
			// Most renames are pure; the rest carry a small edit.
			if rng.Float64() < 0.3 {
				file.Additions, file.Deletions = max(lines(4, 0.8), 1), max(lines(3, 0.8), 1)
			}
		default:
			file.Additions, file.Deletions = max(lines(12, 1.2), 1), lines(5, 1.2)
		}
		diff.TotalAdditions += file.Additions
		diff.TotalDeletions += file.Deletions
		diff.Files = append(diff.Files, file)
	}
	// GitHub lists files in path order.
	slices.SortFunc(diff.Files, func(a, b historyPullFile) int { return cmp.Compare(a.Filename, b.Filename) })
	return diff
}

func historyHex(rng *rand.Rand) string {
	var builder strings.Builder
	for range 5 {
		_, _ = fmt.Fprintf(&builder, "%08x", rng.Uint32())
	}
	return builder.String()
}

func historyPullFileObject(repository string, diff historyPullDiff, file historyPullFile) map[string]any {
	changes := file.Additions + file.Deletions
	escaped := (&url.URL{Path: file.Filename}).EscapedPath()
	object := map[string]any{
		"sha": file.SHA, "filename": file.Filename, "status": file.Status,
		"additions": file.Additions, "deletions": file.Deletions, "changes": changes,
		"blob_url":     "https://github.com/" + repository + "/blob/" + diff.HeadSHA + "/" + escaped,
		"raw_url":      "https://github.com/" + repository + "/raw/" + diff.HeadSHA + "/" + escaped,
		"contents_url": "https://api.github.com/repos/" + repository + "/contents/" + escaped + "?ref=" + diff.HeadSHA,
	}
	if file.PreviousFilename != "" {
		object["previous_filename"] = file.PreviousFilename
	}
	if changes > 0 && changes <= historyPullPatchMaxChanges {
		var patch strings.Builder
		_, _ = fmt.Fprintf(&patch, "@@ -1,%d +1,%d @@", file.Deletions, file.Additions)
		for range file.Deletions {
			patch.WriteString("\n-synthetic line")
		}
		for range file.Additions {
			patch.WriteString("\n+synthetic line")
		}
		object["patch"] = patch.String()
	}
	return object
}

// serveHistoryPullFiles lists the files of an existing synthetic pull request
// with GitHub's page and per_page parameters (default 30, maximum 100).
func (s Scenario) serveHistoryPullFiles(writer http.ResponseWriter, request *http.Request, repository string, number int64) {
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	diff := historyPullDiffOf(s.Seed, number)
	query, err := url.ParseQuery(request.URL.RawQuery)
	start, end, page, valid := historyPageWithDefault(query, len(diff.Files), 30)
	for key, values := range query {
		if (key != "page" && key != "per_page") || len(values) != 1 || values[0] == "" {
			valid = false
		}
	}
	if err != nil || !valid {
		writeHistoryRunsError(writer, http.StatusBadRequest, "Unsupported synthetic pull request files query")
		return
	}
	objects := make([]map[string]any, 0, end-start)
	for _, file := range diff.Files[start:end] {
		objects = append(objects, historyPullFileObject(repository, diff, file))
	}
	if end < len(diff.Files) {
		historyLink(writer, request, page)
	}
	body, err := json.Marshal(objects)
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic pull request file")
		return
	}
	writeConditionalJSON(writer, request, body)
}
