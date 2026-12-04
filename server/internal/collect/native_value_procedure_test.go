package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/internal/valueprocedure"

	"github.com/githubnext/gh-cao/server/internal/model"
)

func TestReviewedValueProcedureAdmitsOnlyTheFrozenGitReads(t *testing.T) {
	entry := remoteValueEntry{Repository: "github/gh-aw", Workflow: "schema-feature-coverage",
		Collector: ".github/value-measures/schema-feature-coverage.json", Start: "2026-03-05",
		Acquisition: &remoteValueAcquisition{Requirements: append([]remoteValueRequirement(nil), valueMeasureRequirements...)}}
	if err := reviewedValueProcedure(entry); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*remoteValueEntry){
		"other repository": func(e *remoteValueEntry) { e.Repository = "org/repo" },
		"api requests":     func(e *remoteValueEntry) { e.APIRequests = 1 },
		"other workflow":   func(e *remoteValueEntry) { e.Workflow = "other" },
		"missing start":    func(e *remoteValueEntry) { e.Start = "" },
		"widened reads": func(e *remoteValueEntry) {
			e.Acquisition.Requirements[0] = remoteValueRequirement{"github", "core", "github.repository-metadata.v1", "repository", "invocation"}
		},
		"duplicate read": func(e *remoteValueEntry) {
			e.Acquisition.Requirements[1] = e.Acquisition.Requirements[0]
		},
	} {
		t.Run(name, func(t *testing.T) {
			copied := entry
			copied.Acquisition = &remoteValueAcquisition{Requirements: append([]remoteValueRequirement(nil), valueMeasureRequirements...)}
			mutate(&copied)
			if err := reviewedValueProcedure(copied); err == nil {
				t.Fatal("accepted unreviewed value-measure registration")
			}
		})
	}
}

func TestValueMeasureEndIsTheLatestElapsedNoon(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-01T11:59:59Z": "2026-11-30T12:00:00Z",
		"2026-12-01T12:00:00Z": "2026-12-01T12:00:00Z",
		"2026-12-01T23:00:00Z": "2026-12-01T12:00:00Z",
	} {
		at, _ := time.Parse(time.RFC3339, now)
		if got := valueMeasureEnd(at).Format(time.RFC3339); got != want {
			t.Fatalf("valueMeasureEnd(%s) = %s, want %s", now, got, want)
		}
	}
}

func TestPreviousValueReadingsFailClosedOnChangedMeasure(t *testing.T) {
	var previous model.Row
	if err := json.Unmarshal([]byte(`{"id":"old","facts":[
		{"fact-kind":"snapshot","at":"2026-03-06T12:00:00Z","ref":"abc","value":0.25},
		{"fact-kind":"event","at":"2026-03-06T12:00:00Z","value":1}]}`), &previous); err != nil {
		t.Fatal(err)
	}
	readings, err := previousValueReadings(previous, "old")
	if err != nil || len(readings) != 1 || readings[0].SHA != "abc" || readings[0].Value.String() != "0.25" {
		t.Fatalf("previous readings were not restored: %+v %v", readings, err)
	}
	if _, err := previousValueReadings(previous, "new"); err == nil {
		t.Fatal("changed measure silently continued the accepted series")
	}
}

func TestValueProcedureMeasurementsPreserveValuesCampaignAndMissingCutoffs(t *testing.T) {
	end := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	start := end.Add(-14 * 24 * time.Hour)
	value := json.Number("0.75")
	rows, err := valueProcedureMeasurements(
		valueprocedure.Definition{ID: "coverage", Name: "Feature coverage", Unit: "percent", Direction: "higher_is_better"},
		"sha256:"+strings.Repeat("a", 64), "octo/example", "schema-feature-coverage",
		"quality", "campaign:quality", start, end,
		[]valueprocedure.WeeklyReading{{At: end.Format(time.RFC3339Nano), SHA: strings.Repeat("b", 40), Value: &value}},
		nil, nil,
	)
	if err != nil || len(rows) != 1 {
		t.Fatalf("measurement conversion: %d rows, %v", len(rows), err)
	}
	row := rows[0]
	if row["value"] != value || row["valueId"] != "schema-feature-coverage.coverage" ||
		row["campaign"] != "quality" || row["campaignId"] != "campaign:quality" ||
		row["coverage-status"] != "complete" || row["maturity-status"] != "matured" ||
		row["window-end"] != end.Format("2006-01-02T15:04:05.000Z") {
		t.Fatalf("measurement lost native value, campaign or period: %#v", row)
	}
	missing, err := valueProcedureMeasurements(
		valueprocedure.Definition{ID: "coverage", Name: "Feature coverage", Unit: "percent", Direction: "higher_is_better"},
		"sha256:"+strings.Repeat("a", 64), "octo/example", "schema-feature-coverage",
		"quality", "campaign:quality", start, end, nil, nil, nil,
	)
	if err != nil || len(missing) != 1 || missing[0]["value"] != nil ||
		missing[0]["coverage-status"] != "missing" || missing[0]["missing-reason"] == nil {
		t.Fatalf("missing cutoff became a value or was omitted: %#v, %v", missing, err)
	}
	reused, err := valueProcedureMeasurements(
		valueprocedure.Definition{ID: "coverage", Name: "Feature coverage", Unit: "percent", Direction: "higher_is_better"},
		"sha256:"+strings.Repeat("a", 64), "octo/example", "schema-feature-coverage",
		"quality", "campaign:quality", start, end, nil, nil, rows,
	)
	if err != nil || len(reused) != 1 || reused[0]["value"] != value ||
		reused[0]["evidence-digest"] != row["evidence-digest"] {
		t.Fatalf("incomplete refresh did not preserve the accepted measurement: %#v, %v", reused, err)
	}
}

func TestValueProcedureLifecycleRecordsKeepAcceptanceTiers(t *testing.T) {
	acceptedAt := time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)
	observedAt := acceptedAt.Add(time.Hour)
	records, err := valueProcedureLifecycleRecords([]model.Row{
		{
			"id": "human", "safeOutputType": "create_pull_request",
			"targetUrl": "https://github.com/org/repo/pull/42", "deliveryState": "delivered",
			"deliveredAt": acceptedAt.Add(-24 * time.Hour), "deliverySource": "safe-output-manifest",
			"adoptionState": "accepted", "adoptionSignal": "merged", "adoptionAt": acceptedAt,
			"adoptionObservedAt": observedAt, "adoptionSource": "github-api",
		},
		{
			"id": "fallback", "safeOutputType": "create_issue",
			"targetUrl": "https://github.com/org/repo/issues/9", "deliveryState": "delivered",
			"deliveredAt": acceptedAt, "deliverySource": "github",
			"adoptionState": "accepted", "adoptionSignal": "delivered",
			"adoptionAt": acceptedAt, "adoptionObservedAt": observedAt, "adoptionSource": "delivery-rule",
		},
		{
			"id": "provider", "safeOutputType": "create_issue",
			"targetUrl": "https://github.com/org/repo/issues/10", "deliveryState": "delivered",
			"deliveredAt": acceptedAt, "deliverySource": "github",
			"adoptionState": "accepted", "adoptionSignal": "completed",
			"adoptionAt": acceptedAt, "adoptionObservedAt": observedAt, "adoptionSource": "other-provider",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 ||
		records[0].Adoption.AcceptanceKind != "explicit_human" ||
		records[1].Adoption.AcceptanceKind != "fallback_delivery" ||
		records[2].Adoption.AcceptanceKind != "provider_recorded" ||
		records[0].Adoption.At != "2026-10-04T00:00:00Z" {
		t.Fatalf("lifecycle evidence lost acceptance tiers or timestamps: %#v", records)
	}
}

func TestReadValueMeasureRejectsSymlinks(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, ".github", "value-measures")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "elsewhere.json")
	if err := os.WriteFile(target, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(directory, "worker.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := readValueMeasure(t.Context(), root, ".github/value-measures/worker.json"); err == nil {
		t.Fatal("followed a symlinked value-measure declaration")
	}
	if _, err := readValueMeasure(t.Context(), root, ".github/value-measures/../x.json"); err == nil {
		t.Fatal("read an unconfined value-measure declaration")
	}
}
