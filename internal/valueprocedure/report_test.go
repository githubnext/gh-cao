package valueprocedure

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestEnvelopeUnconfiguredMeasureStaysUnavailable(t *testing.T) {
	report, err := DecodeReport([]byte(`{"schema_version":1,"measurement_status":"not_configured","reason":"no_reviewed_measure","measurement":{"repository":"o/r","workflow":"w"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Envelope(report, "o/r", "w"); !errors.Is(err, ErrMeasureUnavailable) {
		t.Fatalf("err = %v, want ErrMeasureUnavailable", err)
	}
}

func TestEvidenceIDIsCaseInsensitiveOnRepository(t *testing.T) {
	got := EvidenceID("Owner/Repo", "wf", "m", "sha256:ab")
	if got != EvidenceID("owner/repo", "wf", "m", "sha256:ab") || got != "operational-value-evidence:owner%2Frepo%3Awf%3Am%3Asha256%3Aab" {
		t.Fatalf("EvidenceID = %q", got)
	}
}

func TestEnvelopePreservesMeasuredUnattributedChange(t *testing.T) {
	report := lifecycleReport("measured")
	envelope, err := Envelope(report, "org/repo", "worker")
	if err != nil {
		t.Fatal(err)
	}
	facts := envelope["operational_value_evidence"].(map[string]any)["facts"].([]Fact)
	var implementation Fact
	for _, fact := range facts {
		if fact["fact-kind"] == "implementation" {
			implementation = fact
			break
		}
	}
	if implementation["value"] != float64(3) || implementation["status"] != "measured" ||
		implementation["origin"] != "not-applicable" {
		t.Fatalf("measured change was lost or credited: %#v", implementation)
	}
}

func TestEnvelopeCreditsOnlyTimeAlignedExplicitAcceptance(t *testing.T) {
	report := lifecycleReport("attributed")
	envelope, err := Envelope(report, "org/repo", "worker")
	if err != nil {
		t.Fatal(err)
	}
	facts := envelope["operational_value_evidence"].(map[string]any)["facts"].([]Fact)
	var output, implementation Fact
	for _, fact := range facts {
		switch fact["fact-kind"] {
		case "output":
			output = fact
		case "implementation":
			implementation = fact
		}
	}
	if output["accepted-at"] != "2026-10-04T00:00:00Z" ||
		implementation["status"] != "attributed" || implementation["origin"] != "corroborated" {
		t.Fatalf("time-aligned accepted contribution not preserved: output=%#v implementation=%#v", output, implementation)
	}
	report.Lifecycle.Records[0].Adoption.At = "2026-10-05T00:00:00Z"
	if _, err := Envelope(report, "org/repo", "worker"); err == nil {
		t.Fatal("attribution with a mismatched provider decision time was accepted")
	}
}

func TestEnvelopeDoesNotCreditDeliveryFallback(t *testing.T) {
	report := lifecycleReport("attributed")
	report.Lifecycle.Records[0].Adoption.AcceptanceKind = "fallback_delivery"
	if _, err := Envelope(report, "org/repo", "worker"); err == nil {
		t.Fatal("delivery fallback was credited as human acceptance")
	}
}

func lifecycleReport(status string) Report {
	report := Report{
		SchemaVersion: "1", AcceptancePolicy: "explicit-decision-v1",
		MeasurementStatus: "configured", Start: "2026-10-01T00:00:00Z",
		End: "2026-10-20T00:00:00Z", ObservedAt: "2026-10-21T00:00:00Z",
	}
	report.Measurement = struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Unit       string `json:"unit"`
		Repository string `json:"repository"`
		Workflow   string `json:"workflow"`
		Direction  string `json:"direction"`
		Digest     string `json:"digest"`
		Evaluator  string `json:"evaluator"`
	}{
		ID: "outcome", Name: "Outcome", Unit: "files", Repository: "org/repo",
		Workflow: "worker", Direction: "higher_is_better",
		Digest: "sha256:" + strings.Repeat("a", 64), Evaluator: "native-v1",
	}
	report.Lifecycle.Coverage = "retained_subset"
	report.Lifecycle.Records = []LifecycleEntry{{
		ID: "output-1", Type: "create_pull_request", TargetURL: "https://github.com/org/repo/pull/42",
		Delivery: LifecycleDelivery{State: "delivered", At: "2026-10-02T00:00:00Z", Source: "manifest"},
		Adoption: LifecycleAdoption{
			State: "accepted", Signal: "merged", AcceptanceKind: "explicit_human",
			At: "2026-10-04T00:00:00Z", ObservedAt: "2026-10-04T01:00:00Z", Source: "github-api",
		},
	}}
	report.Windows = []Window{{
		PR: json.Number("42"), MergedAt: "2026-10-04T00:00:00Z", Status: status,
		Reason: "test contribution", Before: &WindowSnapshot{
			SHA: strings.Repeat("1", 40), Value: jsonNumber("5"),
		}, After: &WindowSnapshot{
			SHA: strings.Repeat("2", 40), Value: jsonNumber("8"),
		}, Adoption: &struct {
			ID string `json:"id"`
		}{ID: "output-1"},
	}}
	if status == "attributed" {
		report.Windows[0].AttributedValue = jsonNumber("3")
	}
	return report
}

func jsonNumber(value string) *json.Number {
	number := json.Number(value)
	return &number
}
