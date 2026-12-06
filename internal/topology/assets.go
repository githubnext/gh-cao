// Package topology solves offline configuration dependencies and emits review-only deployment bundles.
package topology

import (
	"embed"
	"fmt"
)

//go:embed assets
var assets embed.FS

func Example() ([]byte, error) {
	return ExampleFor("azure-container-apps")
}

func ExampleFor(deployment string) ([]byte, error) {
	switch deployment {
	case "full-azure", "azure-container-apps":
		return assets.ReadFile("assets/examples/" + deployment + ".yaml")
	default:
		return nil, fmt.Errorf("unsupported deployment example: %s", deployment)
	}
}
