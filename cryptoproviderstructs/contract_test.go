package cryptoproviderstructs

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestCapabilitiesAndExplicitSelection(t *testing.T) {
	valid := Capabilities{APIVersion: 1, Schemes: []string{"fixture"}, Establishment: "single_round", SessionPersistence: "durable", MaxMessageBytes: 4096, ResultRetentionSeconds: 3600}
	if err := valid.Validate(); err != nil || !valid.Supports("fixture") || valid.Supports("unlisted") {
		t.Fatalf("valid capabilities: %v", err)
	}
	for name, mutate := range map[string]func(*Capabilities){
		"version":       func(c *Capabilities) { c.APIVersion++ },
		"establishment": func(c *Capabilities) { c.Establishment = "unknown" },
		"persistence":   func(c *Capabilities) { c.SessionPersistence = "unknown" },
		"duplicate":     func(c *Capabilities) { c.Schemes = []string{"fixture", "fixture"} },
		"invalid name":  func(c *Capabilities) { c.Schemes = []string{"bad:name"} },
		"empty schemes": func(c *Capabilities) { c.Schemes = nil },
		"message size":  func(c *Capabilities) { c.MaxMessageBytes = 0 },
		"retention":     func(c *Capabilities) { c.ResultRetentionSeconds = MinResultRetentionSeconds - 1 },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := valid
			mutate(&candidate)
			if candidate.Validate() == nil {
				t.Fatal("invalid capabilities accepted")
			}
		})
	}
	name, scheme, external, err := ParseSelection("provider:fake:fixture")
	if err != nil || !external || name != "fake" || scheme != "fixture" {
		t.Fatalf("qualified selection: %q %q %t %v", name, scheme, external, err)
	}
	for _, value := range []string{"none", "aes256_hmac", "fixture", "custom", "provider"} {
		if _, _, external, err := ParseSelection(value); err != nil || external {
			t.Fatalf("existing selection %q changed: external=%t err=%v", value, external, err)
		}
	}
	for _, value := range []string{"provider:", "provider:fake", "provider::fixture", "provider:fake:", "provider:fake:fixture:extra", "provider:bad name:fixture"} {
		if _, _, external, err := ParseSelection(value); err == nil || !external {
			t.Fatalf("invalid qualified selection %q fell through: external=%t err=%v", value, external, err)
		}
	}
	if route, err := RoutingKey("fake"); err != nil || route != "fake_crypto_provider_rpc" {
		t.Fatalf("RPC routing key: %q %v", route, err)
	}
}

func TestRequestAndResponseValidation(t *testing.T) {
	request := fixtureRequest(Seal)
	request.SessionRef, request.Namespace, request.StateID = "session", "fixture", "state"
	request.Message = []byte{0, 255, 128}
	if err := request.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Request){
		"wrong version":              func(r *Request) { r.APIVersion++ },
		"invalid request":            func(r *Request) { r.RequestID = "bad" },
		"missing scope":              func(r *Request) { r.OperationScopeID = 0 },
		"missing session":            func(r *Request) { r.SessionRef = "" },
		"missing namespace":          func(r *Request) { r.Namespace = "" },
		"unknown method":             func(r *Request) { r.Method = "unknown" },
		"unsupported describe":       func(r *Request) { r.Method = "describe" },
		"unsupported get_operation":  func(r *Request) { r.Method = "get_operation" },
		"unsupported revoke_session": func(r *Request) { r.Method = "revoke_session" },
		"invalid JSON":               func(r *Request) { r.ProviderJSON = json.RawMessage(`{`) },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := request
			mutate(&candidate)
			if candidate.Validate() == nil {
				t.Fatal("invalid request accepted")
			}
		})
	}
	reply := Response{APIVersion: 1, RequestID: request.RequestID, OperationScopeID: request.OperationScopeID, Success: true, AuthContext: request.AuthContext, Message: request.Message}
	if err := reply.Validate(request); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Response){
		"response version": func(r *Response) { r.APIVersion++ },
		"response request": func(r *Response) { r.RequestID = uuid.NewString() },
		"response scope":   func(r *Response) { r.OperationScopeID++ },
		"response auth":    func(r *Response) { r.AuthContext = "different" },
		"contradiction":    func(r *Response) { r.Error = &Failure{Code: "failure"} },
		"failure shape":    func(r *Response) { r.Success = false },
		"unknown outcome":  func(r *Response) { r.Success = false; r.Error = &Failure{Code: "failed", Outcome: "unknown-value"} },
		"response JSON":    func(r *Response) { r.ProviderJSON = json.RawMessage(`{`) },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := reply
			mutate(&candidate)
			if candidate.Validate(request) == nil {
				t.Fatal("invalid response accepted")
			}
		})
	}
	failed := reply
	failed.Success = false
	failed.Error = &Failure{Code: "session_unavailable", Message: "fixture"}
	var remote *Failure
	if err := failed.Validate(request); !errors.As(err, &remote) || remote.Code != "session_unavailable" {
		t.Fatalf("typed provider failure lost: %v", err)
	}
	for _, outcome := range []string{"", OutcomeRejected, OutcomeUnresolved} {
		failed.Error = &Failure{Code: "session_unavailable", Outcome: outcome}
		if err := failed.Validate(request); !errors.As(err, &remote) || remote.Outcome != outcome {
			t.Fatalf("failure outcome %q was lost: %v", outcome, err)
		}
	}
	for _, method := range []string{PrepareProfile, BeginSession} {
		candidateRequest := fixtureRequest(method)
		candidateReply := Response{APIVersion: 1, RequestID: candidateRequest.RequestID, OperationScopeID: candidateRequest.OperationScopeID, AuthContext: candidateRequest.AuthContext, Success: true}
		if candidateReply.Validate(candidateRequest) == nil {
			t.Fatalf("missing %s result accepted", method)
		}
	}
	for _, method := range []string{Open, Seal} {
		request.Method = method
		request.ProfileRef = "profile"
		for _, mutate := range []func(*Response){
			func(r *Response) { r.ProfileRef = "wrong-profile" },
			func(r *Response) { r.SessionRef = "wrong-session" },
			func(r *Response) { r.Namespace = "wrong-namespace" },
			func(r *Response) { r.StateID = "wrong-state" },
		} {
			candidate := reply
			mutate(&candidate)
			if candidate.Validate(request) == nil {
				t.Fatalf("%s accepted a different session identity", method)
			}
		}
	}
}

func fixtureRequest(method string) Request {
	return Request{APIVersion: APIVersion, RequestID: uuid.NewString(), OperationScopeID: 7, Method: method, AuthContext: "transient-context"}
}
