package postgresx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/inputlimits"
	"github.com/githubnext/gh-cao/server/internal/model"
	"github.com/githubnext/gh-cao/server/internal/query"
)

func TestReadTransactionPlannerSettingsAreLocal(t *testing.T) {
	store, _ := nativeTestStore(t)
	store.db.SetMaxOpenConns(1)
	if _, err := store.db.ExecContext(t.Context(), "SET jit = on"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), "SET enable_nestloop = on"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"commit", nil},
		{"rollback", errors.New("abort read")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := store.WithReadTransaction(t.Context(), func(ctx context.Context, reader NativeReader) error {
				var jit, nestloop bool
				var timeoutMS int64
				if err := reader.(*readTransaction).tx.QueryRowContext(ctx,
					"SELECT current_setting('jit')::boolean, current_setting('enable_nestloop')::boolean, setting::bigint FROM pg_settings WHERE name='statement_timeout'").Scan(&jit, &nestloop, &timeoutMS); err != nil {
					return err
				}
				timeout := time.Duration(timeoutMS) * time.Millisecond
				if jit || nestloop || timeout <= 0 || timeout > inputlimits.PostgresReadTransactionTimeout {
					t.Errorf("read settings: jit=%t enable_nestloop=%t statement_timeout=%s", jit, nestloop, timeout)
				}
				return tc.err
			})
			if !errors.Is(err, tc.err) {
				t.Fatalf("read transaction error = %v, want %v", err, tc.err)
			}
			var jit, nestloop bool
			if err := store.db.QueryRowContext(t.Context(), "SELECT current_setting('jit')::boolean, current_setting('enable_nestloop')::boolean").Scan(&jit, &nestloop); err != nil {
				t.Fatal(err)
			}
			if !jit || !nestloop {
				t.Fatal("read transaction changed the session planner settings")
			}
		})
	}
}

func TestRelationalSQLExecutesInPostgres(t *testing.T) {
	store, _ := nativeTestStore(t)
	writer, err := store.BeginIngestion(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Abort(t.Context())
	nativeParents(t.Context(), t, writer)
	for _, id := range []string{"run-1", "run-2"} {
		if err := writer.Append(t.Context(), "$runs", model.Row{"id": id, "workflowId": "workflow", "repositoryId": "repository"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range []model.Row{
		{"id": "one", "runId": "run-1", "domain": "contoso.com", "requestCount": json.Number("3")},
		{"id": "two", "runId": "run-1", "domain": nil, "requestCount": json.Number("4")},
		{"id": "three", "runId": "run-2", "domain": "other.example", "requestCount": json.Number("8")},
	} {
		if err := writer.Append(t.Context(), "$domains", row); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := writer.Publish(t.Context(), "sql"); err != nil {
		t.Fatal(err)
	}
	field := "requestCount"
	definitions := []query.Definition{
		{Name: "picked", From: "domains",
			Filter:  &query.Filter{Predicates: []query.Predicate{{Field: "runId", Equals: "run-1"}}},
			Compute: []query.ComputedField{{As: "double", Function: "product", Args: []query.Argument{{Field: &field}, {Value: 2}}}}},
		{Name: "total", From: "picked", Aggregate: &query.Aggregate{By: []string{"runId"}, Values: []query.AggregateValue{{Field: "double", As: "total", Reducer: "sum"}}},
			Select: []query.SelectedField{{Field: "runId"}, {Field: "total"}}},
	}
	resolver := func(name string) (query.SQLRelation, error) {
		return query.SQLRelation{
			SQL: "(SELECT * FROM domains WHERE namespace = {}) AS d", Params: []any{store.namespace}, Order: "ordinal",
			Columns: map[string]query.SQLColumn{
				"id":           {Expression: "id", Presence: "TRUE", Kind: query.SQLText},
				"runId":        {Expression: "run_id", Presence: "TRUE", Kind: query.SQLText},
				"requestCount": {Expression: "request_count", Presence: "TRUE", Kind: query.SQLNumber},
			},
		}, nil
	}
	plan, err := query.CompileSQL(definitions, []string{"total"}, resolver)
	if err != nil {
		t.Fatal(err)
	}
	statement, args, fields, err := plan.OutputStatement("total", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(fields, ",") != "runId,total" {
		t.Fatalf("unexpected typed projection: %v", fields)
	}
	err = store.WithReadTransaction(t.Context(), func(ctx context.Context, reader NativeReader) error {
		r := reader.(*readTransaction)
		var run, total string
		var runPresent, totalPresent bool
		if err := r.tx.QueryRowContext(ctx, statement, args...).Scan(&run, &runPresent, &total, &totalPresent); err != nil {
			return err
		}
		if run != "run-1" || total != "14" || !runPresent || !totalPresent {
			t.Errorf("filter/compute/grouping/projection ran incorrectly in Postgres: %s %s %v %v", run, total, runPresent, totalPresent)
		}
		statsSQL, statsArgs, err := plan.StatisticsStatement()
		if err != nil {
			return err
		}
		rows, err := r.tx.QueryContext(ctx, statsSQL, statsArgs...)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		count := 0
		for rows.Next() {
			var relation string
			var size, bytes int64
			var duplicateJoin bool
			if err := rows.Scan(&relation, &size, &bytes, &duplicateJoin); err != nil {
				return err
			}
			if size < 0 || bytes < 0 || duplicateJoin {
				t.Error("invalid SQL resource accounting")
			}
			count++
		}
		if count == 0 {
			t.Error("resource checks must execute in SQL")
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFacetPanelBudgetAndUniqueFiltersInPostgres(t *testing.T) {
	store, _ := nativeTestStore(t)
	domains := make([]model.Row, 65)
	for index := range domains {
		domains[index] = model.Row{"id": fmt.Sprintf("domain-%02d", index), "runId": "run", "domain": fmt.Sprintf("domain-%02d.example", index)}
	}
	nativeSeed(t.Context(), t, store, map[string][]model.Row{"$domains": domains})
	limit := 64
	facet := &query.Facet{Field: "domain", As: "rows"}
	definitions := make([]query.Definition, 1, 2)
	definitions[0] = query.Definition{Name: "panels", From: "$domains", Limit: &limit, Facet: facet}
	got, _, err := store.ExecuteSQLPlan(t.Context(), definitions, []string{"panels"})
	if err != nil || len(got["panels"].Rows) != 64 {
		t.Fatalf("64 panels must remain available: %v", err)
	}
	definitions[0].Limit = nil
	definitions = append(definitions, query.Definition{Name: "outer", From: "panels", Select: []query.SelectedField{{Field: "facet-field"}}})
	if _, _, err := store.ExecuteSQLPlan(t.Context(), definitions, []string{"outer"}); err == nil || !strings.Contains(err.Error(), "max chart facets") {
		t.Fatalf("intermediate facets must enforce the 64-panel budget: %v", err)
	}
	got, _, err = store.ExecuteSQLPlan(t.Context(), []query.Definition{{
		Name: "unique", From: "$domains", Aggregate: &query.Aggregate{Values: []query.AggregateValue{{
			Field: "domain", As: "picked", Reducer: "unique",
			Filter: &query.Filter{Predicates: []query.Predicate{{Field: "id", Equals: "domain-01"}}},
		}}},
	}}, []string{"unique"})
	if err != nil || len(got["unique"].Rows) != 1 || got["unique"].Rows[0]["picked"] != "domain-01.example" {
		t.Fatalf("unique must retain the first included value rather than an excluded value: %+v %v", got, err)
	}
}
