package cryptoproviderstructs

import (
	"encoding/base64"
	"fmt"
)

// DecodeProviderConfig recovers a provider's exact build configuration bytes
// from the provider_config value Mythic places in a crypto parameter. Mythic
// encodes the provider's agent_config as padded standard base64. An empty value
// means the provider supplied no configuration.
func DecodeProviderConfig(encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, nil
	}
	config, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("invalid crypto provider_config: %w", err)
	}
	return config, nil
}
