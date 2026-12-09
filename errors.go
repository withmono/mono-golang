package mono

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrorKind classifies a failed Mono API request.
type ErrorKind int

// Error kinds.
const (
	KindUnknown ErrorKind = iota
	KindAuthentication
	KindPermissionDenied
	KindValidation
	KindNotFound
	KindConflict
	KindRateLimited
	KindAPI
	KindNetwork
	KindTimeout
)

// String returns a human-readable name for the kind.
func (k ErrorKind) String() string {
	switch k {
	case KindAuthentication:
		return "authentication"
	case KindPermissionDenied:
		return "permission denied"
	case KindValidation:
		return "validation"
	case KindNotFound:
		return "not found"
	case KindConflict:
		return "conflict"
	case KindRateLimited:
		return "rate limited"
	case KindAPI:
		return "api"
	case KindNetwork:
		return "network"
	case KindTimeout:
		return "timeout"
	default:
		return "unknown"
	}
}

// Sentinel errors for each failure category. Match them with errors.Is.
var (
	// ErrAuthentication is returned for 401 responses (invalid or missing key).
	ErrAuthentication = errors.New("mono: authentication failed")
	// ErrPermissionDenied is returned for 403 responses.
	ErrPermissionDenied = errors.New("mono: permission denied")
	// ErrValidation is returned for 400/422 responses.
	ErrValidation = errors.New("mono: validation failed")
	// ErrNotFound is returned for 404 responses.
	ErrNotFound = errors.New("mono: resource not found")
	// ErrConflict is returned for 409 responses.
	ErrConflict = errors.New("mono: conflict")
	// ErrRateLimited is returned for 429 responses.
	ErrRateLimited = errors.New("mono: rate limited")
	// ErrAPI is returned for other non-2xx responses.
	ErrAPI = errors.New("mono: api error")
	// ErrNetwork is returned when the request could not be completed.
	ErrNetwork = errors.New("mono: network error")
	// ErrTimeout is returned when the request timed out.
	ErrTimeout = errors.New("mono: request timed out")
	// ErrInvalidSignature is returned when a webhook signature check fails.
	ErrInvalidSignature = errors.New("mono: invalid webhook signature")
)

// Error is returned for any failed Mono API request. It preserves the HTTP
// status and the Mono response details.
//
// The API key is never included in the error.
type Error struct {
	// HTTPStatus is the HTTP status code (0 for network failures).
	HTTPStatus int
	// StatusCode is the numeric "status" field from the Mono response body,
	// if present.
	StatusCode int
	// StatusText is the string "status" field from the Mono response body
	// (for example "failed"), if present.
	StatusText string
	// Message is the Mono-provided error message, if any.
	Message string
	// Data is the raw "data" payload from the Mono error response, if any.
	Data json.RawMessage
	// Raw is the full raw response body, if any.
	Raw json.RawMessage
	// Kind is the classified error kind.
	Kind ErrorKind
	// Err is the underlying cause, for network and timeout failures.
	Err error
}

// Error implements the error interface.
func (e *Error) Error() string {
	switch {
	case e.Kind == KindNetwork || e.Kind == KindTimeout:
		if e.Err != nil {
			return fmt.Sprintf("mono: %s: %v", e.Kind, e.Err)
		}
		return fmt.Sprintf("mono: %s", e.Kind)
	case e.Message != "":
		return fmt.Sprintf("mono: api error (http %d): %s", e.HTTPStatus, e.Message)
	default:
		return fmt.Sprintf("mono: api error (http %d)", e.HTTPStatus)
	}
}

// Unwrap returns the underlying cause, if any.
func (e *Error) Unwrap() error { return e.Err }

// Is reports whether target matches this error's category. It enables
// errors.Is(err, mono.ErrNotFound) style checks.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrAuthentication:
		return e.Kind == KindAuthentication
	case ErrPermissionDenied:
		return e.Kind == KindPermissionDenied
	case ErrValidation:
		return e.Kind == KindValidation
	case ErrNotFound:
		return e.Kind == KindNotFound
	case ErrConflict:
		return e.Kind == KindConflict
	case ErrRateLimited:
		return e.Kind == KindRateLimited
	case ErrAPI:
		return e.Kind == KindAPI
	case ErrNetwork:
		return e.Kind == KindNetwork
	case ErrTimeout:
		return e.Kind == KindTimeout
	}
	return false
}

// kindFromStatus maps an HTTP status code to an error kind.
func kindFromStatus(status int) ErrorKind {
	switch {
	case status == 401:
		return KindAuthentication
	case status == 403:
		return KindPermissionDenied
	case status == 404:
		return KindNotFound
	case status == 409:
		return KindConflict
	case status == 429:
		return KindRateLimited
	case status == 400 || status == 422:
		return KindValidation
	default:
		return KindAPI
	}
}

// newAPIError builds a classified *Error from a non-2xx response.
func newAPIError(status int, raw []byte) *Error {
	e := &Error{
		HTTPStatus: status,
		Kind:       kindFromStatus(status),
		Raw:        raw,
	}
	// The error body is decoded defensively: it may be empty or non-JSON.
	var body struct {
		Status  json.RawMessage `json:"status"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	if code, text, _, ok := decodeEnvelopeStatus(body.Status); ok {
		e.StatusCode = code
		e.StatusText = text
	}
	e.Message = body.Message
	e.Data = body.Data
	return e
}

// classifyTransportError classifies a failure that happened before a
// response was received.
func classifyTransportError(ctx context.Context, err error) ErrorKind {
	if errors.Is(err, context.DeadlineExceeded) {
		return KindTimeout
	}
	if ctx != nil && ctx.Err() == context.DeadlineExceeded {
		return KindTimeout
	}
	return KindNetwork
}
