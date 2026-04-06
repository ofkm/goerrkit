---
title: Transport Mapping
weight: 3
---

`goerrkit` separates the meaning of an error from how it is delivered. The `transport` package is the bridge — it converts a `*goerrkit.Error` into a payload that contains only public fields.

## Generic payloads

The `transport` package is framework-agnostic. Import it to convert any error into a safe payload for any transport — HTTP, gRPC, WebSockets, CLI, etc.

```go
import "github.com/ofkm/goerrkit/transport"

payload := transport.PayloadFor(err)
```

The `Payload` type contains only the fields that are safe to expose:

```go
type Payload struct {
    Code    goerrkit.Code     `json:"code"`
    Message string            `json:"message"`
    Meta    goerrkit.Metadata `json:"meta,omitempty"`
}
```

- `Code` comes from `WithCode`.
- `Message` comes from `WithPublicMessage`, or falls back to the code's readable form.
- `Meta` comes from `WithPublicMeta` only — internal `Meta` values are never included.

```go
err := goerrkit.Wrap(dbErr, "create order")
err = goerrkit.WithCode(err, goerrkit.CodeConflict)
err = goerrkit.WithPublicMessage(err, "an order with this reference already exists")
err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"reference": ref})
err = goerrkit.WithMeta(err, goerrkit.Metadata{"db_constraint": "orders_ref_unique"}) // never in payload

payload := transport.PayloadFor(err)
// payload.Code    → "conflict"
// payload.Message → "an order with this reference already exists"
// payload.Meta    → {"reference": "ORD-2024-001"}
// db_constraint is NOT in payload.Meta
```

## Custom transport attributes

Use `transport.Mapper` when your transport needs extra attributes alongside the payload — for example HTTP status codes, exit codes, log severity, or family tags for routing.

```go
mapper := transport.NewMapper(
    // Applied to every error regardless of code.
    transport.WithDefaultAttributes(transport.Attributes{"service": "orders"}),

    // Applied only when code matches.
    transport.WithAttributes(goerrkit.CodeNotFound,        transport.Attributes{"status": 404}),
    transport.WithAttributes(goerrkit.CodeConflict,        transport.Attributes{"status": 409}),
    transport.WithAttributes(goerrkit.CodeInvalidArgument, transport.Attributes{"status": 400}),
    transport.WithAttributes(goerrkit.CodeInternal,        transport.Attributes{"status": 500}),
)

err := goerrkit.WithCode(goerrkit.New("not found"), goerrkit.CodeNotFound)
mapping := mapper.Map(err)

fmt.Println(mapping.Payload.Code)         // not_found
fmt.Println(mapping.Attributes["status"]) // 404
fmt.Println(mapping.Attributes["service"]) // orders
```

`Mapping` contains both the safe `Payload` and the transport-specific `Attributes`. Attributes from the matching code override default attributes when keys overlap.

## HTTP helpers

The `transport/http` package ships ready to use with the standard `net/http` stack. It maps every built-in code to an HTTP status and writes a consistent JSON response body.

```go
import httptransport "github.com/ofkm/goerrkit/transport/http"
```

### Writing a response

`Write` is the single-call helper for HTTP handlers. It sets `Content-Type: application/json`, writes the status code, and serializes the safe payload:

```go
func createUser(w http.ResponseWriter, r *http.Request) {
    user, err := service.CreateUser(r.Context(), parseBody(r))
    if err != nil {
        _ = httptransport.Write(w, err)
        return
    }
    json.NewEncoder(w).Encode(user)
}
```

The response body for a `CodeConflict` error with a public message and metadata:

```json
{
  "error": {
    "code": "conflict",
    "message": "an order with this reference already exists",
    "meta": { "reference": "ORD-2024-001" }
  }
}
```

### Reading the response object

Use `Response` when you need to inspect the response before writing it — for example, to add extra headers or logging:

```go
resp := httptransport.Response(err)
// resp.Status → 409
// resp.Error  → transport.Payload{Code: "conflict", Message: "...", Meta: {...}}

w.Header().Set("X-Error-Code", string(resp.Error.Code))
w.WriteHeader(resp.Status)
json.NewEncoder(w).Encode(resp)
```

### Looking up just the status code

```go
status := httptransport.Status(err)
// 404, 409, 500, etc.
```

### Default HTTP status mapping

| Code               | HTTP Status                 |
| ------------------ | --------------------------- |
| `invalid_argument` | `400 Bad Request`           |
| `unauthorized`     | `401 Unauthorized`          |
| `forbidden`        | `403 Forbidden`             |
| `not_found`        | `404 Not Found`             |
| `conflict`         | `409 Conflict`              |
| `canceled`         | `408 Request Timeout`       |
| `rate_limited`     | `429 Too Many Requests`     |
| `timeout`          | `504 Gateway Timeout`       |
| `unavailable`      | `503 Service Unavailable`   |
| `internal`         | `500 Internal Server Error` |

### Overriding a status mapping

Pass `WithStatus` options to any of the helpers when the defaults do not fit your API design:

```go
// Treat rate_limited as 503 instead of 429.
status := httptransport.Status(err, httptransport.WithStatus(goerrkit.CodeRateLimited, 503))

// Same option works with Write and Response.
_ = httptransport.Write(w, err, httptransport.WithStatus(goerrkit.CodeRateLimited, 503))
```

## Middleware pattern

For services with many handlers, apply error writing in a single middleware rather than per-handler:

```go
func errorMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Store errors in context or use a response recorder.
        // This is a simplified illustration using a custom writer.
        next.ServeHTTP(w, r)
    })
}
```

See [Gin + Huma](/docs/gin-huma/) for a realistic framework integration that puts error writing in a single place.
