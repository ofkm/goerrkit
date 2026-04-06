package goerrkit_test

import (
	"errors"
	"fmt"

	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/transport"
	httptransport "github.com/ofkm/goerrkit/transport/http"
	"github.com/ofkm/goerrkit/types"
)

func Example_apiFlow() {
	err := goerrkit.Wrap(errors.New("record missing"), "lookup user")
	err = goerrkit.WithCode(err, types.CodeNotFound)
	err = goerrkit.WithPublicMessage(err, "user not found")
	err = goerrkit.WithPublicMeta(err, types.Metadata{"user_id": "42"})

	resp := httptransport.Response(err)
	fmt.Println(resp.Status)
	fmt.Println(resp.Error.Code)
	fmt.Println(resp.Error.Message)
	fmt.Println(resp.Error.Meta["user_id"])
	// Output:
	// 404
	// not_found
	// user not found
	// 42
}

func Example_workerFlow() {
	err := goerrkit.New("queue temporarily unavailable")
	err = goerrkit.WithCode(err, types.CodeUnavailable)
	err = goerrkit.WithRetryable(err, true)
	err = goerrkit.WithOp(err, "jobs.dispatch")

	fmt.Println(goerrkit.CodeOf(err))
	fmt.Println(err.Retryable())
	fmt.Println(err.Op())
	// Output:
	// unavailable
	// true
	// jobs.dispatch
}

func Example_cliFlow() {
	err := goerrkit.Wrap(errors.New("open config: no such file or directory"), "load config")
	err = goerrkit.WithCode(err, types.CodeNotFound)

	payload := transport.PayloadFor(err)
	fmt.Println(payload.Code)
	fmt.Println(payload.Message)
	// Output:
	// not_found
	// not found
}
