---
title: Getting Started
weight: 1
---

# Getting Started

`goerrkit` is designed to feel like normal Go error handling while making it easier to attach the information real systems need.

## Install

```bash
go get github.com/ofkm/goerrkit
```

## Create your first structured error

```go
package main

import (
	"errors"
	"fmt"

	"github.com/ofkm/goerrkit"
)

func main() {
	err := goerrkit.Wrap(errors.New("record missing"), "lookup user")
	err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
	err = goerrkit.WithPublicMessage(err, "user not found")
	err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"user_id": "42"})

	fmt.Println(err.Error())
	fmt.Println(goerrkit.CodeOf(err))
	fmt.Println(goerrkit.PublicMessageOf(err))
}
```

## Design goals

- Keep the standard library error flow intact.
- Separate internal diagnostics from transport-safe output.
- Make typed error codes easy to standardize across services and tools.
- Capture useful context close to where the error is created or wrapped.

## Next steps

- Read [Core Error Model](/docs/core-error-model/) to understand the error shape.
- Read [Transport Mapping](/docs/transport-mapping/) for payload and HTTP usage.
- Read [Examples](/docs/examples/) for API, worker, and CLI flows.
