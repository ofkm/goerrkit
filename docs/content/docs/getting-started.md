---
title: Getting Started
weight: 1
---

`goerrkit` is designed to feel like normal Go error handling while making it easier to attach the information real systems need: typed codes, safe messages for clients, internal metadata for logs, and stack traces for debugging.

## Install

```bash
go get github.com/ofkm/goerrkit
```

## Core concept

Most Go errors carry only a message string. That is fine for simple programs, but services, workers, and CLIs usually need to answer several more questions about every error:

- **What category is this?** (not found, invalid input, internal, …)
- **What can I safely send to the caller?** (HTTP response body, CLI output, queue error metadata)
- **What should stay internal?** (raw DB error, stack trace, request IDs)
- **Should this be retried?**

`goerrkit` bundles the answers to all those questions into a single `*Error` value instead of scattering the logic across handlers, middleware, and helpers.

## Your first structured error

```go
package main

import (
	"fmt"
	"database/sql"

	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/types"
)

func main() {
	// Wrap the underlying DB error and annotate it in one fluent chain.
	err := goerrkit.Wrap(sql.ErrNoRows, "lookup user").
		WithCode(types.CodeNotFound).
		WithPublicMessage("user not found").
		WithPublicMeta(types.Metadata{"user_id": "42"})

	// The internal Error() string includes the full chain.
	fmt.Println(err.Error())         // lookup user: sql: no rows in result set

	// These accessors are safe to read anywhere in the call stack.
	fmt.Println(goerrkit.CodeOf(err))          // not_found
	fmt.Println(goerrkit.PublicMessageOf(err)) // user not found
}
```

The underlying `sql.ErrNoRows` is preserved and reachable with `errors.Is` and `errors.As`. The public message and metadata are only exposed when you explicitly call `WithPublicMessage` or `WithPublicMeta`.

You can also use the package-level helpers if you receive a plain `error` and need to annotate it without a type assertion:

```go
err = goerrkit.WithCode(err, types.CodeNotFound)
err = goerrkit.WithPublicMessage(err, "user not found")
```

Both styles produce identical results.

## Sending the error over HTTP

After annotating the error, a single call writes a safe JSON response:

```go
import httptransport "github.com/ofkm/goerrkit/transport/http"

func getUser(w http.ResponseWriter, r *http.Request) {
	err := lookupUser(r.Context(), r.PathValue("id"))
	if err != nil {
		_ = httptransport.Write(w, err)
		return
	}
	// ...
}
```

The JSON response the client sees:

```json
{
  "error": {
    "code": "not_found",
    "message": "user not found",
    "meta": { "user_id": "42" }
  }
}
```

The raw `sql.ErrNoRows` message never leaves the server.

## Standard library compatibility

`goerrkit` errors are fully compatible with the standard library:

```go
import (
	"database/sql"

	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/types"
)

err := goerrkit.Wrap(sql.ErrNoRows, "lookup user")

// errors.Is works through the cause chain.
fmt.Println(errors.Is(err, sql.ErrNoRows)) // true

// errors.As works too.
var structured *goerrkit.Error
fmt.Println(errors.As(err, &structured))   // true
fmt.Println(structured.Code())             // internal (before WithCode is called)
```

## Cutting `if err != nil` boilerplate

Three generic helpers cover the most common patterns:

```go
// Must — panic with a structured error at startup if something is unrecoverable.
cfg  := goerrkit.Must(config.Load("app.yaml"))
port := goerrkit.Must(strconv.Atoi(os.Getenv("PORT")))

// Try — ok-idiom without declaring an error variable.
user, ok := goerrkit.Try(store.Find(id))
if !ok {
    return defaultUser
}

// Catch — inline fallback value when you do not need the error.
name := goerrkit.Catch(func() (string, error) { return store.UserName(id) }, "anonymous")
```

See [Examples → Must, Try, and Catch](/docs/examples/#must-try-and-catch) for more detail.

## Design goals

- Keep the standard library error flow intact — no new interfaces to implement.
- Separate internal diagnostics from transport-safe output by design.
- Make typed error codes easy to standardize across services and tools.
- Capture stack traces close to the failure point, not at the response layer.

## Next steps

- Read [Core Error Model](/docs/core-error-model/) to understand how codes, messages, metadata, and stacks fit together.
- Read [Transport Mapping](/docs/transport-mapping/) to learn how to build HTTP responses and generic transport payloads.
- Read [Examples](/docs/examples/) for complete API, worker, and CLI patterns.
