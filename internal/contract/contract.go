package contract

import (
	"encoding/json"
	"io"
)

const Version = "2.6"

type Disposition struct {
	Delivery string `json:"delivery"`
	Retry    string `json:"retry"`
}

const (
	DeliveredVerified   = "delivered_verified"
	DeliveredUnverified = "delivered_unverified"
	DeliveryUncertain   = "delivery_uncertain"
	NotDelivered        = "not_delivered"

	RetrySafe   = "safe"
	RetryUnsafe = "unsafe"
)

func Safe() Disposition   { return Disposition{Delivery: NotDelivered, Retry: RetrySafe} }
func Unsafe() Disposition { return Disposition{Delivery: DeliveryUncertain, Retry: RetryUnsafe} }

type Recovery struct {
	Strategy               string `json:"strategy"`
	Retryable              bool   `json:"retryable"`
	RequiresFreshSnapshot  bool   `json:"requires_fresh_snapshot,omitempty"`
	RetryAfterMilliseconds int    `json:"retry_after_ms,omitempty"`
}

type Error struct {
	Code           string         `json:"code"`
	Message        string         `json:"message"`
	Suggestion     string         `json:"suggestion,omitempty"`
	Recovery       *Recovery      `json:"recovery,omitempty"`
	PlatformDetail string         `json:"platform_detail,omitempty"`
	Details        map[string]any `json:"details,omitempty"`
	Disposition    Disposition    `json:"disposition"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

type Envelope struct {
	Version string `json:"version"`
	OK      bool   `json:"ok"`
	Command string `json:"command"`
	Data    any    `json:"data,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

type Codes struct{}

const (
	CodePermDenied         = "PERM_DENIED"
	CodeElementNotFound    = "ELEMENT_NOT_FOUND"
	CodeAppNotFound        = "APP_NOT_FOUND"
	CodeActionFailed       = "ACTION_FAILED"
	CodeActionNotSupported = "ACTION_NOT_SUPPORTED"
	CodeStaleRef           = "STALE_REF"
	CodeAmbiguousTarget    = "AMBIGUOUS_TARGET"
	CodeWindowNotFound     = "WINDOW_NOT_FOUND"
	CodePlatformNotSupport = "PLATFORM_NOT_SUPPORTED"
	CodeTimeout            = "TIMEOUT"
	CodeInvalidArgs        = "INVALID_ARGS"
	CodeSnapshotNotFound   = "SNAPSHOT_NOT_FOUND"
	CodePolicyDenied       = "POLICY_DENIED"
	CodeAppUnresponsive    = "APP_UNRESPONSIVE"
	CodeInternal           = "INTERNAL"
)

const (
	ExitOK    = 0
	ExitError = 1
	ExitArgs  = 2
)

// Failure builds an error envelope with the safe (not delivered) disposition,
// which is what every refusal that sent nothing must report.
func Failure(command string, err *Error) Envelope {
	if err.Disposition.Delivery == "" {
		err.Disposition = Safe()
	}
	return Envelope{Version: Version, OK: false, Command: command, Error: err}
}

func Success(command string, data any) Envelope {
	return Envelope{Version: Version, OK: true, Command: command, Data: data}
}

func NewError(code, message string, details map[string]any) *Error {
	return &Error{Code: code, Message: message, Details: details, Disposition: Safe()}
}

func (e Envelope) Emit(w io.Writer) int {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return ExitError
	}
	if e.OK {
		return ExitOK
	}
	return ExitError
}

func (e Envelope) IsArgsFailure() bool {
	return !e.OK && e.Error != nil && e.Error.Code == CodeInvalidArgs
}
