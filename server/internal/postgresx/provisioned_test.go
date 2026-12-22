package postgresx

import (
	"strings"
	"testing"
	"time"
)

func TestProvisionedPartitionsUseUTCAtDSTBoundary(t *testing.T) {
	store, _ := nativeTestStore(t)
	location, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	// Across fall-back, seven local calendar days reach the preceding UTC day.
	now := time.Date(2026, time.November, 2, 0, 30, 0, 0, time.UTC)
	if err := store.RunPartitionMaintenance(t.Context(), now, 30, 7); err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{now, now.In(location)} {
		if err := store.checkProvisionedPartitions(t.Context(), at, 30, 7); err != nil {
			t.Fatalf("provisioned UTC window rejected with location %s: %v", at.Location(), err)
		}
	}
}

func TestWeeklyPartitionsRequireFreshCanonicalStorage(t *testing.T) {
	store, _ := nativeTestStore(t)
	now := time.Now().UTC()
	at := dayStart(now.AddDate(0, 0, -100))
	name := "runs_w" + at.Format("20060102")
	if _, err := store.db.ExecContext(t.Context(), "CREATE TABLE "+name+
		" PARTITION OF runs FOR VALUES FROM ('"+at.Format(time.RFC3339)+
		"') TO ('"+at.AddDate(0, 0, 7).Format(time.RFC3339)+"')"); err != nil {
		t.Fatal(err)
	}
	for _, check := range []func() error{
		func() error { return store.checkProvisionedPartitions(t.Context(), now, 30, 7) },
		func() error { return store.RunPartitionMaintenance(t.Context(), now, 30, 7) },
	} {
		if err := check(); err == nil || !strings.Contains(err.Error(), "daily partitions required") {
			t.Fatalf("weekly layout was not rejected with rebuild guidance: %v", err)
		}
	}
	var exists bool
	if err := store.db.QueryRowContext(t.Context(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists); err != nil || !exists {
		t.Fatalf("rejected weekly layout was mutated: exists=%v err=%v", exists, err)
	}
}

func TestRequiredPartitionWindowToleratesUTCMidnight(t *testing.T) {
	maintained := time.Date(2025, time.June, 14, 23, 57, 0, 0, time.UTC)
	provisioned := futureWindowEnd(maintained, futureRunDays)
	for _, opened := range []time.Time{maintained, maintained.Add(3*time.Minute + 45*time.Second), maintained.Add(24 * time.Hour)} {
		if required := futureWindowEnd(opened, requiredFutureRunDays); required.After(provisioned) {
			t.Fatalf("open at %s requires partitions to %s; maintenance at %s provisioned to %s",
				opened.Format(time.RFC3339), required.Format(time.DateOnly), maintained.Format(time.RFC3339), provisioned.Format(time.DateOnly))
		}
	}
	missed := maintained.Add(24*time.Hour + 3*time.Minute)
	if required := futureWindowEnd(missed, requiredFutureRunDays); !required.After(provisioned) {
		t.Fatalf("a UTC day without maintenance is not detected at %s", missed.Format(time.RFC3339))
	}
}

func TestProvisionedPartitionsSurviveUTCMidnightUntilDailyMaintenance(t *testing.T) {
	store, _ := nativeTestStore(t)
	// Far in the past: never overlaps the partitions the store provisioned
	// around the real clock when it opened.
	maintained := time.Date(2025, time.June, 14, 23, 57, 0, 0, time.UTC)
	if err := store.RunPartitionMaintenance(t.Context(), maintained, 30, 7); err != nil {
		t.Fatal(err)
	}
	for _, opened := range []time.Time{maintained, maintained.Add(3*time.Minute + 45*time.Second), maintained.Add(24 * time.Hour)} {
		if err := store.checkProvisionedPartitions(t.Context(), opened, 30, 7); err != nil {
			t.Fatalf("open at %s after maintenance at %s: %v", opened.Format(time.RFC3339), maintained.Format(time.RFC3339), err)
		}
	}
	missed := maintained.Add(24*time.Hour + 3*time.Minute)
	if err := store.checkProvisionedPartitions(t.Context(), missed, 30, 7); err == nil || !strings.Contains(err.Error(), "not provisioned through the required window") {
		t.Fatalf("a UTC day without maintenance was not reported: %v", err)
	}
}
