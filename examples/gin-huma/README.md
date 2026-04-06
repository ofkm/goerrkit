# Gin + Huma Example

This example shows how to use `goerrkit` in a Gin service that mounts Huma through the official `humagin` adapter.

The point of the example is to keep error meaning in the service layer instead of scattering it across handlers.

`goerrkit` lets the service create one error with:

- a stable code like `not_found` or `unavailable`
- a safe public message
- public metadata for the client
- internal metadata for logs and diagnostics

The Huma adapter layer then only translates that structured error into an HTTP problem response.

## Run

```bash
cd examples/gin-huma
go mod tidy
go run .
```

The server listens on `:8888`.

## Try it

Health check:

```bash
curl http://localhost:8888/healthz
```

Successful Huma operation:

```bash
curl http://localhost:8888/users/42
```

Expected response:

```json
{
  "$schema": "http://localhost:8888/schemas/GetUserOutputBody.json",
  "id": "42",
  "name": "Ada Lovelace"
}
```

Structured not found error:

```bash
curl -H 'X-Request-ID: req_123' http://localhost:8888/users/404
```

Expected response:

```json
{
  "$schema": "http://localhost:8888/schemas/Problem.json",
  "title": "Not Found",
  "status": 404,
  "detail": "user not found",
  "code": "not_found",
  "meta": {
    "user_id": "404"
  }
}
```

Transient upstream failure:

```bash
curl http://localhost:8888/users/500
```

Expected response:

```json
{
  "$schema": "http://localhost:8888/schemas/Problem.json",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "user lookup is temporarily unavailable",
  "code": "unavailable"
}
```

The key behavior is that `request_id` is attached internally with `WithMeta`, so it does not leak into the public response, while `user_id` is attached with `WithPublicMeta`, so it does.

API docs:

```bash
open http://localhost:8888/reference
```
