package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/githubnext/gh-cao/internal/dashboardquery"
)

const dashboardMonitoringLimit = dashboardquery.LocalRepositoryLimit

func readDashboardMonitoring(path string) ([]string, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var repositories []string
	if len(content) > 32<<10 || json.Unmarshal(content, &repositories) != nil || len(repositories) > dashboardMonitoringLimit {
		return nil, errors.New("invalid UI-managed monitoring scope")
	}
	for _, repository := range repositories {
		if !repositoryPattern.MatchString(repository) || strings.Contains(repository, "..") || repository != strings.ToLower(repository) {
			return nil, errors.New("UI-managed monitoring requires exact normalized repository names")
		}
	}
	slices.Sort(repositories)
	return slices.Compact(repositories), nil
}

func approveDashboardMonitoring(path string, output []byte) error {
	var result struct {
		Repositories []string `json:"repositories"`
	}
	if json.Unmarshal(output, &result) != nil || len(result.Repositories) == 0 {
		return errors.New("repository enrollment returned no verified monitoring targets")
	}
	repositories, err := readDashboardMonitoring(path)
	if err != nil {
		return err
	}
	for _, repository := range result.Repositories {
		if !repositoryPattern.MatchString(repository) || strings.Contains(repository, "..") || !nativeRepositoryOperationsAllowed(repository) {
			return errors.New("repository enrollment returned an invalid monitoring target")
		}
		repositories = append(repositories, strings.ToLower(repository))
	}
	slices.Sort(repositories)
	repositories = slices.Compact(repositories)
	if len(repositories) > dashboardMonitoringLimit {
		return fmt.Errorf("UI-managed monitoring supports at most %d repositories; local enrollment was staged but monitoring was not expanded", dashboardMonitoringLimit)
	}
	content, err := json.Marshal(repositories)
	if err != nil {
		return err
	}
	return writeDashboardFileAtomic(path, content)
}

func (c *dashboardConfiguration) read() (*dashboardConfigurationSnapshot, error) {
	snapshot, err := readDashboardConfiguration(c.path)
	if err != nil || c.monitoringPath == "" {
		return snapshot, err
	}
	snapshot.monitored, err = readDashboardMonitoring(c.monitoringPath)
	if err != nil {
		return nil, err
	}
	snapshot.digest += ":monitoring:" + strings.Join(snapshot.monitored, ",")
	return snapshot, nil
}

func dashboardScopeMayExpand(ctx context.Context, previous, requested []string) bool {
	configuration, _ := ctx.Value(dashboardConfigurationKey{}).(*dashboardConfiguration)
	if configuration == nil || configuration.monitoringPath == "" {
		return false
	}
	approved, err := readDashboardMonitoring(configuration.monitoringPath)
	if err != nil || !slices.Equal(approved, requested) {
		return false
	}
	for _, repository := range previous {
		if !slices.Contains(requested, repository) {
			return false
		}
	}
	return true
}

func dashboardMonitoringPath(cache string) string {
	return filepath.Join(cache, "monitoring-scope.json")
}
