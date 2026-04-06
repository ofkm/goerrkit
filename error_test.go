package goerrkit_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/ofkm/goerrkit"
)

func TestNewAndWrapPreserveContext(t *testing.T) {
	root := goerrkit.New("database offline")
	root = goerrkit.WithCode(root, goerrkit.CodeUnavailable)
	root = goerrkit.WithPublicMessage(root, "service unavailable")
	root = goerrkit.WithMeta(root, goerrkit.Metadata{"component": "postgres"})
	root = goerrkit.WithPublicMeta(root, goerrkit.Metadata{"retry_after": "30s"})
	root = goerrkit.WithRetryable(root, true)

	wrapped := goerrkit.Wrap(root, "create user")
	wrapped = goerrkit.WithOp(wrapped, "users.create")

	if got := wrapped.Code(); got != goerrkit.CodeUnavailable {
		t.Fatalf("Code() = %q, want %q", got, goerrkit.CodeUnavailable)
	}
	if got := wrapped.PublicMessage(); got != "service unavailable" {
		t.Fatalf("PublicMessage() = %q", got)
	}
	if got := wrapped.Op(); got != "users.create" {
		t.Fatalf("Op() = %q", got)
	}
	if got := wrapped.Meta()["component"]; got != "postgres" {
		t.Fatalf("Meta()[component] = %v", got)
	}
	if got := wrapped.PublicMeta()["retry_after"]; got != "30s" {
		t.Fatalf("PublicMeta()[retry_after] = %v", got)
	}
	if !wrapped.Retryable() {
		t.Fatalf("Retryable() = false, want true")
	}
	if wrapped.Cause() != root {
		t.Fatalf("Cause() did not preserve wrapped error")
	}
	if len(root.Stack()) == 0 {
		t.Fatalf("root stack was not captured")
	}
	if len(wrapped.Stack()) == 0 {
		t.Fatalf("wrapped stack was not captured")
	}
	if got, want := len(wrapped.Stack()), len(root.Stack()); got != want {
		t.Fatalf("wrapped stack length = %d, want %d", got, want)
	}
}

func TestWrapPlainErrorCapturesStack(t *testing.T) {
	wrapped := goerrkit.Wrap(errors.New("disk full"), "persist document")
	if got := wrapped.Code(); got != goerrkit.CodeInternal {
		t.Fatalf("Code() = %q, want %q", got, goerrkit.CodeInternal)
	}
	if len(wrapped.Stack()) == 0 {
		t.Fatalf("expected stack capture for wrapped plain error")
	}
}

func TestJoinSupportsErrorsIsAndAs(t *testing.T) {
	sentinel := errors.New("sentinel")
	first := goerrkit.WithCode(goerrkit.New("missing"), goerrkit.CodeNotFound)
	joined := goerrkit.Join(first, sentinel)

	if !errors.Is(joined, sentinel) {
		t.Fatalf("errors.Is(joined, sentinel) = false, want true")
	}

	var structured *goerrkit.Error
	if !errors.As(joined, &structured) {
		t.Fatalf("errors.As(joined, *Error) = false, want true")
	}
	if structured.Code() != goerrkit.CodeInternal {
		t.Fatalf("structured.Code() = %q, want %q", structured.Code(), goerrkit.CodeInternal)
	}
}

func TestWithHelpersNormalizePlainErrors(t *testing.T) {
	err := goerrkit.WithCode(errors.New("boom"), goerrkit.CodeConflict)
	err = goerrkit.WithPublicMessage(err, "already exists")
	err = goerrkit.WithMeta(err, goerrkit.Metadata{"id": 7})

	if got := goerrkit.CodeOf(err); got != goerrkit.CodeConflict {
		t.Fatalf("CodeOf(err) = %q", got)
	}
	if got := goerrkit.PublicMessageOf(err); got != "already exists" {
		t.Fatalf("PublicMessageOf(err) = %q", got)
	}
	if got := goerrkit.MetaOf(err)["id"]; got != 7 {
		t.Fatalf("MetaOf(err)[id] = %v", got)
	}
}

func TestPublicMessageDefaults(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "internal uses safe fallback",
			err:  goerrkit.New("db password mismatch"),
			want: "internal error",
		},
		{
			name: "code derives words",
			err:  goerrkit.WithCode(goerrkit.New("bad input"), goerrkit.CodeInvalidArgument),
			want: "invalid argument",
		},
		{
			name: "plain errors are internal",
			err:  errors.New("boom"),
			want: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goerrkit.PublicMessageOf(tt.err); got != tt.want {
				t.Fatalf("PublicMessageOf(err) = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMetadataCopiesAreCallerSafe(t *testing.T) {
	meta := goerrkit.Metadata{"attempt": 1}
	err := goerrkit.WithMeta(goerrkit.New("retry"), meta)
	meta["attempt"] = 2

	got := err.Meta()
	got["attempt"] = 3

	if err.Meta()["attempt"] != 1 {
		t.Fatalf("err.Meta()[attempt] = %v, want 1", err.Meta()["attempt"])
	}
}

func TestConcurrentReadsAreSafe(t *testing.T) {
	err := goerrkit.New("busy")
	err = goerrkit.WithMeta(err, goerrkit.Metadata{"queue": "emails"})
	err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"job": "welcome"})
	err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = err.Meta()
			_ = err.PublicMeta()
			_ = err.Stack()
			_ = err.PublicMessage()
			_ = err.Error()
		}()
	}
	wg.Wait()
}

func TestErrorStringIncludesOpAndWrap(t *testing.T) {
	err := goerrkit.Wrap(errors.New("timeout"), "fetch upstream")
	err = goerrkit.WithOp(err, "proxy.request")

	got := err.Error()
	if !strings.Contains(got, "proxy.request") {
		t.Fatalf("Error() = %q, missing op", got)
	}
	if !strings.Contains(got, "fetch upstream") {
		t.Fatalf("Error() = %q, missing message", got)
	}
}

func TestWithStackRefreshesStack(t *testing.T) {
	err := goerrkit.New("boom")
	original := err.Stack()
	refreshed := goerrkit.WithStack(err)

	if len(refreshed.Stack()) == 0 {
		t.Fatalf("expected refreshed stack")
	}
	if fmt.Sprintf("%p", refreshed) == fmt.Sprintf("%p", err) {
		t.Fatalf("WithStack should return a new error instance")
	}
	if len(original) == 0 {
		t.Fatalf("expected original stack")
	}
}
