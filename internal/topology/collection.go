package topology

import (
	"fmt"
	"strconv"
)

// validateCollection checks the continuous GitHub App collector's non-secret
// identity fail-closed. Continuous native collection is the only hosted
// acquisition path.
func validateCollection(value func(string) any) error {
	appID, _ := value("githubAppId").(string)
	if id, err := strconv.ParseInt(appID, 10, 64); err != nil || id <= 0 || strconv.FormatInt(id, 10) != appID {
		return fmt.Errorf("continuous collection requires a positive githubAppId")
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
