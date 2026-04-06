---
title: Examples
weight: 4
---

# Examples

## API handler

```go
func getUser(w http.ResponseWriter, r *http.Request) {
	err := goerrkit.Wrap(sql.ErrNoRows, "lookup user")
	err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
	err = goerrkit.WithPublicMessage(err, "user not found")
	err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"user_id": "42"})

	_ = httptransport.Write(w, err)
}
```

## Worker or queue consumer

```go
func dispatch(job Job) error {
	err := goerrkit.New("queue temporarily unavailable")
	err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)
	err = goerrkit.WithRetryable(err, true)
	err = goerrkit.WithOp(err, "jobs.dispatch")
	err = goerrkit.WithMeta(err, goerrkit.Metadata{"queue": job.Queue})
	return err
}
```

## CLI command

```go
func run() error {
	err := goerrkit.Wrap(os.ErrNotExist, "load config")
	err = goerrkit.WithCode(err, goerrkit.CodeNotFound)

	payload := transport.PayloadFor(err)
	fmt.Printf("%s: %s\n", payload.Code, payload.Message)
	return err
}
```

## Joining errors

```go
joined := goerrkit.Join(errA, errB, errC)
if errors.Is(joined, errB) {
	// still works with the standard library
}
```

## Gin + Huma

If you want a full web-service example with Gin plus the official Huma Gin adapter, see [Gin + Huma](/docs/gin-huma/).
