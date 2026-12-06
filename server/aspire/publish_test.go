package main

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestPublishMatchesDockerfile keeps the stages and image paths the publish
// model references aligned with server/Dockerfile.
func TestPublishMatchesDockerfile(t *testing.T) {
	dockerfile, err := os.ReadFile("../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{
		" AS azure-db-provision\n",
		" AS azure-container-apps-runtime\n",
		" AS collector-runtime\n",
		" " + publishQueriesPath + "\n",
		" " + publishPolicyPath + "\n",
		"EXPOSE " + strconv.Itoa(publishDashboardPort) + "\n",
	} {
		if !strings.Contains(string(dockerfile), value) {
			t.Errorf("server/Dockerfile no longer contains %q", value)
		}
	}
}

func TestResolvePublishProfile(t *testing.T) {
	for value, want := range map[string]string{
		"":                     profileContainerApps,
		"azure-container-apps": profileContainerApps,
		"full-azure":           profileFullAzure,
	} {
		got, err := resolvePublishProfile(func(string) string { return value })
		if err != nil || got != want {
			t.Errorf("profile %q = %q, %v; want %q", value, got, err, want)
		}
	}
	for _, value := range []string{"single-vm", "minimal-azure", "FULL-AZURE"} {
		if _, err := resolvePublishProfile(func(string) string { return value }); err == nil {
			t.Errorf("profile %q was accepted", value)
		}
	}
}
