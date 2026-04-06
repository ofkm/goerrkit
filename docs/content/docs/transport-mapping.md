---
title: Transport Mapping
weight: 3
---

# Transport Mapping

The `transport` package is the generic safe-output layer. It turns any error into a payload that only contains public fields.

## Generic payloads

```go
import "github.com/ofkm/goerrkit/transport"

payload := transport.PayloadFor(err)
```

The payload contains:

- `code`
- `message`
- `meta`

`meta` only includes values from `PublicMeta`.

## Custom transport attributes

Use `transport.Mapper` when a transport needs extra attributes such as status codes, exit codes, or family tags.

```go
mapper := transport.NewMapper(
	transport.WithDefaultAttributes(transport.Attributes{"family": "server"}),
	transport.WithAttributes(goerrkit.CodeNotFound, transport.Attributes{"status": 404}),
)

mapping := mapper.Map(err)
```

## HTTP helpers

The `transport/http` package ships with default mappings for the built-in codes and works with the standard `net/http` stack.

```go
import httptransport "github.com/ofkm/goerrkit/transport/http"

status := httptransport.Status(err)
resp := httptransport.Response(err)
writeErr := httptransport.Write(w, err)
```

Default HTTP mapping:

| Code | Status |
| --- | --- |
| `invalid_argument` | `400` |
| `unauthorized` | `401` |
| `forbidden` | `403` |
| `not_found` | `404` |
| `conflict` | `409` |
| `canceled` | `408` |
| `timeout` | `504` |
| `rate_limited` | `429` |
| `unavailable` | `503` |
| `internal` | `500` |

Override any mapping with `httptransport.WithStatus(code, status)`.
