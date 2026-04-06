package types

import "strings"

// Code identifies the category of an error.
type Code string

const (
	CodeInvalidArgument Code = "invalid_argument"
	CodeNotFound        Code = "not_found"
	CodeConflict        Code = "conflict"
	CodeUnauthorized    Code = "unauthorized"
	CodeForbidden       Code = "forbidden"
	CodeTimeout         Code = "timeout"
	CodeCanceled        Code = "canceled"
	CodeRateLimited     Code = "rate_limited"
	CodeUnavailable     Code = "unavailable"
	CodeInternal        Code = "internal"
)

func (c Code) String() string {
	return string(c)
}

// PublicMessage returns a human-readable version of c suitable for including
// in transport-safe error messages.
func (c Code) PublicMessage() string {
	if c == "" {
		return ""
	}
	if c == CodeInternal {
		return "internal error"
	}

	parts := strings.Split(string(c), "_")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}

	return strings.Join(parts, " ")
}
