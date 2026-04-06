---
title: Examples
weight: 4
---

These examples show realistic patterns, not minimal toy snippets. Each one demonstrates the full flow from error creation through to the response or output a real system would produce.

## API handler

A handler that wraps a DB error, annotates it once in the data layer, and lets the response layer read from it without any extra branching:

```go
import (
    "database/sql"
    "encoding/json"
    "net/http"

    "github.com/ofkm/goerrkit"
    httptransport "github.com/ofkm/goerrkit/transport/http"
)

// findUser lives in the data layer. It annotates the error completely
// so callers do not have to know anything about DB error types.
func findUser(ctx context.Context, id string) (User, error) {
    row := db.QueryRowContext(ctx, "SELECT id, name FROM users WHERE id = $1", id)
    var u User
    if err := row.Scan(&u.ID, &u.Name); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            e := goerrkit.Wrap(err, "scan user row")
            e = goerrkit.WithCode(e, goerrkit.CodeNotFound)
            e = goerrkit.WithPublicMessage(e, "user not found")
            e = goerrkit.WithPublicMeta(e, goerrkit.Metadata{"user_id": id})
            e = goerrkit.WithMeta(e, goerrkit.Metadata{"query": "SELECT id, name FROM users"})
            return User{}, e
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
)

type Job struct {
    ID    string
    Queue string
    Data  []byte
}

func processJob(ctx context.Context, job Job) error {
    if err := callExternalService(ctx, job.Data); err != nil {
        e := goerrkit.Wrap(err, "call external service")
        e = goerrkit.WithCode(e, goerrkit.CodeUnavailable)
        e = goerrkit.WithRetryable(e, true) // transient — safe to retry
        e = goerrkit.WithOp(e, "jobs.process")
        e = goerrkit.WithMeta(e, goerrkit.Metadata{
            "job_id": job.ID,
            "queue":  job.Queue,
        })
        return e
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
    "github.com/ofkm/goerrkit/transport"
)

func run() error {
    cfg, err := os.ReadFile("config.yaml")
    if err != nil {
        e := goerrkit.Wrap(err, "read config file")
        e = goerrkit.WithCode(e, goerrkit.CodeNotFound)
        e = goerrkit.WithPublicMessage(e, "config.yaml not found — run `init` first")
        e = goerrkit.WithMeta(e, goerrkit.Metadata{"path": "config.yaml"})
        return e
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
func handleServiceError(err error) {
    switch goerrkit.CodeOf(err) {
    case goerrkit.CodeNotFound:
        log.Println("resource missing, skipping")
    case goerrkit.CodeUnavailable:
        if e, ok := err.(*goerrkit.Error); ok && e.Retryable() {
            schedule.RetryAfter(30 * time.Second)
        }
    case goerrkit.CodeInvalidArgument:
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
var (
    errNameEmpty  = errors.New("name is required")
    errEmailEmpty = errors.New("email is required")
)

func validate(input Input) error {
    var errs []error
    if input.Name == "" {
        errs = append(errs, goerrkit.WithCode(goerrkit.New("name is required"), goerrkit.CodeInvalidArgument))
    }
    if input.Email == "" {
        errs = append(errs, goerrkit.WithCode(goerrkit.New("email is required"), goerrkit.CodeInvalidArgument))
    }
    return goerrkit.Join(errs...)
}

err := validate(Input{})

// errors.Is still works through the join.
fmt.Println(errors.Is(err, errNameEmpty))  // false — different instances
// Use errors.As to get the structured error.
var structured *goerrkit.Error
fmt.Println(errors.As(err, &structured))   // true
```

## Layered context across packages

Show how context accumulates naturally as an error moves up through layers:

```go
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
        return Item{}, goerrkit.WithCode(
            goerrkit.Wrap(err, "service.GetItem"),
            goerrkit.CodeNotFound,
        )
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

## Gin + Huma

For a complete web-service example that integrates Gin, the Huma OpenAPI framework, and `goerrkit` in a layered architecture, see [Gin + Huma](/docs/gin-huma/).
