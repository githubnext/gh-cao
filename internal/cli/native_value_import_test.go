package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/internal/valueprocedure"
)

func nativeImportTestReport(status, direction string) string {
	digest := "sha256:" + strings.Repeat("b", 64)
	return `{"schema_version":1,"acceptance_policy":"explicit-decision-v1","measurement_status":"` + status + `",
  "reason":"measurement_not_configured",
  "measurement":{"id":"schema-coverage","name":"Schema coverage","unit":"percent","repository":"Org/Repo",
    "workflow":"schema-check","direction":"` + direction + `","digest":"` + digest + `","evaluator":"covered/total"},
  "lifecycle":{"coverage":"retained_subset","records":[
    {"id":"out-1","type":"create_pull_request","target_url":"https://github.com/org/repo/pull/7",
     "delivery":{"state":"delivered","at":"2026-10-02T00:00:00Z","source":"safe-output-manifest"},
     "adoption":{"state":"accepted","signal":"merged","acceptance_kind":"explicit_human"}},
    {"id":"out-2","type":"create_issue","target_url":"https://github.com/org/repo/issues/8",
     "delivery":{"state":"delivered","at":"2026-10-03T00:00:00Z","source":"github"},
     "adoption":{"state":"accepted","signal":"delivered","acceptance_kind":"fallback_delivery"}},
    {"id":"out-old","type":"create_issue","target_url":"https://github.com/org/repo/issues/1",
     "delivery":{"state":"delivered","at":"2026-09-01T00:00:00Z","source":"github"},
     "adoption":{"state":"pending"}}]},
  "start":"2026-10-01T00:00:00Z","end":"2026-10-20T00:00:00Z","observed_at":"2026-10-21T00:00:00Z",
  "weekly":[{"at":"2026-09-24T00:00:00Z","sha":"` + strings.Repeat("1", 40) + `","value":10},
    {"at":"2026-10-08T00:00:00Z","sha":"` + strings.Repeat("2", 40) + `","value":12}],
  "windows":[{"pr":7,"merged_at":"2026-10-04T00:00:00Z","status":"attributed","reason":"isolated",
     "after":{"sha":"` + strings.Repeat("3", 40) + `"},"adoption":{"id":"out-1"},"attributed_value":2},
    {"pr":9,"merged_at":"2026-10-05T00:00:00Z","status":"unavailable","reason":"overlapping_window"}],
  "limitations":["Grouped attribution is not computed."]}`
}

func nativeImportFacts(t *testing.T, envelope map[string]any) map[string][]map[string]any {
	t.Helper()
	encoded, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nativeValuePacket(encoded, "Org/Repo", "schema-check"); err != nil {
		t.Fatalf("imported envelope is not publishable: %v", err)
	}
	facts := map[string][]map[string]any{}
	for _, fact := range envelope["operational_value_evidence"].(map[string]any)["facts"].([]valueprocedure.Fact) {
		kind := fact["fact-kind"].(string)
		facts[kind] = append(facts[kind], fact)
	}
	return facts
}

func TestNativeValueImportMapsReviewedReport(t *testing.T) {
	envelope, err := nativeValueImportEnvelope([]byte(nativeImportTestReport("configured", "higher_is_better")), "Org/Repo", "schema-check", true)
	if err != nil {
		t.Fatal(err)
	}
	facts := nativeImportFacts(t, envelope)
	if len(facts["output"]) != 2 || facts["output"][0]["status"] != "accepted-human" || facts["output"][0]["origin"] != "receipt-verified" ||
		facts["output"][1]["status"] != "accepted-delivery-fallback" || facts["output"][1]["origin"] != "corroborated" {
		t.Fatalf("outputs = %#v", facts["output"])
	}
	if len(facts["snapshot"]) != 1 || facts["snapshot"][0]["value"] != 12.0 {
		t.Fatalf("baseline before the window must be excluded: %#v", facts["snapshot"])
	}
	if len(facts["implementation"]) != 1 || facts["implementation"][0]["value"] != 2.0 || len(facts["output-implementation"]) != 1 {
		t.Fatalf("only attributed windows are credited: %#v", facts)
	}
	if facts["coverage"][0]["coverage-status"] != "partial" || facts["contract"][0]["metric-direction"] != "increase" {
		t.Fatalf("retained subset must stay partial: %#v %#v", facts["coverage"], facts["contract"])
	}
	limitations := ""
	for _, fact := range facts["limitation"] {
		limitations += fact["label"].(string) + "|"
	}
	if !strings.Contains(limitations, "overlapping_window") || !strings.Contains(limitations, "Native report limitation") {
		t.Fatalf("uncredited evidence must stay labelled: %s", limitations)
	}
}

func TestNativeValueImportConvertsDirectionAdjustedCreditToNativeChange(t *testing.T) {
	envelope, err := nativeValueImportEnvelope([]byte(nativeImportTestReport("configured", "lower_is_better")), "Org/Repo", "schema-check", true)
	if err != nil {
		t.Fatal(err)
	}
	if value := nativeImportFacts(t, envelope)["implementation"][0]["value"]; value != -2.0 {
		t.Fatalf("lower-is-better credit must be a native decrease, got %v", value)
	}
}

func TestNativeValueImportRefusesUnreviewedOrUnavailableMeasures(t *testing.T) {
	if _, err := nativeValueImportEnvelope([]byte(nativeImportTestReport("configured", "higher_is_better")), "Org/Repo", "schema-check", false); err == nil || !strings.Contains(err.Error(), "--reviewed-measure") {
		t.Fatalf("unreviewed measure accepted: %v", err)
	}
	if _, err := nativeValueImportEnvelope([]byte(nativeImportTestReport("unavailable", "higher_is_better")), "Org/Repo", "schema-check", true); err == nil || !strings.Contains(err.Error(), "rather than zero") {
		t.Fatalf("unavailable measure produced evidence: %v", err)
	}
	if _, err := nativeValueImportEnvelope([]byte(nativeImportTestReport("configured", "higher_is_better")), "Org/Repo", "other", true); err == nil {
		t.Fatal("mismatched workflow accepted")
	}
}
