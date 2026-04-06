---
title: Core Error Model
weight: 2
---

# Core Error Model

Every `*goerrkit.Error` can carry several layers of information:

| Field | Purpose | Safe to expose |
| --- | --- | --- |
| `Code` | Stable category for program logic and transport mapping | Yes |
| `PublicMessage` | User-safe message returned to clients or terminals | Yes |
| `Cause` | Wrapped underlying error | No |
| `Op` | High-level operation label such as `users.create` | Usually internal |
| `Meta` | Internal metadata for debugging and logs | No |
| `PublicMeta` | Selected metadata allowed in responses | Yes |
| `Stack` | Captured stack frames | No |
| `Retryable` | Signal for worker or caller retry logic | Depends on caller |

## Constructors

Use `New` when the error starts here:

```go
err := goerrkit.New("queue temporarily unavailable")
err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)
err = goerrkit.WithRetryable(err, true)
```

Use `Wrap` when you are adding context around another error:

```go
err := goerrkit.Wrap(dbErr, "create user")
err = goerrkit.WithOp(err, "users.create")
```

## Built-in codes

- `invalid_argument`
- `not_found`
- `conflict`
- `unauthorized`
- `forbidden`
- `timeout`
- `canceled`
- `rate_limited`
- `unavailable`
- `internal`

The API accepts custom codes anywhere a `goerrkit.Code` is used, so teams can extend the taxonomy without forking the package.

## Safe defaults

- Plain Go errors normalize to `internal`.
- `internal` defaults to the safe public message `internal error`.
- Other codes derive a readable public message from the code if you do not set one explicitly.
- Metadata maps are copied on write and on read, so callers do not accidentally mutate shared state.
