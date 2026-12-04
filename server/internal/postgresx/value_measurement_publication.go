package postgresx

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/githubnext/gh-cao/server/internal/model"
)

// ReadValueProcedureMeasurements restores bounded accepted compact rows for
// the same frozen metric, allowing incomplete refreshes to retain good history.
func (s *Store) ReadValueProcedureMeasurements(
	ctx context.Context,
	repository, workflow, valueID, evaluatorDigest string,
) ([]model.Row, error) {
	if !targetCoordinate.MatchString(repository) || !evidenceSlug.MatchString(workflow) ||
		!strings.HasPrefix(valueID, workflow+".") || !evidenceDigest.MatchString(evaluatorDigest) {
		return nil, ErrValueInvalid
	}
	connection, err := pgx.ConnectConfig(ctx, s.config.Copy())
	if err != nil {
		return nil, err
	}
	defer func() { _ = connection.Close(context.WithoutCancel(ctx)) }()
	tx, err := connection.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	repositoryID := "repository:" + evidenceComponent(strings.ToLower(repository))
	rows, err := tx.Query(ctx, `SELECT `+valueJSONProjection("$operationalValues")+`
		FROM operational_values t WHERE t.namespace=$1 AND t.repository_id=$2 AND t.workflow_slug=$3
			AND t.value_id=$4 AND t.evaluator_digest=$5 ORDER BY t.timestamp,t.id LIMIT 20001`,
		s.namespace, repositoryID, workflow, valueID, evaluatorDigest)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]model.Row, 0)
	for rows.Next() {
		if len(values) >= 20000 {
			return nil, errors.New("retained value-measure history exceeds its row budget")
		}
		var content []byte
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		var row model.Row
		if err := decodeValueJSON(content, &row); err != nil {
			return nil, err
		}
		values = append(values, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return values, nil
}

func validateValueMeasurements(packet model.Row, rows []model.Row) (string, string, string, error) {
	if len(rows) == 0 || len(rows) > 20000 {
		return "", "", "", ErrValueInvalid
	}
	repository := evidenceText(packet["repository"])
	path := evidenceText(packet["sourcePath"])
	workflow := strings.TrimSuffix(strings.TrimPrefix(path, ".github/workflows/"), ".md")
	valueID := ""
	ids := make(map[string]bool, len(rows))
	for _, row := range rows {
		id := evidenceText(row["id"])
		candidate := evidenceText(row["valueId"])
		if id == "" || ids[id] || !strings.EqualFold(evidenceText(row["repository"]), repository) ||
			evidenceText(row["workflow-slug"]) != workflow || !strings.HasPrefix(candidate, workflow+".") {
			return "", "", "", ErrValueInvalid
		}
		if valueID != "" && candidate != valueID {
			return "", "", "", errors.New("one value packet cannot publish multiple compact metric identities")
		}
		ids[id] = true
		valueID = candidate
	}
	return repository, workflow, valueID, nil
}

func operationalValueWriter(ctx context.Context, tx pgx.Tx, store *Store) (*Writer, error) {
	var ordinal int64
	if err := tx.QueryRow(ctx, "SELECT coalesce(max(ordinal)+1,0) FROM operational_values WHERE namespace=$1",
		store.namespace).Scan(&ordinal); err != nil {
		return nil, err
	}
	return &Writer{
		store: store, tx: tx,
		ordinals: map[string]int64{"$operationalValues": ordinal},
		batches:  map[string][][]any{},
	}, nil
}

func sameOperationalValueMeasurements(ctx context.Context, tx pgx.Tx, namespace, repository, workflow, valueID string,
	rows []model.Row,
) (bool, bool, error) {
	existing := make([]model.Row, 0, len(rows))
	result, err := tx.Query(ctx, `SELECT `+valueJSONProjection("$operationalValues")+` FROM operational_values t
		WHERE t.namespace=$1 AND t.repository_id=$2 AND t.workflow_slug=$3 AND t.value_id=$4
		ORDER BY t.id COLLATE "C" LIMIT 20001`,
		namespace, "repository:"+evidenceComponent(strings.ToLower(repository)), workflow, valueID)
	if err != nil {
		return false, false, err
	}
	for result.Next() {
		if len(existing) >= 20000 {
			result.Close()
			return false, false, errors.New("retained value-measure history exceeds its row budget")
		}
		var content []byte
		if err := result.Scan(&content); err != nil {
			result.Close()
			return false, false, err
		}
		var row model.Row
		if err := decodeValueJSON(content, &row); err != nil {
			result.Close()
			return false, false, err
		}
		existing = append(existing, row)
	}
	if err := result.Err(); err != nil {
		result.Close()
		return false, false, err
	}
	result.Close()
	if len(existing) == 0 {
		return false, false, nil
	}
	if len(existing) != len(rows) {
		return false, true, nil
	}
	sort.Slice(existing, func(i, j int) bool {
		return evidenceText(existing[i]["id"]) < evidenceText(existing[j]["id"])
	})
	incoming := append([]model.Row(nil), rows...)
	sort.Slice(incoming, func(i, j int) bool {
		return evidenceText(incoming[i]["id"]) < evidenceText(incoming[j]["id"])
	})
	for i := range incoming {
		if !reflect.DeepEqual(canonicalOperationalValueRow(existing[i]), canonicalOperationalValueRow(incoming[i])) {
			return false, true, nil
		}
	}
	return true, true, nil
}

func canonicalOperationalValueRow(row model.Row) map[string]any {
	result := make(map[string]any)
	for _, column := range entityTables["$operationalValues"].columns {
		value, exists := row[column.field]
		if !exists || value == nil {
			continue
		}
		switch column.kind {
		case "numeric":
			result[column.field] = canonicalValueNumber(value)
		case "timestamp":
			if at, err := time.Parse(time.RFC3339Nano, fmt.Sprint(value)); err == nil {
				result[column.field] = at.UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z")
			} else {
				result[column.field] = value
			}
		default:
			result[column.field] = value
		}
	}
	return result
}

func replaceOperationalValueMeasurements(
	ctx context.Context,
	tx pgx.Tx,
	store *Store,
	packet model.Row,
	rows []model.Row,
	writer *Writer,
	force bool,
) (bool, error) {
	repository, workflow, valueID, err := validateValueMeasurements(packet, rows)
	if err != nil {
		return false, err
	}

	if _, err := valueWorkflowParentKnown(ctx, tx, store.namespace, packet); err != nil {
		return false, err
	}
	if !force {
		same, exists, err := sameOperationalValueMeasurements(ctx, tx, store.namespace, repository, workflow, valueID, rows)
		if err != nil {
			return false, err
		}
		if same {
			return false, nil
		} else if exists {
			return false, ErrValueConflict
		}
	}
	repositoryID := evidenceText(packet["repositoryId"])
	if _, err := tx.Exec(ctx, `DELETE FROM operational_values
		WHERE namespace=$1 AND repository_id=$2 AND workflow_slug=$3 AND value_id=$4`,
		store.namespace, repositoryID, workflow, valueID); err != nil {
		return false, err
	}
	for _, row := range rows {
		if err := writer.Append(ctx, "$operationalValues", row); err != nil {
			return false, fmt.Errorf("append native Value measurement: %w", err)
		}
	}
	return true, nil
}

func valueWorkflowParentKnown(ctx context.Context, tx pgx.Tx, namespace string, packet model.Row) (bool, error) {
	var known bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM workflows
		WHERE namespace=$1 AND id=$2 AND repository_id=$3 AND path=$4)`,
		namespace, packet["workflowId"], packet["repositoryId"], packet["sourcePath"]).Scan(&known)
	if err != nil {
		return false, err
	}
	if !known {
		return false, ErrValueParentMissing
	}
	return true, nil
}

func operationalValueQuality(ctx context.Context, writer *Writer, rows []model.Row, retrievedAt time.Time) error {
	var asOf time.Time
	for _, row := range rows {
		at, err := evidenceTime(row["window-end"])
		if err == nil && at.After(asOf) {
			asOf = at
		}
	}
	if asOf.IsZero() {
		asOf = retrievedAt
	}
	return writer.Quality(ctx, "$operationalValues", model.Metadata{
		"availability": "available", "completeness": "unknown", "freshness": "unknown",
		"as-of": asOf.Format(time.RFC3339Nano), "retrieved-at": retrievedAt.UTC().Format(time.RFC3339Nano),
	})
}
