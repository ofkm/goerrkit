package goerrkit_test

import (
	"errors"
	"testing"

	"github.com/ofkm/goerrkit"
)

func TestMust_ReturnsValue(t *testing.T) {
	got := goerrkit.Must(42, nil)
	if got != 42 {
		t.Fatalf("Must() = %d, want 42", got)
	}
}

func TestMust_PanicsOnError(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Must() did not panic on non-nil error")
		}
		if _, ok := r.(*goerrkit.Error); !ok {
			t.Fatalf("Must() panic value is %T, want *goerrkit.Error", r)
		}
	}()
	goerrkit.Must("", errors.New("boom"))
}

func TestTry_ReturnsValueAndTrue(t *testing.T) {
	v, ok := goerrkit.Try(99, nil)
	if !ok {
		t.Fatal("Try() ok = false, want true")
	}
	if v != 99 {
		t.Fatalf("Try() v = %d, want 99", v)
	}
}

func TestTry_ReturnsZeroAndFalse(t *testing.T) {
	v, ok := goerrkit.Try(0, errors.New("fail"))
	if ok {
		t.Fatal("Try() ok = true, want false")
	}
	if v != 0 {
		t.Fatalf("Try() v = %d, want 0", v)
	}
}

func TestCatch_ReturnsValueOnNilErr(t *testing.T) {
	got := goerrkit.Catch(func() (string, error) { return "real", nil }, "default")
	if got != "real" {
		t.Fatalf("Catch() = %q, want %q", got, "real")
	}
}

func TestCatch_ReturnsFallbackOnErr(t *testing.T) {
	got := goerrkit.Catch(func() (string, error) { return "", errors.New("fail") }, "default")
	if got != "default" {
		t.Fatalf("Catch() = %q, want %q", got, "default")
	}
}
