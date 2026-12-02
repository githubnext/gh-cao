package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/internal/ghcli"
)

// Only this native adapter holds the CLI identity. Lookup does not enqueue a
// command or require confirmation; enrollment requires dashboard confirmation.
func dashboardRepositorySearch(defaultOwner string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dashboardRepositorySearchScoped(w, r, defaultOwner, r.Context(), nil)
	}
}

func dashboardRepositorySearchScoped(w http.ResponseWriter, r *http.Request, defaultOwner string, scopeContext context.Context, selected []string) {
	var input struct {
		ID    string `json:"id"`
		Text  string `json:"text"`
		Limit int    `json:"limit"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid repository lookup", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid repository lookup", http.StatusBadRequest)
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.Limit < 1 || input.Limit > 50 {
		http.Error(w, "invalid repository lookup", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	var output string
	var err error
	if input.Text == "" {
		var suggestion string
		if input.ID == "add-repository" {
			if configuration, _ := scopeContext.Value(dashboardConfigurationKey{}).(*dashboardConfiguration); configuration != nil {
				suggestion = configuration.suggestedRepository
				if suggestion != "" {
					defaultOwner, _, _ = strings.Cut(suggestion, "/")
				}
			}
		}
		if !nativeOwner.MatchString(defaultOwner) {
			http.Error(w, "repository list owner is unavailable", http.StatusServiceUnavailable)
			return
		}
		output, err = ghcli.ExecBounded(ctx, 1<<20,
			"repo", "list", defaultOwner,
			"--json", "nameWithOwner,description",
			"--limit", strconv.Itoa(input.Limit),
			"--no-archived")
		if err == nil {
			output, err = normalizeDashboardRepositoryList(output, input.Limit, input.Limit, "")
			if err == nil && suggestion != "" {
				output, err = prioritizeDashboardCheckout(output, suggestion, input.Limit)
			}
		}
	} else {
		owner, query, qualified := strings.Cut(input.Text, "/")
		if !qualified || query == "" || !nativeOwner.MatchString(owner) || !nativeSetupRepositoryPattern.MatchString(input.Text) ||
			len(input.Text) > 200 {
			http.Error(w, "invalid repository lookup", http.StatusBadRequest)
			return
		}
		if strings.Contains(query, "*") {
			scanLimit := min(input.Limit*5, 200)
			output, err = ghcli.ExecBounded(ctx, 1<<20,
				"repo", "list", owner,
				"--json", "nameWithOwner,description",
				"--limit", strconv.Itoa(scanLimit),
				"--no-archived")
			if err == nil {
				output, err = normalizeDashboardRepositoryList(output, scanLimit, input.Limit, query)
			}
		} else {
			args := []string{"search", "repos",
				"--json", "fullName,description,name,owner,url,visibility,isArchived,isPrivate",
				"--limit", strconv.Itoa(input.Limit), "--owner", owner}
			output, err = ghcli.ExecBounded(ctx, 1<<20, append(args, "--", query)...)
		}
	}
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		http.Error(w, "GitHub repository lookup failed", status)
		return
	}
	if input.ID == "run-daily-repo-status" {
		scope, err := dashboardReviewRepositories(scopeContext, selected)
		if err != nil {
			http.Error(w, "review-run scope is unavailable", http.StatusServiceUnavailable)
			return
		}
		allowed := make(map[string]bool, len(scope))
		for _, repository := range scope {
			allowed[strings.ToLower(repository)] = true
		}
		var rows []map[string]any
		if json.Unmarshal([]byte(output), &rows) != nil || rows == nil {
			http.Error(w, "GitHub repository search returned invalid results", http.StatusBadGateway)
			return
		}
		filtered := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			repository, _ := row["fullName"].(string)
			if allowed[strings.ToLower(repository)] {
				filtered = append(filtered, row)
			}
		}
		outputBytes, err := json.Marshal(filtered)
		if err != nil {
			http.Error(w, "GitHub repository search could not be filtered", http.StatusBadGateway)
			return
		}
		output = string(outputBytes)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, output)
}

func prioritizeDashboardCheckout(output, repository string, limit int) (string, error) {
	var rows []map[string]string
	if err := json.Unmarshal([]byte(output), &rows); err != nil {
		return "", err
	}
	suggestion := map[string]string{"fullName": repository, "description": "Current checkout"}
	if index := slices.IndexFunc(rows, func(row map[string]string) bool {
		return strings.EqualFold(row["fullName"], repository)
	}); index >= 0 {
		suggestion["fullName"] = rows[index]["fullName"]
		rows = slices.Delete(rows, index, index+1)
	}
	rows = append([]map[string]string{suggestion}, rows...)
	content, err := json.Marshal(rows[:min(len(rows), limit)])
	return string(content), err
}

func normalizeDashboardRepositoryList(output string, scanLimit, resultLimit int, pattern string) (string, error) {
	var listed []struct {
		Name        string `json:"nameWithOwner"`
		Description string `json:"description"`
	}
	decoder := json.NewDecoder(strings.NewReader(output))
	if err := decoder.Decode(&listed); err != nil || listed == nil || len(listed) > scanLimit {
		return "", errors.New("GitHub repository list returned invalid data")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return "", errors.New("GitHub repository list returned invalid data")
	}
	rows := make([]map[string]string, 0, len(listed))
	for _, repository := range listed {
		if !repositoryPattern.MatchString(repository.Name) || strings.Contains(repository.Name, "..") {
			return "", errors.New("GitHub repository list returned invalid data")
		}
		if pattern != "" {
			_, name, found := strings.Cut(repository.Name, "/")
			matched, matchErr := path.Match(pattern, name)
			if matchErr != nil {
				return "", errors.New("GitHub repository wildcard is invalid")
			}
			if !found || !matched {
				continue
			}
		}
		rows = append(rows, map[string]string{
			"fullName":    repository.Name,
			"description": repository.Description,
		})
		if len(rows) == resultLimit {
			break
		}
	}
	content, err := json.Marshal(rows)
	return string(content), err
}
