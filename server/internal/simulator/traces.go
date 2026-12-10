package simulator

import (
	"context"
	"strconv"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

type traceService struct{ scenario Scenario }

// NewTraceService selects in-process synthetic UAS acquisition. It shares the
// fake REST API's generator but performs no HTTP, credential or quota operations.
func NewTraceService(scenario Scenario) (collectnative.TraceService, error) {
	scenario.defaults()
	if err := scenario.Validate(); err != nil {
		return nil, err
	}
	if scenario.History == nil {
		return nil, collectnative.ErrUnsupported
	}
	return traceService{scenario: scenario}, nil
}

func (s traceService) run(identity collectnative.Identity) (HistoricalRun, error) {
	name, found := strings.CutPrefix(identity.Repository, "simulator/repo-")
	if !found || identity.Validate() != nil || identity.Attempt != 1 {
		return HistoricalRun{}, collectnative.ErrIdentity
	}
	index, err := s.scenario.historyRepository(name)
	if err != nil || identity.Repository != repositoryName(index-1) ||
		index == 1 && (s.scenario.DeleteRepositories || s.scenario.RemoveRepositories || s.scenario.RenameRepositories) {
		return HistoricalRun{}, collectnative.ErrIdentity
	}
	offset, ok := historyRunOffset(strconv.FormatInt(identity.RunID, 10), index,
		s.scenario.History.Days*s.scenario.History.RunsPerDay)
	if !ok {
		return HistoricalRun{}, collectnative.ErrIdentity
	}
	return s.scenario.HistoricalRun(index-1, offset), nil
}

func (s traceService) DiscoverTraces(ctx context.Context, run collectnative.Run, visit func(collectnative.TraceReference) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	historical, err := s.run(run.Identity)
	if err != nil {
		return err
	}
	if _, expired := s.scenario.History.historyArchiveExpiry(historical); expired {
		return nil
	}
	return visit(collectnative.TraceReference{Identity: run.Identity, Key: strconv.FormatInt(run.RunID, 10), Source: "usage"})
}

func (s traceService) DownloadTrace(ctx context.Context, reference collectnative.TraceReference) (collectnative.TraceBundle, error) {
	if err := ctx.Err(); err != nil {
		return collectnative.TraceBundle{}, err
	}
	if reference.Source != "usage" || reference.Key != strconv.FormatInt(reference.RunID, 10) {
		return collectnative.TraceBundle{}, collectnative.ErrIdentity
	}
	run, err := s.run(reference.Identity)
	if err != nil {
		return collectnative.TraceBundle{}, err
	}
	if _, expired := s.scenario.History.historyArchiveExpiry(run); expired {
		return collectnative.TraceBundle{}, errHistoryArtifactExpired
	}
	files, err := historyUsageFiles(reference.Repository, run, s.scenario.Seed)
	if err != nil {
		return collectnative.TraceBundle{}, err
	}
	size := 0
	for _, content := range files {
		size += len(content)
	}
	if err := ctx.Err(); err != nil {
		return collectnative.TraceBundle{}, err
	}
	return collectnative.TraceBundle{Reference: reference, Files: files, AcquiredBytes: size}, nil
}
