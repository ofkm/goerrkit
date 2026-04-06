---
title: Examples
weight: 4
---

These examples show realistic patterns, not minimal toy snippets. Each one demonstrates the full flow from error creation through to the response or output a real system would produce.

## API handler

A handler that wraps a DB error, annotates it once in the data layer, and lets the response layer read from it without any extra branching. Method chaining keeps annotation compact and readable:

```go
import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"

    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
    httptransport "github.com/ofkm/goerrkit/transport/http"
)

// findUser lives in the data layer. It annotates the error completely
// so callers do not have to know anything about DB error types.
func findUser(ctx context.Context, id string) (User, error) {
    row := db.QueryRowContext(ctx, "SELECT id, name FROM users WHERE id = $1", id)
    var u User
    if err := row.Scan(&u.ID, &u.Name); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return User{}, goerrkit.Wrap(err, "scan user row").
                WithCode(types.CodeNotFound).
                WithPublicMessage("user not found").
                WithPublicMeta(types.Metadata{"user_id": id}).
                WithMeta(types.Metadata{"query": "SELECT id, name FROM users"})
        }
        return User{}, goerrkit.Wrap(err, "scan user row")
    }
    return u, nil
}

// getUser is the HTTP handler. It does not need to know
// the error details — they were set in findUser.
func getUser(w http.ResponseWriter, r *http.Request) {
    user, err := findUser(r.Context(), r.PathValue("id"))
    if err != nil {
        _ = httptransport.Write(w, err)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}
```

The 404 response body the client receives:

```json
{
  "error": {
    "code": "not_found",
    "message": "user not found",
    "meta": { "user_id": "abc" }
  }
}
```

The `query` metadata and the raw `sql.ErrNoRows` message are never in the response.

## Worker / queue consumer

Workers need to know whether to retry before deciding what to do with a failed job. Annotate the error with `WithRetryable` close to the failure, then read it at the dispatch boundary:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

type Job struct {
    ID    string
    Queue string
    Data  []byte
}

func processJob(ctx context.Context, job Job) error {
    if err := callExternalService(ctx, job.Data); err != nil {
        return goerrkit.Wrap(err, "call external service").
            WithCode(types.CodeUnavailable).
            WithRetryable(true). // transient — safe to retry
            WithOp("jobs.process").
            WithMeta(types.Metadata{
                "job_id": job.ID,
                "queue":  job.Queue,
            })
    }
    return nil
}

func dispatch(ctx context.Context, job Job) {
    err := processJob(ctx, job)
    if err == nil {
        queue.Ack(job)
        return
    }

    // Log with all internal context.
    log.Printf("job failed: %v | code=%s retryable=%v",
        err, goerrkit.CodeOf(err), err.(*goerrkit.Error).Retryable())

    if e, ok := err.(*goerrkit.Error); ok && e.Retryable() {
        queue.Nack(job) // re-queue
    } else {
        queue.DeadLetter(job)
    }
}
```

## CLI command

CLI tools need user-safe output to the terminal and richer context for debug or log output. The `transport` package gives you both without two separate error types:

```go
import (
    "fmt"
    "os"

    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
    "github.com/ofkm/goerrkit/transport"
)

func run() error {
    cfg, err := os.ReadFile("config.yaml")
    if err != nil {
        return goerrkit.Wrap(err, "read config file").
            WithCode(types.CodeNotFound).
            WithPublicMessage("config.yaml not found — run `init` first").
            WithMeta(types.Metadata{"path": "config.yaml"})
    }
    _ = cfg
    return nil
}

func main() {
    if err := run(); err != nil {
        payload := transport.PayloadFor(err)

        // User sees the safe message.
        fmt.Fprintf(os.Stderr, "error: %s\n", payload.Message)
        // error: config.yaml not found — run `init` first

        // Debug mode shows the internal chain.
        if os.Getenv("DEBUG") != "" {
            fmt.Fprintf(os.Stderr, "detail: %v\n", err)
            // detail: read config file: open config.yaml: no such file or directory
        }

        os.Exit(1)
    }
}
```

## Branching on error code

Read `CodeOf` anywhere in the call stack to branch without importing internal packages or defining sentinel errors:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

func handleServiceError(err error) {
    switch goerrkit.CodeOf(err) {
    case types.CodeNotFound:
        log.Println("resource missing, skipping")
    case types.CodeUnavailable:
        if e, ok := err.(*goerrkit.Error); ok && e.Retryable() {
            schedule.RetryAfter(30 * time.Second)
        }
    case types.CodeInvalidArgument:
        log.Printf("bad request: %s", goerrkit.PublicMessageOf(err))
    default:
        log.Printf("unexpected error: %v", err)
        alert.Trigger(err)
    }
}
```

## Joining multiple errors

`Join` preserves `errors.Is` and `errors.As` across all combined errors:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

func validate(input Input) error {
    var errs []error
    if input.Name == "" {
        errs = append(errs, goerrkit.New("name is required").WithCode(types.CodeInvalidArgument))
    }
    if input.Email == "" {
        errs = append(errs, goerrkit.New("email is required").WithCode(types.CodeInvalidArgument))
    }
    return goerrkit.Join(errs...)
}

err := validate(Input{})

// errors.As to get the structured error.
var structured *goerrkit.Error
fmt.Println(errors.As(err, &structured)) // true
```

## Layered context across packages

Show how context accumulates naturally as an error moves up through layers:

```go
import (
    "github.com/ofkm/goerrkit"
    "github.com/ofkm/goerrkit/types"
)

// Package: storage
func (s *Store) Get(ctx context.Context, id string) (Item, error) {
    row, err := s.db.QueryRowContext(ctx, query, id).Scan(...)
    if err != nil {
        return Item{}, goerrkit.Wrap(err, "storage.Get")
    }
    return row, nil
}

// Package: service
func (svc *Service) GetItem(ctx context.Context, id string) (Item, error) {
    item, err := svc.store.Get(ctx, id)
    if err != nil {
        return Item{}, goerrkit.Wrap(err, "service.GetItem").WithCode(types.CodeNotFound)
    }
    return item, nil
}

// Package: handler
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
    item, err := h.svc.GetItem(r.Context(), r.PathValue("id"))
    if err != nil {
        // Internal chain (logs only):
        // "service.GetItem: storage.Get: sql: no rows in result set"
        log.Printf("get item: %v", err)

        // HTTP response only sees public fields.
        _ = httptransport.Write(w, err) // 404 {"error":{"code":"not_found","message":"not found"}}
        return
    }
    json.NewEncoder(w).Encode(item)
}
```

## Must, Try, and Catch

Three generic helpers cut down the boilerplate for the most common `if err != nil` patterns.

### `Must` — fail fast at startup

Use `Must` for initialization that cannot reasonably continue on failure. It panics with a structured `*goerrkit.Error`, preserving a stack trace, so you get useful output rather than a nil dereference later:

```go
import (
    "os"
    "strconv"

    "github.com/ofkm/goerrkit"
)

func main() {
    // Panics immediately with a structured error if PORT is not a valid integer.
    port := goerrkit.Must(strconv.Atoi(os.Getenv("PORT")))

    // Config and DB setup follow the same pattern.
    cfg  := goerrkit.Must(config.Load("app.yaml"))
    db   := goerrkit.Must(sql.Open("postgres", cfg.DSN))

    startServer(port, db)
}
```

### `Try` — ok-idiom without the error variable

Use `Try` when you only need to know whether a call succeeded and do not need to inspect the error:

```go
user, ok := goerrkit.Try(store.Find(id))
if !ok {
    return defaultUser
}
// use user...
```

### `Catch` — fallback values

Use `Catch` when a sensible default exists so you can avoid an `if` block entirely:

```go
// Returns "anonymous" if the lookup fails.
displayName := goerrkit.Catch(func() (string, error) { return store.UserName(id) }, "anonymous")

// Returns 0 if parsing fails.
count := goerrkit.Catch(func() (int, error) { return strconv.Atoi(r.URL.Query().Get("count")) }, 0)
```

## Gin + Huma

For a complete web-service example that integrates Gin, the Huma OpenAPI framework, and `goerrkit` in a layered architecture, see [Gin + Huma](/docs/gin-huma/).
