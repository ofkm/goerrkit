package goerrkit

import (
	"errors"

	"github.com/ofkm/goerrkit/types"
)

// Error is a structured error that remains compatible with the standard library
// errors package.
type Error struct {
	message       string
	code          types.Code
	publicMessage string
	cause         error
	op            string
	meta          types.Metadata
	publicMeta    types.Metadata
	stack         types.Stack
	retryable     bool
}

// New constructs a new structured error with a captured stack trace.
func New(message string) *Error {
	return &Error{
		message: message,
		code:    types.CodeInternal,
		stack:   captureStack(3),
	}
}

// Wrap adds structured context around an existing error.
func Wrap(err error, message string) *Error {
	if err == nil {
		return nil
	}

	wrapped := &Error{
		message: message,
		cause:   err,
		code:    CodeOf(err),
		stack:   captureStack(3),
	}

	if wrapped.code == "" {
		wrapped.code = types.CodeInternal
	}

	if wrapped.message == "" {
		wrapped.message = err.Error()
	}

	if existing := structuredError(err); existing != nil {
		wrapped.code = existing.Code()
		wrapped.publicMessage = existing.publicMessage
		wrapped.meta = existing.Meta()
		wrapped.publicMeta = existing.PublicMeta()
		wrapped.retryable = existing.Retryable()
		if len(existing.stack) > 0 {
			wrapped.stack = existing.Stack()
		}
	}

	return wrapped
}

// Join combines multiple errors into a single structured error with a captured
// stack trace.
func Join(errs ...error) *Error {
	filtered := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			filtered = append(filtered, err)
		}
	}
	if len(filtered) == 0 {
		return nil
	}

	return &Error{
		cause: errors.Join(filtered...),
		code:  types.CodeInternal,
		stack: captureStack(3),
	}
}

// WithCode annotates err with a code.
func WithCode(err error, code types.Code) *Error {
	return normalize(err).WithCode(code)
}

// WithPublicMessage annotates err with a public-safe message.
func WithPublicMessage(err error, message string) *Error {
	return normalize(err).WithPublicMessage(message)
}

// WithOp annotates err with an operation name.
func WithOp(err error, op string) *Error {
	return normalize(err).WithOp(op)
}

// WithMeta merges internal metadata into err.
func WithMeta(err error, meta types.Metadata) *Error {
	return normalize(err).WithMeta(meta)
}

// WithPublicMeta merges transport-safe metadata into err.
func WithPublicMeta(err error, meta types.Metadata) *Error {
	return normalize(err).WithPublicMeta(meta)
}

// WithRetryable annotates err with retryability.
func WithRetryable(err error, retryable bool) *Error {
	return normalize(err).WithRetryable(retryable)
}

// WithStack forces a fresh stack capture on err.
func WithStack(err error) *Error {
	return normalize(err).WithStack()
}

// CodeOf extracts a code from err.
func CodeOf(err error) types.Code {
	if err == nil {
		return ""
	}
	if structured := structuredError(err); structured != nil {
		return structured.Code()
	}

	return types.CodeInternal
}

// PublicMessageOf extracts the public-safe message from err.
func PublicMessageOf(err error) string {
	if err == nil {
		return ""
	}

	var structured *Error
	if errors.As(err, &structured) {
		return structured.PublicMessage()
	}

	return types.CodeInternal.PublicMessage()
}

// MetaOf extracts internal metadata from err.
func MetaOf(err error) types.Metadata {
	if err == nil {
		return nil
	}

	var structured *Error
	if errors.As(err, &structured) {
		return structured.Meta()
	}

	return nil
}

// PublicMetaOf extracts public metadata from err.
func PublicMetaOf(err error) types.Metadata {
	if err == nil {
		return nil
	}

	var structured *Error
	if errors.As(err, &structured) {
		return structured.PublicMeta()
	}

	return nil
}

// StackOf extracts a stack trace from err.
func StackOf(err error) types.Stack {
	if err == nil {
		return nil
	}

	var structured *Error
	if errors.As(err, &structured) {
		return structured.Stack()
	}

	return nil
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	base := e.message
	if base == "" && e.cause != nil {
		base = e.cause.Error()
	}
	if e.cause != nil && e.message != "" && e.message != e.cause.Error() {
		base = e.message + ": " + e.cause.Error()
	}
	if e.op != "" {
		if base == "" {
			return e.op
		}
		return e.op + ": " + base
	}
	return base
}

// Unwrap returns the wrapped cause.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Code returns the structured error code.
func (e *Error) Code() types.Code {
	if e == nil {
		return ""
	}
	if e.code != "" {
		return e.code
	}
	if e.cause != nil {
		return CodeOf(e.cause)
	}
	if e.message == "" && e.op == "" && len(e.meta) == 0 && len(e.publicMeta) == 0 && len(e.stack) == 0 {
		return ""
	}
	return types.CodeInternal
}

// PublicMessage returns a safe message for callers or transport layers.
func (e *Error) PublicMessage() string {
	if e == nil {
		return ""
	}
	if e.publicMessage != "" {
		return e.publicMessage
	}

	code := e.Code()
	if code == "" {
		return ""
	}

	return code.PublicMessage()
}

// Cause returns the wrapped cause.
func (e *Error) Cause() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Op returns the operation label associated with the error.
func (e *Error) Op() string {
	if e == nil {
		return ""
	}
	return e.op
}

// Meta returns a copy of the internal metadata map.
func (e *Error) Meta() types.Metadata {
	if e == nil {
		return nil
	}
	return cloneMetadata(e.meta)
}

// PublicMeta returns a copy of the public metadata map.
func (e *Error) PublicMeta() types.Metadata {
	if e == nil {
		return nil
	}
	return cloneMetadata(e.publicMeta)
}

// Stack returns a copy of the stack trace.
func (e *Error) Stack() types.Stack {
	if e == nil {
		return nil
	}
	return cloneStack(e.stack)
}

// Retryable reports whether the operation may be safely retried.
func (e *Error) Retryable() bool {
	if e == nil {
		return false
	}
	return e.retryable
}

// WithCode returns a copy of e with the provided code.
func (e *Error) WithCode(code types.Code) *Error {
	cloned := e.clone()
	cloned.code = code
	return cloned
}

// WithPublicMessage returns a copy of e with the provided public message.
func (e *Error) WithPublicMessage(message string) *Error {
	cloned := e.clone()
	cloned.publicMessage = message
	return cloned
}

// WithOp returns a copy of e with the provided operation label.
func (e *Error) WithOp(op string) *Error {
	cloned := e.clone()
	cloned.op = op
	return cloned
}

// WithMeta returns a copy of e with merged internal metadata.
func (e *Error) WithMeta(meta types.Metadata) *Error {
	cloned := e.clone()
	cloned.meta = mergeMetadata(cloned.meta, meta)
	return cloned
}

// WithPublicMeta returns a copy of e with merged public metadata.
func (e *Error) WithPublicMeta(meta types.Metadata) *Error {
	cloned := e.clone()
	cloned.publicMeta = mergeMetadata(cloned.publicMeta, meta)
	return cloned
}

// WithRetryable returns a copy of e with the provided retryable flag.
func (e *Error) WithRetryable(retryable bool) *Error {
	cloned := e.clone()
	cloned.retryable = retryable
	return cloned
}

// WithStack returns a copy of e with a fresh stack trace.
func (e *Error) WithStack() *Error {
	cloned := e.clone()
	cloned.stack = captureStack(3)
	return cloned
}

func (e *Error) clone() *Error {
	if e == nil {
		return New("")
	}

	return &Error{
		message:       e.message,
		code:          e.code,
		publicMessage: e.publicMessage,
		cause:         e.cause,
		op:            e.op,
		meta:          cloneMetadata(e.meta),
		publicMeta:    cloneMetadata(e.publicMeta),
		stack:         cloneStack(e.stack),
		retryable:     e.retryable,
	}
}

func normalize(err error) *Error {
	if err == nil {
		return New("")
	}
	if structured := structuredError(err); structured != nil {
		return structured.clone()
	}

	normalized := &Error{
		message: err.Error(),
		cause:   err,
		code:    CodeOf(err),
	}

	var structured *Error
	if errors.As(err, &structured) {
		normalized.publicMessage = structured.publicMessage
		normalized.meta = structured.Meta()
		normalized.publicMeta = structured.PublicMeta()
		normalized.stack = structured.Stack()
		normalized.retryable = structured.Retryable()
	}

	if normalized.code == "" {
		normalized.code = types.CodeInternal
	}

	return normalized
}

func structuredError(err error) *Error {
	if err == nil {
		return nil
	}

	var structured *Error
	if errors.As(err, &structured) {
		return structured
	}

	return nil
}

func cloneMetadata(meta types.Metadata) types.Metadata {
	if len(meta) == 0 {
		return nil
	}

	cloned := make(types.Metadata, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}

func mergeMetadata(current types.Metadata, incoming types.Metadata) types.Metadata {
	if len(incoming) == 0 {
		return cloneMetadata(current)
	}

	merged := cloneMetadata(current)
	if merged == nil {
		merged = make(types.Metadata, len(incoming))
	}
	for key, value := range incoming {
		merged[key] = value
	}

	return merged
}
