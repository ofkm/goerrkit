---
title: Core Error Model
weight: 2
---

Every `*goerrkit.Error` is a structured value with multiple independent fields. You set only the ones you need. The zero value for each field has a sensible default so callers further up the stack always get something reasonable.

| Field           | Purpose                                                           | Safe to expose    |
| --------------- | ----------------------------------------------------------------- | ----------------- |
| `Code`          | Stable category for program logic and transport mapping           | Yes               |
| `Message`       | Internal error message — forms the `Error()` string chain         | No                |
| `PublicMessage` | User-safe message returned to clients or terminals                | Yes               |
| `Cause`         | Wrapped underlying error — traversed by `errors.Is` / `errors.As` | No                |
| `Op`            | High-level operation label such as `users.create`                 | Usually internal  |
| `Meta`          | Internal metadata for debugging and logs                          | No                |
| `PublicMeta`    | Selected metadata allowed in responses                            | Yes               |
| `Stack`         | Captured stack frames                                             | No                |
| `Retryable`     | Signal for worker or caller retry logic                           | Depends on caller |

## Constructors

### `New` — start a fresh error here

Use `New` when there is no underlying error to wrap. A stack trace is captured automatically.

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

err := goerrkit.New("queue temporarily unavailable").
    WithCode(types.CodeUnavailable).
    WithRetryable(true)

fmt.Println(err.Error())     // queue temporarily unavailable
fmt.Println(err.Code())      // unavailable
fmt.Println(err.Retryable()) // true
```

### `Wrap` — add context around an existing error

Use `Wrap` when you are calling code that already returned an error and want to annotate it with where it came from. The cause is preserved for `errors.Is` / `errors.As`.

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

user, err := db.FindUser(ctx, id)
if err != nil {
	return goerrkit.Wrap(err, "find user").
		WithCode(types.CodeNotFound).
		WithOp("users.get")
}
```

**`Wrap` propagates context from a structured inner error.** If the cause is already a `*goerrkit.Error`, the outer error inherits its `Code`, `PublicMessage`, `PublicMeta`, `Meta`, and `Retryable` values — unless you override them explicitly. This means you can annotate an error in a data layer and trust those annotations to survive wrapping at every layer above it:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

// data layer
func findUser(ctx context.Context, id string) (User, error) {
	return User{}, goerrkit.Wrap(sql.ErrNoRows, "db scan").
		WithCode(types.CodeNotFound).
		WithPublicMessage("user not found")
}

// service layer — just adds operation context
func getUser(ctx context.Context, id string) (User, error) {
	user, err := findUser(ctx, id)
	if err != nil {
		return User{}, goerrkit.Wrap(err, "get user")
		// Code, PublicMessage, and PublicMeta all propagate automatically.
	}
	return user, nil
}

// handler — reads what the service layer left behind
func handler(w http.ResponseWriter, r *http.Request) {
	_, err := getUser(r.Context(), r.PathValue("id"))
	if err != nil {
		_ = httptransport.Write(w, err) // 404, "user not found"
	}
}
```

### `Join` — combine multiple errors

`Join` wraps multiple errors into one and remains compatible with `errors.Is` and `errors.As`:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

validationErrs := goerrkit.Join(
    goerrkit.New("name is required").WithCode(types.CodeInvalidArgument),
    goerrkit.New("email is invalid").WithCode(types.CodeInvalidArgument),
)

fmt.Println(validationErrs.Code()) // internal
```

## Built-in codes

| Code               | Meaning                                              |
| ------------------ | ---------------------------------------------------- |
| `invalid_argument` | The caller sent bad input                            |
| `not_found`        | The requested resource does not exist                |
| `conflict`         | The operation conflicts with existing state          |
| `unauthorized`     | Authentication is required or failed                 |
| `forbidden`        | Authenticated but not permitted                      |
| `timeout`          | The operation exceeded its deadline                  |
| `canceled`         | The operation was canceled                           |
| `rate_limited`     | Too many requests                                    |
| `unavailable`      | The service or dependency is temporarily unavailable |
| `internal`         | An unexpected internal failure                       |

You can also define custom codes — any `types.Code` string is valid:

```go
import "github.com/ofkm/goerrkit/types"

const CodePaymentDeclined types.Code = "payment_declined"

err := goerrkit.New("card declined").WithCode(CodePaymentDeclined)
```

## Checking errors by code

Use `goerrkit.CodeOf` to branch on error type anywhere in the call stack:

```go
import "github.com/ofkm/goerrkit/types"

err := service.GetUser(ctx, id)
switch goerrkit.CodeOf(err) {
case types.CodeNotFound:
	// 404
case types.CodeUnavailable:
	// 503 — maybe retry
default:
	// 500
}
```

## Public vs internal message

Every error has two message layers:

- **`Error()` / `Message`** — the full internal chain, e.g. `"users.get: find user: db scan: sql: no rows in result set"`. Keep this in logs only.
- **`PublicMessage`** — what the caller or client sees, e.g. `"user not found"`. Set this explicitly for anything that is not an internal error.

If you do not call `WithPublicMessage`, the public message falls back to a human-readable version of the code (e.g. `not found`, `rate limited`). For `internal`, the fallback is always `"internal error"` — a deliberate safety net against leaking implementation details.

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

err := goerrkit.New("pq: relation \"users\" does not exist").WithCode(types.CodeInternal)
// PublicMessage falls back to "internal error" — the raw DB message is never exposed.

err2 := goerrkit.New("requested item not in stock").WithCode(types.CodeNotFound)
// PublicMessage falls back to "not found" — already safe.

err3 := goerrkit.New("item out of stock").
    WithCode(types.CodeNotFound).
    WithPublicMessage("this item is currently out of stock")
// Explicit PublicMessage takes precedence.
```

## Public vs internal metadata

The same separation applies to metadata:

- `WithMeta` — attaches diagnostic data such as DB query details, request IDs, or component names. Never included in transport payloads.
- `WithPublicMeta` — attaches data that is safe to include in responses, such as resource IDs.

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

err := goerrkit.Wrap(dbErr, "lookup order").
    WithCode(types.CodeNotFound).
    WithPublicMessage("order not found").
    WithPublicMeta(types.Metadata{
        "order_id": orderID,  // safe to return to the caller
    }).
    WithMeta(types.Metadata{
        "db_query":  query,   // internal only — goes to logs
        "tenant_id": tenantID,
    })
```

## Stack traces

Every `New` and `Wrap` call captures a stack trace at the point of creation. When `Wrap` receives a `*goerrkit.Error` that already has a stack, it reuses it so the trace still points to the original failure site.

```go
stack := goerrkit.StackOf(err)
for _, frame := range stack {
	fmt.Printf("%s:%d %s\n", frame.File, frame.Line, frame.Function)
}
```

## Retryability

`WithRetryable` sets a hint that this failure may succeed if tried again. Workers and queue consumers can check it before deciding whether to nack or dead-letter a message:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

err := goerrkit.New("upstream timeout").
    WithCode(types.CodeUnavailable).
    WithRetryable(true)

if err.Retryable() {
	queue.Nack(msg) // re-queue
} else {
	queue.DeadLetter(msg)
}
```

## Plain Go errors normalize automatically

Any plain `error` value passed to `WithCode`, `WithPublicMessage`, `WithMeta`, or any other `With*` helper is automatically wrapped into a `*goerrkit.Error` first. You never need to check the type up front:

```go
// raw sentinel from an external package
var ErrTimeout = errors.New("i/o timeout")

// immediately usable with goerrkit helpers
err := goerrkit.WithCode(ErrTimeout, goerrkit.CodeTimeout)
err = goerrkit.WithRetryable(err, true)
```
