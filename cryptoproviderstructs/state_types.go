package cryptoproviderstructs

import (
	"encoding/json"
	"time"
)

// Storage failure codes. invalid_input, precondition_failed, request_conflict
// and unauthorized mean nothing was applied; internal_error is uncertain.
const (
	StorageInvalidInput       = "invalid_input"
	StorageNotFound           = "not_found"
	StoragePreconditionFailed = "precondition_failed"
	StorageRequestConflict    = "request_conflict"
	StorageInternalError      = "internal_error"
	StorageUnauthorized       = "unauthorized"
)

// StateKey identifies one provider-owned state row.
type StateKey struct {
	Namespace string `json:"namespace"`
	StateID   string `json:"state_id"`
}

// StoredState is one row as load returns it. Revision is 1 after the row's
// first write and increases by one with each later write.
type StoredState struct {
	StateKey
	StateBlob    []byte          `json:"state_blob"`
	ProviderJSON json.RawMessage `json:"provider_json"`
	Revision     int64           `json:"revision"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// Expectation is a condition on one row that must hold when a commit applies:
// either the row is at Revision, or it is Absent. Exactly one is set.
type Expectation struct {
	StateID  string `json:"state_id"`
	Revision int64  `json:"revision,omitempty"`
	Absent   bool   `json:"absent,omitempty"`
}

// StateWrite replaces a row's contents, creating the row if it is absent. An
// omitted ProviderJSON stores {}.
type StateWrite struct {
	StateID      string          `json:"state_id"`
	StateBlob    []byte          `json:"state_blob"`
	ProviderJSON json.RawMessage `json:"provider_json,omitempty"`
}

// ResultRecord is an immutable operation result saved against one row. The row
// must exist once the commit's writes are applied.
type ResultRecord struct {
	StateID     string          `json:"state_id"`
	RequestID   string          `json:"request_id"`
	InputDigest string          `json:"input_digest"`
	Result      json.RawMessage `json:"result"`
}

// CommitRequest applies its writes and records its result in one transaction,
// only if every expectation holds. All rows are in Namespace.
type CommitRequest struct {
	Namespace string        `json:"namespace"`
	Expect    []Expectation `json:"expect"`
	Writes    []StateWrite  `json:"writes"`
	Result    *ResultRecord `json:"result,omitempty"`
}

type RowRevision struct {
	StateID  string `json:"state_id"`
	Revision int64  `json:"revision"`
}

// CommitResult lists the new revision of each written row in request order.
// When Cached is true the commit changed nothing: Result is the result saved
// earlier for the same request ID and digest, and Revisions is empty.
type CommitResult struct {
	Revisions []RowRevision   `json:"revisions"`
	Result    json.RawMessage `json:"result,omitempty"`
	Cached    bool            `json:"cached"`
}

// LookupResultRequest is the input of get_result.
type LookupResultRequest struct {
	StateKey
	RequestID   string `json:"request_id"`
	InputDigest string `json:"input_digest"`
}

// OperationResult is a result as get_result returns it.
type OperationResult struct {
	StateKey
	RequestID   string          `json:"request_id"`
	InputDigest string          `json:"input_digest"`
	Result      json.RawMessage `json:"result"`
	Revision    int64           `json:"revision"`
	CreatedAt   time.Time       `json:"created_at"`
}

// StorageFailure is the error object of a failed storage response. StateID is
// set for precondition_failed.
type StorageFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	StateID string `json:"state_id,omitempty"`
}

func (f *StorageFailure) Error() string { return f.Code + ": " + f.Message }
