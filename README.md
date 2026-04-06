# goerrkit

<div align="center">

<img src="docs/static/images/logo-dark.svg" alt="Logo" width="500" />

<a href="https://pkg.go.dev/github.com/ofkm/goerrkit"><img src="https://pkg.go.dev/badge/github.com/ofkm/goerrkit.svg" alt="Go Reference"></a>
<a href="https://goreportcard.com/report/github.com/ofkm/goerrkit"><img src="https://goreportcard.com/badge/github.com/ofkm/goerrkit" alt="Go Report Card"></a>
<a href="https://github.com/ofkm/goerrkit/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-BSD--3--Clause-blue.svg" alt="License"></a>

</div>

`goerrkit` is a small Go library for structured errors with typed codes, safe public messages, metadata, stack traces, and transport helpers.

## Highlights

- Typed error codes with a built-in starter set and support for custom codes
- Internal metadata and public metadata kept separate by design
- Standard library compatible wrapping with `errors.Is`, `errors.As`, and `%w`
- Transport-safe payload mapping plus first-class `net/http` helpers

## Install

```bash
go get github.com/ofkm/goerrkit
```

## Docs site

The repository now includes a Hugo docs site built with the Hextra theme.

```bash
hugo server --source docs
```

Build the static site with:

```bash
hugo --source docs
```

The production docs site is deployed at `https://goerrkit.ofkm.dev/`, so the Hugo site base URL in [`docs/hugo.yaml`](/Users/kmendell/code/ofkm/goerrkit/docs/hugo.yaml) is set to that root domain. If the docs move to a different host later, update the base URL or pass `--baseURL` during the deploy build.

## API flow

```go
userErr := goerrkit.Wrap(sql.ErrNoRows, "lookup user")
userErr = goerrkit.WithCode(userErr, goerrkit.CodeNotFound)
userErr = goerrkit.WithPublicMessage(userErr, "user not found")
userErr = goerrkit.WithPublicMeta(userErr, goerrkit.Metadata{"user_id": "42"})

resp := httptransport.Response(userErr)
fmt.Println(resp.Status)
fmt.Println(resp.Error.Code)
fmt.Println(resp.Error.Message)
```

## Worker flow

```go
err := goerrkit.New("queue temporarily unavailable")
err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)
err = goerrkit.WithRetryable(err, true)
err = goerrkit.WithOp(err, "jobs.dispatch")
err = goerrkit.WithMeta(err, goerrkit.Metadata{"queue": "emails"})
```

## CLI flow

```go
err := goerrkit.Wrap(os.ErrNotExist, "load config")
err = goerrkit.WithCode(err, goerrkit.CodeNotFound)

payload := transport.PayloadFor(err)
fmt.Printf("%s: %s\n", payload.Code, payload.Message)
```
