// Package topology solves offline configuration dependencies and emits review-only deployment bundles.
package topology

import (
	"embed"
	"fmt"
)

//go:generate go run ./cmd/generate-assets

//go:embed assets
var assets embed.FS

func Example() ([]byte, error) {
	return ExampleFor("azure-container-apps")
}

func ExampleFor(deployment string) ([]byte, error) {
	switch deployment {
	case "single-vm", "minimal-azure", "full-azure", "azure-container-apps":
		return assets.ReadFile("assets/examples/" + deployment + ".yaml")
	default:
		return nil, fmt.Errorf("unsupported deployment example: %s", deployment)
	}
}

func deploymentFiles(features Features) (map[string][]byte, error) {
	if features.Deployment == "azure-container-apps" {
		// `aspire publish` emits the Container Apps templates under aspire/.
		return map[string][]byte{}, nil
	}
	files := map[string][]byte{}
	for name, source := range map[string]string{
		"main.bicep":              "assets/compact/main.bicep",
		"postgres.bicep":          "assets/compact/postgres.bicep",
		"vm-host.bicep":           "assets/azure/host.bicep",
		"host-init.yaml":          "assets/azure/host-init.yaml",
		"host-init-postgres.yaml": "assets/azure/host-init-postgres.yaml",
	} {
		content, err := assets.ReadFile(source)
		if err != nil {
			return nil, err
		}
		files[name] = content
	}
	return files, nil
}
