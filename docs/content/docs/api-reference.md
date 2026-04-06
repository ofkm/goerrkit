---
title: API Reference
weight: 5
---

## Types

Core value types live in the `github.com/ofkm/goerrkit/types` sub-package so you can import them independently of the error constructors.

```go
import "github.com/ofkm/goerrkit/types"
```

### `types.Code`

A string type representing the category of an error. Use the built-in constants or define your own:

```go
const CodePaymentDeclined types.Code = "payment_declined"
```

**Built-in constants:** `types.CodeInvalidArgument`, `types.CodeNotFound`, `types.CodeConflict`, `types.CodeUnauthorized`, `types.CodeForbidden`, `types.CodeTimeout`, `types.CodeCanceled`, `types.CodeRateLimited`, `types.CodeUnavailable`, `types.CodeInternal`.

### `types.Metadata`

`map[string]any`. Copies are made on read and write to avoid accidental mutation.

### `types.Stack` and `types.Frame`

A slice of `types.Frame` values representing a captured call stack:

```go
type Frame struct {
    Function string
    File     string
    Line     int
}
```

---

## Constructors

### `goerrkit.New(message string) *goerrkit.Error`

Creates a new structured error with the given message and a captured stack trace. The default code is `internal`.

```go
err := goerrkit.New("connection refused")
```

### `goerrkit.Wrap(err error, message string) *goerrkit.Error`

Wraps an existing error with a context message. The cause is preserved for `errors.Is` and `errors.As`.

If `err` is already a `*goerrkit.Error`, its `Code`, `PublicMessage`, `PublicMeta`, `Meta`, and `Retryable` are inherited by the wrapper unless you override them. If `err` is a plain `error`, it is normalized to a `*goerrkit.Error` with `CodeInternal`.

Returns `nil` if `err` is `nil`.

```go
err := goerrkit.Wrap(sql.ErrNoRows, "scan user row")
```

### `goerrkit.Join(errs ...error) *goerrkit.Error`

Combines multiple errors into one using `errors.Join` under the hood. The result supports `errors.Is` and `errors.As` against any of the input errors. Nil inputs are ignored. Returns `nil` if all inputs are nil.

```go
joined := goerrkit.Join(errA, errB)
fmt.Println(errors.Is(joined, errB)) // true
```

---

## Package-level annotation helpers

These helpers accept any `error` and return a `*goerrkit.Error`. Plain errors are normalized automatically.

> **Tip:** You can also call these as methods directly on `*goerrkit.Error` for a fluent chaining style — see [Method chaining](#method-chaining) below.

### `goerrkit.WithCode(err error, code Code) *goerrkit.Error`

Sets the error code.

### `goerrkit.WithPublicMessage(err error, message string) *goerrkit.Error`

Sets the caller-safe message. This is what `transport.PayloadFor` and `httptransport.Write` will use in responses.

### `goerrkit.WithOp(err error, op string) *goerrkit.Error`

Sets the operation name, typically a dot-separated path like `users.create`. Included in the `Error()` string as a prefix.

### `goerrkit.WithMeta(err error, meta Metadata) *goerrkit.Error`

Merges internal metadata. Never included in transport payloads.

### `goerrkit.WithPublicMeta(err error, meta Metadata) *goerrkit.Error`

Merges transport-safe metadata. Included in the `meta` field of transport payloads.

### `goerrkit.WithRetryable(err error, retryable bool) *goerrkit.Error`

Marks whether the error is expected to succeed if retried.

### `goerrkit.WithStack(err error) *goerrkit.Error`

Forces a fresh stack capture, replacing the existing one. Useful when you re-surface a cached or pre-built error at the actual call site.

---

## Generic helpers

Three generic helper functions eliminate the most common `if err != nil` boilerplate patterns.

### `goerrkit.Must[T any](v T, err error) T`

Returns `v` if `err` is nil. Panics with a structured `*goerrkit.Error` if `err` is non-nil. Use at initialization time where a failure is unrecoverable.

```go
// Panics immediately with a structured error if the file cannot be parsed.
cfg := goerrkit.Must(config.Load("app.yaml"))

// Works for any return type — DB connections, parsed values, etc.
port := goerrkit.Must(strconv.Atoi(os.Getenv("PORT")))
```

### `goerrkit.Try[T any](v T, err error) (T, bool)`

Returns `(v, true)` on success and `(zero, false)` on error. Use when you only need a boolean sentinel and do not need to propagate the error further.

```go
user, ok := goerrkit.Try(store.Find(id))
if !ok {
    return defaultUser
}
```

### `goerrkit.Catch[T any](fn func() (T, error), fallback T) T`

Calls `fn` and returns its value if err is nil; otherwise returns `fallback`. Use when a sensible default exists so you can avoid an `if` block entirely.

```go
name := goerrkit.Catch(func() (string, error) { return store.UserName(id) }, "anonymous")
count := goerrkit.Catch(func() (int, error) { return strconv.Atoi(r.URL.Query().Get("count")) }, 0)
```

---

## Package-level accessor helpers

These work on any `error` value and are the preferred way to read structured fields when you do not have a `*goerrkit.Error` in hand.

### `goerrkit.CodeOf(err error) Code`

Returns the error code. Falls back to `CodeInternal` for plain errors and nil.

### `goerrkit.PublicMessageOf(err error) string`

Returns the public-safe message. Falls back to `"internal error"` when no message is set.

### `goerrkit.MetaOf(err error) Metadata`

Returns the internal metadata map. Returns `nil` for plain errors.

### `goerrkit.PublicMetaOf(err error) Metadata`

Returns the public metadata map. Returns `nil` for plain errors.

### `goerrkit.StackOf(err error) Stack`

Returns the captured stack. Returns `nil` for plain errors.

---

## `*goerrkit.Error` methods

All methods are nil-safe.

| Method                        | Returns                   | Notes                                           |
| ----------------------------- | ------------------------- | ----------------------------------------------- |
| `Error() string`              | Full internal error chain | Includes `Op`, `Message`, and cause recursively |
| `Unwrap() error`              | Underlying cause          | Used by `errors.Is` / `errors.As`               |
| `Code() types.Code`           | Error code                | Falls back to cause's code, then `CodeInternal` |
| `PublicMessage() string`      | Caller-safe message       | Falls back to code's readable form              |
| `Cause() error`               | Wrapped error             | The value passed to `Wrap`                      |
| `Op() string`                 | Operation name            | Set via `WithOp`                                |
| `Meta() types.Metadata`       | Internal metadata         | Copy — safe to read and modify                  |
| `PublicMeta() types.Metadata` | Public metadata           | Copy — safe to read and modify                  |
| `Stack() types.Stack`         | Captured frames           | Copy — safe to read                             |
| `Retryable() bool`            | Retry hint                | Set via `WithRetryable`                         |

### Method chaining {#method-chaining}

Every `With*` annotation is available as a method directly on `*goerrkit.Error`, returning `*goerrkit.Error` so calls chain fluently. This eliminates the repeated `err = goerrkit.WithX(err, ...)` pattern:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

// Package-level helper style (any error accepted)
err := goerrkit.WithCode(
    goerrkit.Wrap(sql.ErrNoRows, "lookup user"),
    types.CodeNotFound,
)

// Method chaining style (preferred when starting from New or Wrap)
err := goerrkit.Wrap(sql.ErrNoRows, "lookup user").
    WithCode(types.CodeNotFound).
    WithPublicMessage("user not found").
    WithPublicMeta(types.Metadata{"user_id": id}).
    WithRetryable(false)
```

Both styles produce identical results. Chaining is more concise when you are annotating a freshly created or wrapped error. The package-level helpers are preferable when you receive a plain `error` from a third-party and want to annotate it without a type assertion.

---

## Transport packages

### `transport.PayloadFor(err error) transport.Payload`

Converts any error to a transport-safe payload containing only `Code`, `Message`, and `PublicMeta` values.

### `transport.NewMapper(opts ...Option) transport.Mapper`

Builds a mapper that combines a `Payload` with transport-specific attributes for each error code.

**Options:**

- `transport.WithAttributes(code Code, attrs Attributes) Option` — per-code attributes
- `transport.WithDefaultAttributes(attrs Attributes) Option` — fallback for all codes

### `transport.Mapper.Map(err error) transport.Mapping`

Returns a `Mapping` with a `Payload` and merged `Attributes`.

---

### `httptransport.Status(err error, opts ...Option) int`

Returns the HTTP status code for the error's code. Falls back to `500`.

### `httptransport.Response(err error, opts ...Option) ErrorResponse`

Returns an `ErrorResponse` with `.Status` and `.Error` (a `transport.Payload`).

### `httptransport.Write(w http.ResponseWriter, err error, opts ...Option) error`

Writes a JSON error response to `w`. Sets `Content-Type: application/json` and the appropriate status code.

**Option:** `httptransport.WithStatus(code Code, status int) Option` — override the HTTP status for a code.
