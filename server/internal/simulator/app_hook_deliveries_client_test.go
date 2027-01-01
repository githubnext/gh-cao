package simulator

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http/httptest"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
)

// TestAppHookDeliveriesServeGitHubAppClient walks the delivery log with the
// production App client, whose cursor loop is the gap-recovery consumer.
func TestAppHookDeliveriesServeGitHubAppClient(t *testing.T) {
	scenario := Scenario{Name: "hook-client", Seed: 4, Repositories: 150, EventsPerRepository: 2}
	api, err := NewAPIHandler(scenario, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	client, err := githubapp.New(githubapp.Config{
		AppID: 1, BaseURL: server.URL + "/api/v3/",
		PrivateKeyPEM: pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
	})
	if err != nil {
		t.Fatal(err)
	}

	seen := map[int64]bool{}
	var newest githubapp.Delivery
	cursor := ""
	for pages := 0; ; pages++ {
		if pages > 10 {
			t.Fatal("cursor never ended")
		}
		deliveries, next, err := client.ListDeliveries(t.Context(), cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, delivery := range deliveries {
			if seen[delivery.ID] || delivery.GUID == "" || delivery.Event == "" || delivery.StatusCode == 0 || delivery.DeliveredAt.IsZero() {
				t.Fatalf("bad or repeated delivery %+v", delivery)
			}
			if len(seen) == 0 {
				newest = delivery
			}
			seen[delivery.ID] = true
		}
		if next == "" {
			break
		}
		cursor = next
	}
	if len(seen) != scenario.webhookDeliveryTotal() {
		t.Fatalf("client read %d deliveries, want %d", len(seen), scenario.webhookDeliveryTotal())
	}
	if newest.Event != "workflow_run" || newest.InstallationID != historyInstallationID {
		t.Fatalf("newest delivery: %+v", newest)
	}
}
