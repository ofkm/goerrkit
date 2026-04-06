---
title: goerrkit
toc: false
---

# Errors that carry signal, not ceremony.

`goerrkit` gives APIs, workers, and CLIs a compact error model with typed codes, safe public messages, stack traces, metadata boundaries, and clean transport mapping.

[Read the docs](/docs/getting-started/) and [browse the package](https://pkg.go.dev/github.com/ofkm/goerrkit).

{{< callout type="info" >}}
Standard Go errors are excellent at composition, but most teams still end up hand-rolling codes, response-safe messages, metadata conventions, and HTTP status mapping. `goerrkit` pulls those pieces into one small toolkit.
{{< /callout >}}

## Built for the places errors get expensive

{{< cards cols="3" >}}
  {{< card link="/docs/transport-mapping/" title="APIs" subtitle="Map typed failures to HTTP responses without leaking internal messages or private metadata." icon="globe-alt" >}}
  {{< card link="/docs/examples/" title="Workers" subtitle="Attach retryability, operation names, and diagnostics close to the failure point so queue behavior stays obvious." icon="server" >}}
  {{< card link="/docs/examples/" title="CLIs" subtitle="Keep terminal output user-safe while preserving richer context for logs, debug output, and tests." icon="terminal" >}}
{{< /cards >}}

## Core shape

- Typed `Code` values with built-in starter constants
- Internal `Meta` and transport-safe `PublicMeta`
- Public-safe message defaults for predictable responses
- Stack capture on create and wrap
- Compatibility with `errors.Is`, `errors.As`, and `%w`

## First request shape

```go
err := goerrkit.Wrap(sql.ErrNoRows, "lookup user")
err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
err = goerrkit.WithPublicMessage(err, "user not found")
err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"user_id": "42"})

_ = httptransport.Write(w, err)
```

## Documentation path

{{< cards cols="3" >}}
  {{< card link="/docs/getting-started/" title="Getting Started" subtitle="Install the module and create your first structured error in a few lines." icon="sparkles" >}}
  {{< card link="/docs/core-error-model/" title="Core Error Model" subtitle="Learn how codes, messages, metadata, stacks, and causes fit together." icon="template" >}}
  {{< card link="/docs/transport-mapping/" title="Transport Mapping" subtitle="Use safe payloads, generic transport attributes, and HTTP response helpers." icon="arrow-right" >}}
{{< /cards >}}
