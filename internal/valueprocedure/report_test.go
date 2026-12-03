package valueprocedure

import (
	"errors"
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
