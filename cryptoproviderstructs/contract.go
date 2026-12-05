// Package cryptoproviderstructs declares the messages of Mythic's external
// crypto provider API, as a provider sends and receives them. Mythic defines
// the API and validates every message; its crypto/provider README describes the
// rules and limits. Provider-owned cryptographic formats are opaque here.
package cryptoproviderstructs

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// APIVersion is matched exactly: Mythic rejects a provider that advertises any
// other version.
const APIVersion = 1

// Request methods.
const (
	PrepareProfile = "prepare_profile"
	BeginSession   = "begin_session"
	Open           = "open"
	Seal           = "seal"
)

// Failure outcomes. OutcomeRejected promises that the failed request left no
// cryptographic effect; an empty or unresolved outcome makes no such promise.
const (
	OutcomeRejected   = "rejected"
	OutcomeUnresolved = "unresolved"
)

// Capabilities is the crypto_capabilities object a provider advertises in its
// container sync.
type Capabilities struct {
	APIVersion             int      `json:"api_version"`
	Schemes                []string `json:"schemes"`
	Establishment          string   `json:"establishment"`
	SessionPersistence     string   `json:"session_persistence"`
	MaxMessageBytes        int      `json:"max_message_bytes"`
	ResultRetentionSeconds int      `json:"result_retention_seconds"`
}

var selectionPart = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

// ParseSelection parses a provider:<service>:<scheme> crypto selection.
// external is false for any other value, such as Mythic's built-in crypto
// types; a value beginning with "provider:" that is malformed returns an error.
func ParseSelection(value string) (service, scheme string, external bool, err error) {
	if !strings.HasPrefix(value, "provider:") {
		return "", "", false, nil
	}
	parts := strings.Split(value, ":")
	if len(parts) != 3 || !selectionPart.MatchString(parts[1]) || !selectionPart.MatchString(parts[2]) {
		return "", "", true, errors.New("expected provider:<registered-name>:<scheme>")
	}
	return parts[1], parts[2], true, nil
}

// RoutingKey is the routing key of the RPC queue that a provider registered
// under name consumes on mythic_exchange.
func RoutingKey(name string) string {
	return name + "_crypto_provider_rpc"
}

// Request is one provider call. AuthContext is a transient Mythic
// authorization token: echo it in the response, present it on storage calls,
// and leave it out of request digests.
type Request struct {
	APIVersion       int             `json:"api_version"`
	RequestID        string          `json:"request_id"`
	OperationScopeID int             `json:"operation_scope_id"`
	Method           string          `json:"method"`
	Scheme           string          `json:"scheme,omitempty"`
	ProfileRef       string          `json:"profile_ref,omitempty"`
	SessionRef       string          `json:"session_ref,omitempty"`
	Namespace        string          `json:"namespace,omitempty"`
	StateID          string          `json:"state_id,omitempty"`
	PayloadUUID      string          `json:"payload_uuid,omitempty"`
	NextUUID         string          `json:"next_uuid,omitempty"`
	Message          []byte          `json:"message,omitempty"`
	ProviderJSON     json.RawMessage `json:"provider_json,omitempty"`
	AuthContext      string          `json:"auth_context,omitempty"`
}

// Failure is the error object of a failed provider response.
type Failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Outcome string `json:"outcome,omitempty"`
}

func (e *Failure) Error() string { return fmt.Sprintf("crypto provider: %s: %s", e.Code, e.Message) }

// Response answers a Request. It repeats the request's APIVersion, RequestID,
// OperationScopeID and AuthContext, and sets Error exactly when Success is false.
type Response struct {
	APIVersion       int             `json:"api_version"`
	RequestID        string          `json:"request_id"`
	OperationScopeID int             `json:"operation_scope_id"`
	Success          bool            `json:"success"`
	Error            *Failure        `json:"error,omitempty"`
	ProfileRef       string          `json:"profile_ref,omitempty"`
	SessionRef       string          `json:"session_ref,omitempty"`
	Namespace        string          `json:"namespace,omitempty"`
	StateID          string          `json:"state_id,omitempty"`
	Message          []byte          `json:"message,omitempty"`
	AgentConfig      []byte          `json:"agent_config,omitempty"`
	ProviderJSON     json.RawMessage `json:"provider_json,omitempty"`
	AuthContext      string          `json:"auth_context,omitempty"`
}
