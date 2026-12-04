package postgresx

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/model"
)

const valueProcedureOutputLimit = 10000

// ReadValueProcedureOutputs returns only lifecycle evidence owned by the exact
// repository/workflow and delivered within the reviewed measurement window.
func (s *Store) ReadValueProcedureOutputs(
	ctx context.Context,
	repository, workflow string,
	since time.Time,
) ([]model.Row, error) {
	if !targetCoordinate.MatchString(repository) || !evidenceSlug.MatchString(workflow) || since.IsZero() {
		return nil, ErrValueInvalid
	}
	if !s.Open() {
		return nil, ErrValueNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	repositoryID := "repository:" + evidenceComponent(strings.ToLower(repository))
	workflowID := "workflow:" + evidenceComponent(strings.ToLower(repository)+":.github/workflows/"+workflow+".md")
	rows, err := readExportRows(ctx, tx, s.namespace, "$outputLifecycles", outputLifecycleFields,
		"repository_id=$2 AND workflow_id=$3 AND delivered_at >= $4 "+
			"ORDER BY delivered_at,id LIMIT $5",
		repositoryID, workflowID, since.UTC(), valueProcedureOutputLimit+1)
	if err != nil {
		return nil, err
	}
	if len(rows) > valueProcedureOutputLimit {
		return nil, errors.New("value procedure output lifecycle exceeds its row budget")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return rows, nil
}

// ReadValueProcedureCampaign returns only the campaign identity linked to the
// exact observed workflow. An unclassified workflow remains standalone.
func (s *Store) ReadValueProcedureCampaign(ctx context.Context, repository, workflow string) (string, string, error) {
	if !targetCoordinate.MatchString(repository) || !evidenceSlug.MatchString(workflow) {
		return "", "", ErrValueInvalid
	}
	if !s.Open() {
		return "", "", ErrValueNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	repositoryID := "repository:" + evidenceComponent(strings.ToLower(repository))
	workflowID := "workflow:" + evidenceComponent(strings.ToLower(repository)+":.github/workflows/"+workflow+".md")
	var campaign, campaignID string
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(c.slug,''),coalesce(c.id,'')
		FROM workflows w LEFT JOIN campaigns c ON c.namespace=w.namespace AND c.id=w.campaign_id
		WHERE w.namespace=$1 AND w.id=$2 AND w.repository_id=$3 AND w.path=$4`,
		s.namespace, workflowID, repositoryID, ".github/workflows/"+workflow+".md").Scan(&campaign, &campaignID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrValueParentMissing
	}
	if err != nil {
		return "", "", err
	}
	return campaign, campaignID, nil
}
