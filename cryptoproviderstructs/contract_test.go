package cryptoproviderstructs

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseSelection(t *testing.T) {
	service, scheme, external, err := ParseSelection("provider:fake:fixture")
	if err != nil || !external || service != "fake" || scheme != "fixture" {
		t.Fatalf("qualified selection: %q %q %t %v", service, scheme, external, err)
	}
	for _, value := range []string{"none", "aes256_hmac", "fixture", "custom", "provider"} {
		if _, _, external, err := ParseSelection(value); err != nil || external {
			t.Fatalf("selection %q treated as a provider: external=%t err=%v", value, external, err)
		}
	}
	for _, value := range []string{"provider:", "provider:fake", "provider::fixture", "provider:fake:", "provider:fake:fixture:extra", "provider:bad name:fixture"} {
		if _, _, external, err := ParseSelection(value); err == nil || !external {
			t.Fatalf("malformed selection %q accepted: external=%t err=%v", value, external, err)
		}
	}
}

func TestRoutingKey(t *testing.T) {
	if route := RoutingKey("fake"); route != "fake_crypto_provider_rpc" {
		t.Fatalf("RPC routing key: %q", route)
	}
}

// The structs must produce Mythic's field names, with binary fields as padded
// standard base64.
func TestWireFieldNames(t *testing.T) {
	updated := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		value interface{}
		want  string
	}{
		"capabilities": {Capabilities{APIVersion: 1, Schemes: []string{"fixture"}, Establishment: "single_round", SessionPersistence: "durable", MaxMessageBytes: 4096, ResultRetentionSeconds: 300},
			`{"api_version":1,"schemes":["fixture"],"establishment":"single_round","session_persistence":"durable","max_message_bytes":4096,"result_retention_seconds":300}`},
		"request": {Request{APIVersion: 1, RequestID: "r", OperationScopeID: 7, Method: Seal, Scheme: "s", ProfileRef: "p", SessionRef: "session", Namespace: "n", StateID: "state", PayloadUUID: "u", NextUUID: "next", Message: []byte{0, 255}, ProviderJSON: json.RawMessage(`{}`), AuthContext: "a"},
			`{"api_version":1,"request_id":"r","operation_scope_id":7,"method":"seal","scheme":"s","profile_ref":"p","session_ref":"session","namespace":"n","state_id":"state","payload_uuid":"u","next_uuid":"next","message":"AP8=","provider_json":{},"auth_context":"a"}`},
		"failed response": {Response{APIVersion: 1, RequestID: "r", OperationScopeID: 7, Error: &Failure{Code: "c", Message: "m", Outcome: OutcomeRejected}, AuthContext: "a"},
			`{"api_version":1,"request_id":"r","operation_scope_id":7,"success":false,"error":{"code":"c","message":"m","outcome":"rejected"},"auth_context":"a"}`},
		"response": {Response{APIVersion: 1, RequestID: "r", OperationScopeID: 7, Success: true, ProfileRef: "p", SessionRef: "session", Namespace: "n", StateID: "state", Message: []byte{1}, AgentConfig: []byte{2}, ProviderJSON: json.RawMessage(`{}`), AuthContext: "a"},
			`{"api_version":1,"request_id":"r","operation_scope_id":7,"success":true,"profile_ref":"p","session_ref":"session","namespace":"n","state_id":"state","message":"AQ==","agent_config":"Ag==","provider_json":{},"auth_context":"a"}`},
		"commit": {CommitRequest{Namespace: "n", Expect: []Expectation{{StateID: "a", Revision: 2}, {StateID: "b", Absent: true}}, Writes: []StateWrite{{StateID: "a", StateBlob: []byte{3}, ProviderJSON: json.RawMessage(`{}`)}}, Result: &ResultRecord{StateID: "a", RequestID: "r", InputDigest: "d", Result: json.RawMessage(`{}`)}},
			`{"namespace":"n","expect":[{"state_id":"a","revision":2},{"state_id":"b","absent":true}],"writes":[{"state_id":"a","state_blob":"Aw==","provider_json":{}}],"result":{"state_id":"a","request_id":"r","input_digest":"d","result":{}}}`},
		"commit result": {CommitResult{Revisions: []RowRevision{{StateID: "a", Revision: 3}}, Result: json.RawMessage(`{}`), Cached: true},
			`{"revisions":[{"state_id":"a","revision":3}],"result":{},"cached":true}`},
		"stored state": {StoredState{StateKey: StateKey{Namespace: "n", StateID: "a"}, StateBlob: []byte{4}, ProviderJSON: json.RawMessage(`{}`), Revision: 1, UpdatedAt: updated},
			`{"namespace":"n","state_id":"a","state_blob":"BA==","provider_json":{},"revision":1,"updated_at":"2026-12-04T00:00:00Z"}`},
		"lookup": {LookupResultRequest{StateKey: StateKey{Namespace: "n", StateID: "a"}, RequestID: "r", InputDigest: "d"},
			`{"namespace":"n","state_id":"a","request_id":"r","input_digest":"d"}`},
		"operation result": {OperationResult{StateKey: StateKey{Namespace: "n", StateID: "a"}, RequestID: "r", InputDigest: "d", Result: json.RawMessage(`{}`), Revision: 1, CreatedAt: updated},
			`{"namespace":"n","state_id":"a","request_id":"r","input_digest":"d","result":{},"revision":1,"created_at":"2026-12-04T00:00:00Z"}`},
		"storage failure": {StorageFailure{Code: StoragePreconditionFailed, Message: "m", StateID: "a"},
			`{"code":"precondition_failed","message":"m","state_id":"a"}`},
	} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(test.value)
			if err != nil || string(encoded) != test.want {
				t.Fatalf("got  %s\nwant %s\n%v", encoded, test.want, err)
			}
		})
	}
}
