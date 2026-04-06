package httptransport

import (
	"encoding/json"
	"net/http"

	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/transport"
)

// ErrorResponse is the JSON response shape emitted by Write.
type ErrorResponse struct {
	Status int               `json:"-"`
	Error  transport.Payload `json:"error"`
}

// Option configures HTTP transport behavior.
type Option func(*config)

type config struct {
	statuses map[goerrkit.Code]int
}

var defaultStatuses = map[goerrkit.Code]int{
	goerrkit.CodeInvalidArgument: http.StatusBadRequest,
	goerrkit.CodeNotFound:        http.StatusNotFound,
	goerrkit.CodeConflict:        http.StatusConflict,
	goerrkit.CodeUnauthorized:    http.StatusUnauthorized,
	goerrkit.CodeForbidden:       http.StatusForbidden,
	goerrkit.CodeTimeout:         http.StatusGatewayTimeout,
	goerrkit.CodeCanceled:        http.StatusRequestTimeout,
	goerrkit.CodeRateLimited:     http.StatusTooManyRequests,
	goerrkit.CodeUnavailable:     http.StatusServiceUnavailable,
	goerrkit.CodeInternal:        http.StatusInternalServerError,
}

// WithStatus overrides the HTTP status for a code.
func WithStatus(code goerrkit.Code, status int) Option {
	return func(cfg *config) {
		cfg.statuses[code] = status
	}
}

// Status maps err to an HTTP status.
func Status(err error, opts ...Option) int {
	if err == nil {
		return 0
	}

	cfg := newConfig(opts...)
	code := goerrkit.CodeOf(err)
	if status, ok := cfg.statuses[code]; ok {
		return status
	}

	return http.StatusInternalServerError
}

// ResponseFor converts err into an HTTP response shape.
func ResponseFor(err error, opts ...Option) ErrorResponse {
	if err == nil {
		return ErrorResponse{}
	}

	return ErrorResponse{
		Status: Status(err, opts...),
		Error:  transport.PayloadFor(err),
	}
}

// Response converts err into an HTTP response shape.
func Response(err error, opts ...Option) ErrorResponse {
	return ResponseFor(err, opts...)
}

// Write serializes err to w as a JSON response.
func Write(w http.ResponseWriter, err error, opts ...Option) error {
	if err == nil {
		return nil
	}

	resp := Response(err, opts...)
	body, marshalErr := json.Marshal(resp)
	if marshalErr != nil {
		resp = ErrorResponse{
			Status: http.StatusInternalServerError,
			Error: transport.Payload{
				Code:    goerrkit.CodeInternal,
				Message: "internal error",
			},
		}
		body = []byte(`{"error":{"code":"internal","message":"internal error"}}`)
	}

	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(resp.Status)

	_, writeErr := w.Write(body)
	return writeErr
}

func newConfig(opts ...Option) config {
	statuses := make(map[goerrkit.Code]int, len(defaultStatuses))
	for code, status := range defaultStatuses {
		statuses[code] = status
	}

	cfg := config{statuses: statuses}
	for _, opt := range opts {
		opt(&cfg)
	}

	return cfg
}
