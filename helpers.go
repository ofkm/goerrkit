package goerrkit

// Must returns v if err is nil. If err is non-nil it panics with a structured
// *Error wrapping err, preserving the stack trace. Use Must for one-time
// initialization where a failure is unrecoverable — config loading, DB setup,
// required file parsing, etc.
//
//	cfg := goerrkit.Must(config.Load())
func Must[T any](v T, err error) T {
	if err != nil {
		panic(normalize(err))
	}
	return v
}

// Try returns (v, true) if err is nil. If err is non-nil it returns the zero
// value of T and false. Use Try when a boolean sentinel is enough and the
// exact error does not need to propagate further.
//
//	user, ok := goerrkit.Try(store.Find(id))
//	if !ok {
//	    return fallback
//	}
func Try[T any](v T, err error) (T, bool) {
	if err != nil {
		var zero T
		return zero, false
	}
	return v, true
}

// Catch calls fn and returns its value if err is nil; otherwise it returns
// fallback. Use Catch when a sensible default exists and you do not need to
// inspect the error.
//
//	name := goerrkit.Catch(func() (string, error) { return store.UserName(id) }, "anonymous")
func Catch[T any](fn func() (T, error), fallback T) T {
	v, err := fn()
	if err != nil {
		return fallback
	}
	return v
}
