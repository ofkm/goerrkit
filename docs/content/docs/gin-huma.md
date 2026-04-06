---
title: Gin + Huma
weight: 6
---

# Gin + Huma

This example shows a single Gin server that:

- keeps normal Gin routes for simple endpoints like health checks
- mounts Huma using the official `humagin` adapter
- returns `goerrkit` errors from the service layer
- converts those errors into Huma problem responses with status, code, and public metadata

A runnable copy of this demo lives in [`examples/gin-huma`](/Users/kmendell/code/ofkm/goerrkit/examples/gin-huma).

## Why use `goerrkit` here?

Without `goerrkit`, the handler usually has to decide all of this itself:

- which HTTP status to return
- which client-safe message to send
- which metadata is safe to expose
- what to keep only for logs or diagnostics
- whether the failure is retryable

That tends to spread error rules across handlers, middleware, and transport helpers.

With `goerrkit`, the service layer creates one structured error and the rest of the stack reads from it:

- `Code` drives the HTTP status
- `PublicMessage` becomes the client-facing message
- `PublicMeta` becomes response metadata
- `Meta` stays internal
- `Retryable` stays available for jobs, queues, or calling code

The important shift is that your business code decides what the error means once, and your HTTP layer only translates it.

## What the example is trying to prove

This example is not just “Gin plus Huma works”.

It is showing that:

1. Gin can still own the web server, middleware, and simple routes.
2. Huma can own typed operations and OpenAPI generation.
3. `goerrkit` can own the meaning of failures.

That split keeps each layer small:

- Gin handles request plumbing.
- Huma handles typed request and response registration.
- `goerrkit` handles error semantics.

## Install

```bash
go get github.com/gin-gonic/gin
go get github.com/danielgtaylor/huma/v2
go get github.com/danielgtaylor/huma/v2/adapters/humagin
go get github.com/ofkm/goerrkit
```

## Full example

```go
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/ofkm/goerrkit"
	httptransport "github.com/ofkm/goerrkit/transport/http"
)

type requestIDKey struct{}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Problem struct {
	Type   string            `json:"type,omitempty"`
	Title  string            `json:"title,omitempty"`
	Status int               `json:"status,omitempty"`
	Detail string            `json:"detail,omitempty"`
	Code   string            `json:"code,omitempty"`
	Meta   goerrkit.Metadata `json:"meta,omitempty"`
	Errors []*huma.ErrorDetail `json:"errors,omitempty"`
}

func (p *Problem) Error() string {
	return p.Detail
}

func (p *Problem) GetStatus() int {
	return p.Status
}

func (p *Problem) ContentType(ct string) string {
	if ct == "application/json" {
		return "application/problem+json"
	}
	return ct
}

func main() {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Plain Gin routes can live alongside Huma operations.
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	config := huma.DefaultConfig("Users API", "1.0.0")
	config.DocsPath = "/reference"
	config.OpenAPIPath = "/openapi"

	api := humagin.New(router, config)

	// Optional: make Huma-generated validation errors use the same response shape.
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		details := make([]*huma.ErrorDetail, 0, len(errs))
		for _, err := range errs {
			if err == nil {
				continue
			}
			if detailer, ok := err.(huma.ErrorDetailer); ok {
				details = append(details, detailer.ErrorDetail())
				continue
			}
			details = append(details, &huma.ErrorDetail{Message: err.Error()})
		}

		return &Problem{
			Title:  http.StatusText(status),
			Status: status,
			Detail: msg,
			Code:   string(codeFromStatus(status)),
			Errors: details,
		}
	}

	// Huma middleware gets a huma.Context, which can be unwrapped back to Gin.
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		ginCtx := humagin.Unwrap(ctx)
		requestID := ginCtx.GetHeader("X-Request-ID")
		if requestID != "" {
			ctx = huma.WithValue(ctx, requestIDKey{}, requestID)
		}
		next(ctx)
	})

	type GetUserInput struct {
		ID string `path:"id" example:"42"`
	}

	type GetUserOutput struct {
		Body User
	}

	huma.Register(api, huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/users/{id}",
		Summary:     "Get a user",
		Description: "Returns a user or a structured problem response derived from goerrkit.",
	}, func(ctx context.Context, input *GetUserInput) (*GetUserOutput, error) {
		user, err := findUser(ctx, input.ID)
		if err != nil {
			return nil, toProblem(err)
		}

		return &GetUserOutput{
			Body: user,
		}, nil
	})

log.Fatal(router.Run(":8888"))
}

func findUser(ctx context.Context, id string) (User, error) {
	switch id {
	case "42":
		return User{
			ID:   "42",
			Name: "Ada Lovelace",
		}, nil
	case "404":
		err := goerrkit.Wrap(sql.ErrNoRows, "lookup user")
		err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
		err = goerrkit.WithPublicMessage(err, "user not found")
		err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{
			"user_id": id,
		})

		if requestID, ok := ctx.Value(requestIDKey{}).(string); ok && requestID != "" {
			err = goerrkit.WithMeta(err, goerrkit.Metadata{
				"request_id": requestID,
			})
		}

		return User{}, err
	default:
		err := goerrkit.Wrap(errors.New("database temporarily unavailable"), "lookup user")
		err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)
		err = goerrkit.WithPublicMessage(err, "user lookup is temporarily unavailable")
		err = goerrkit.WithRetryable(err, true)
		return User{}, err
	}
}

func toProblem(err error) huma.StatusError {
	status := httptransport.Status(err)
	detail := goerrkit.PublicMessageOf(err)
	if detail == "" {
		detail = http.StatusText(status)
	}

	return &Problem{
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
		Code:   string(goerrkit.CodeOf(err)),
		Meta:   goerrkit.PublicMetaOf(err),
	}
}

func codeFromStatus(status int) goerrkit.Code {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return goerrkit.CodeInvalidArgument
	case http.StatusUnauthorized:
		return goerrkit.CodeUnauthorized
	case http.StatusForbidden:
		return goerrkit.CodeForbidden
	case http.StatusNotFound:
		return goerrkit.CodeNotFound
	case http.StatusConflict:
		return goerrkit.CodeConflict
	case http.StatusRequestTimeout:
		return goerrkit.CodeCanceled
	case http.StatusTooManyRequests:
		return goerrkit.CodeRateLimited
	case http.StatusServiceUnavailable:
		return goerrkit.CodeUnavailable
	case http.StatusGatewayTimeout:
		return goerrkit.CodeTimeout
	default:
		return goerrkit.CodeInternal
	}
}
```

## How the request flow works

### `GET /users/42`

1. Huma parses the path parameter into `GetUserInput`.
2. The handler calls `findUser`.
3. `findUser` returns a normal `User`.
4. Huma serializes the typed `GetUserOutput`.

### `GET /users/404`

1. Huma parses the request the same way.
2. `findUser` creates a `goerrkit` error:
   - code: `not_found`
   - public message: `user not found`
   - public metadata: `user_id=404`
   - internal metadata: `request_id=req_123`
3. `toProblem` reads that structured error.
4. `httptransport.Status(err)` maps `not_found` to `404`.
5. The returned Huma problem object is serialized.

### `GET /users/500`

1. `findUser` returns a `goerrkit` error with code `unavailable`.
2. The public message is already set to a safe retry-friendly message.
3. `httptransport.Status(err)` maps `unavailable` to `503`.
4. Huma returns a consistent problem response.

## What `goerrkit` is doing for you

- The service function in this example is [findUser](/Users/kmendell/code/ofkm/goerrkit/examples/gin-huma/main.go) and that is where the error meaning is decided.
- The HTTP layer does not inspect `sql.ErrNoRows`, string-match messages, or know which metadata is safe.
- The response adapter in `toProblem` is tiny because the important work was already done when the error was created.

### Why that matters

- If you later add a CLI, worker, or gRPC layer, you can reuse the same structured error.
- If you change the public message, retryability, or code, you change it in one place.
- If you want better logs, traces, or stack inspection, the internal error already carries that context.
- If you want stricter rules about what can leave the server, `PublicMeta` and `Meta` are already separated.

## What this gives you in practice

- `goerrkit` stays in the service layer where your real errors are created and wrapped.
- Gin can still own middleware, health checks, metrics routes, and anything else that does not need OpenAPI registration.
- Huma operations stay strongly typed and documented.
- Clients get a consistent error body with HTTP status, safe message, error code, and public metadata.

## Example outputs

### Health check

```bash
curl http://localhost:8888/healthz
```

```json
{
  "ok": true
}
```

### Successful user lookup

```bash
curl http://localhost:8888/users/42
```

```json
{
  "$schema": "http://localhost:8888/schemas/GetUserOutputBody.json",
  "id": "42",
  "name": "Ada Lovelace"
}
```

What this shows:

- Gin and Huma are sharing the same server cleanly.
- Successful typed responses do not need any special error handling.

### Not found

```bash
curl -H 'X-Request-ID: req_123' http://localhost:8888/users/404
```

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

What this shows:

- `CodeNotFound` became `404`.
- `WithPublicMessage` became the client-facing `detail`.
- `WithPublicMeta` became the response `meta`.
- `WithMeta` did not leak into the response.

Notice that `request_id` never appears in the response, because it was attached with `WithMeta`, not `WithPublicMeta`.

### Upstream unavailable

```bash
curl http://localhost:8888/users/500
```

```json
{
  "$schema": "http://localhost:8888/schemas/Problem.json",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "user lookup is temporarily unavailable",
  "code": "unavailable"
}
```

What this shows:

- The service layer marked the error as `unavailable`.
- The transport mapping turned that into `503`.
- The public message stayed safe and stable.

## The short version

The example helps if you want your handlers to stop doing this:

- inspect low-level errors
- pick statuses inline
- hand-build error JSON
- remember which fields are safe to expose

Instead, your code does this:

1. Create a structured error once in the service layer.
2. Translate that error at the edge.
3. Reuse the same error object across transports.
