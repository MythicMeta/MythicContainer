package cryptoproviderstructs_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	c2structs "github.com/MythicMeta/MythicContainer/c2_structs"
	"github.com/MythicMeta/MythicContainer/cryptoproviderstructs"
)

// mythicCryptoValue is the value Mythic places in a crypto parameter: JSON
// null keys for a provider selection, and provider_config as padded base64.
func mythicCryptoValue(t *testing.T, value string, config []byte) interface{} {
	t.Helper()
	parameter := map[string]interface{}{"value": value, "enc_key": nil, "dec_key": nil}
	if config != nil {
		parameter["provider_config"] = base64.StdEncoding.EncodeToString(config)
	}
	encoded, err := json.Marshal(parameter)
	if err != nil {
		t.Fatal(err)
	}
	var decoded interface{}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestCryptoArgCarriesProviderSelectionAndConfig(t *testing.T) {
	config := []byte{0x00, 0xff, '{', '"', 0x80}
	value := mythicCryptoValue(t, "provider:example-service:example", config)
	payloadProfile := agentstructs.PayloadBuildC2Profile{Parameters: map[string]interface{}{"AESPSK": value}}
	c2Parameters := c2structs.C2Parameters{Parameters: map[string]interface{}{"AESPSK": value}}
	payloadArg, err := payloadProfile.GetCryptoArg("AESPSK")
	if err != nil {
		t.Fatal(err)
	}
	c2Arg, err := c2Parameters.GetCryptoArg("AESPSK")
	if err != nil {
		t.Fatal(err)
	}
	for name, arg := range map[string]interface {
		ProviderSelection() (string, string, bool, error)
		DecodeProviderConfig() ([]byte, error)
	}{"payload build": payloadArg, "C2 profile": c2Arg} {
		service, scheme, external, err := arg.ProviderSelection()
		if err != nil || !external || service != "example-service" || scheme != "example" {
			t.Fatalf("%s selection: %q %q %v %v", name, service, scheme, external, err)
		}
		decoded, err := arg.DecodeProviderConfig()
		if err != nil || !bytes.Equal(decoded, config) {
			t.Fatalf("%s config: %x %v", name, decoded, err)
		}
	}
	if payloadArg.EncKey != "" || payloadArg.DecKey != "" {
		t.Fatalf("provider selection carried keys: %+v", payloadArg)
	}
}

func TestCryptoArgBuiltInSelectionHasNoProvider(t *testing.T) {
	profile := agentstructs.PayloadBuildC2Profile{Parameters: map[string]interface{}{
		"AESPSK": map[string]interface{}{"value": "aes256_hmac", "enc_key": "a2V5", "dec_key": "a2V5"},
	}}
	arg, err := profile.GetCryptoArg("AESPSK")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, external, err := arg.ProviderSelection(); external || err != nil {
		t.Fatalf("built-in selection treated as a provider: %v %v", external, err)
	}
	if config, err := arg.DecodeProviderConfig(); config != nil || err != nil {
		t.Fatalf("built-in selection produced provider config: %x %v", config, err)
	}
	malformed := agentstructs.CryptoArg{Value: "provider:missing-scheme"}
	if _, _, _, err := malformed.ProviderSelection(); err == nil {
		t.Fatal("malformed provider selection accepted")
	}
	for _, invalid := range []string{"not base64!", "AAE", "AA==x"} {
		if _, err := (agentstructs.CryptoArg{ProviderConfig: invalid}).DecodeProviderConfig(); err == nil {
			t.Fatalf("invalid provider_config %q accepted", invalid)
		}
	}
}

func TestPayloadTypeSyncDeclaresCryptoSchemesOnlyWhenSet(t *testing.T) {
	message := agentstructs.PayloadTypeSyncMessage{PayloadType: agentstructs.PayloadType{Name: "example-agent"}}
	encoded, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "supported_crypto_schemes") {
		t.Fatalf("payload type without schemes declared them: %s", encoded)
	}
	message.PayloadType.SupportedCryptoSchemes = []string{"example"}
	if err := cryptoproviderstructs.ValidateSupportedSchemes(message.PayloadType.SupportedCryptoSchemes); err != nil {
		t.Fatal(err)
	}
	encoded, err = json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		PayloadType struct {
			SupportedCryptoSchemes []string `json:"supported_crypto_schemes"`
		} `json:"payload_type"`
	}
	if err := json.Unmarshal(encoded, &wire); err != nil || len(wire.PayloadType.SupportedCryptoSchemes) != 1 || wire.PayloadType.SupportedCryptoSchemes[0] != "example" {
		t.Fatalf("declaration not sent: %s %v", encoded, err)
	}
}
