package main

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestPublishValuesMatchReviewedTopology keeps the publish-mode comparison
// model aligned with the reviewed Container Apps Bicep it imitates.
func TestPublishValuesMatchReviewedTopology(t *testing.T) {
	reviewed, err := os.ReadFile("../../internal/topology/assets/container-apps/main.bicep")
	if err != nil {
		t.Fatal(err)
	}
	expected := make([]string, 0, 18+len(publishOperationalLimits))
	expected = append(expected,
		"'"+publishDatabaseNamespace+"'",
		"'"+publishOperationalNamespace+"'",
		"postgresql://"+publishRuntimeLogin+":",
		":5432/"+publishDatabase+"?sslmode=verify-full&options=-csearch_path%3Dcao",
		"postgresql://"+publishAdminUser+":",
		"'"+publishPolicyPath+"'",
		"'"+publishQueriesPath+"'",
		"'"+publishRuntimeURLSecret+"'",
		"targetPort: "+strconv.Itoa(publishDashboardPort),
		"collectionWindowDays: "+publishCollectWindowDays,
		"= "+publishCollectQueueMaxLength,
		"addressPrefixes: ['"+publishNetworkPrefix+"']",
		"containerSubnet = '"+publishContainerSubnet+"'",
		"addressPrefix: '"+publishPostgresSubnet+"'",
		"'0.0.0.0:"+strconv.Itoa(publishHealthPort)+"'",
		"path: '/startupz', port: "+strconv.Itoa(publishHealthPort),
		"path: '/livez', port: "+strconv.Itoa(publishHealthPort),
		"path: '/readyz', port: "+strconv.Itoa(publishHealthPort),
	)
	for _, limit := range publishOperationalLimits {
		expected = append(expected, "= "+limit[1])
	}
	for _, value := range expected {
		if !strings.Contains(string(reviewed), value) {
			t.Errorf("reviewed main.bicep no longer contains %q", value)
		}
	}
}
