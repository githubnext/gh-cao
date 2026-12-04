package topology

import (
	"fmt"
	"strconv"
)

// collectorParameters are consumed only by continuous GitHub App collection.
var collectorParameters = []string{"githubAppId", "nativeInventoryDigest", "controlRepository"}

// solveAcquisition binds the provider acquisition parameter to the selected
// feature and validates the collector's non-secret identity fail-closed.
func solveAcquisition(input Requirements, parameters map[string]Parameter, value func(string) any) error {
	acquisition := input.Features.Acquisition
	if supplied, exists := input.Azure.Parameters["acquisition"]; exists && supplied != acquisition {
		return fmt.Errorf("acquisition parameter conflicts with features.acquisition %s", acquisition)
	}
	parameters["acquisition"] = Parameter{Value: acquisition}
	if acquisition != "collector" {
		for _, name := range append([]string{"collectorImage"}, collectorParameters...) {
			if _, exists := input.Azure.Parameters[name]; exists {
				return fmt.Errorf("%s requires features.acquisition: collector", name)
			}
		}
		return nil
	}
	if _, exists := input.Azure.Parameters["ingestionImage"]; exists {
		return fmt.Errorf("ingestionImage requires features.acquisition: actions")
	}
	appID, _ := value("githubAppId").(string)
	if id, err := strconv.ParseInt(appID, 10, 64); err != nil || id <= 0 || strconv.FormatInt(id, 10) != appID {
		return fmt.Errorf("continuous collection (the default acquisition) requires a positive githubAppId; set features.acquisition: actions to keep Actions snapshots")
	}
	digest, _ := value("nativeInventoryDigest").(string)
	if !match(`^[a-f0-9]{64}$`, digest) {
		return fmt.Errorf("continuous collection requires nativeInventoryDigest, the lowercase SHA-256 of the reviewed native inventory")
	}
	repository, _ := value("controlRepository").(string)
	if !match(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})/[A-Za-z0-9._-]{1,100}$`, repository) {
		return fmt.Errorf("continuous collection requires controlRepository as owner/name")
	}
	return nil
}
