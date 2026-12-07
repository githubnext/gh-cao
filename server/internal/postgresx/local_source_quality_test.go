package postgresx

import (
	"testing"

	"github.com/githubnext/gh-cao/server/internal/query"
)

// A derived diagnostic that unions every canonical table must report a zero
// count for sources with no producer yet instead of failing the whole union as
// unavailable (DLS-QUERY-014).
func TestEmptyLocalSourcesAreEmptyNotUnavailable(t *testing.T) {
	store, _ := nativeTestStore(t)
	t.Cleanup(func() { _ = store.Close() })
	tx, err := store.beginInvocation(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"$transactions", "$operationalValues"} {
		results, _, err := store.ExecuteSQLPlan(t.Context(), []query.Definition{{Name: "retained", From: source}}, []string{"retained"})
		if err != nil {
			t.Fatal(err)
		}
		if got := results["retained"].Metadata["availability"]; got != "empty" || len(results["retained"].Rows) != 0 {
			t.Fatalf("%s availability = %v rows=%d, want empty with no rows", source, got, len(results["retained"].Rows))
		}
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE cao_quality SET availability='unavailable' WHERE namespace=$1 AND collection='$transactions'`, store.namespace); err != nil {
		t.Fatal(err)
	}
	tx, err = store.beginInvocation(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	results, _, err := store.ExecuteSQLPlan(t.Context(), []query.Definition{{Name: "retained", From: "$transactions"}}, []string{"retained"})
	if err != nil || results["retained"].Metadata["availability"] != "unavailable" {
		t.Fatalf("seeding replaced an explicit unavailable receipt source: %v %v", err, results["retained"].Metadata)
	}
}
