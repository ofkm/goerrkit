package httptransport_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ofkm/goerrkit"
	httptransport "github.com/ofkm/goerrkit/transport/http"
)

func TestStatusUsesDefaultMappings(t *testing.T) {
	err := goerrkit.WithCode(goerrkit.New("missing"), goerrkit.CodeNotFound)
	if got := httptransport.Status(err); got != http.StatusNotFound {
		t.Fatalf("Status(err) = %d, want %d", got, http.StatusNotFound)
	}
}

func TestStatusOverridesTakePrecedence(t *testing.T) {
	err := goerrkit.WithCode(goerrkit.New("busy"), goerrkit.CodeUnavailable)
	if got := httptransport.Status(err, httptransport.WithStatus(goerrkit.CodeUnavailable, http.StatusBadGateway)); got != http.StatusBadGateway {
		t.Fatalf("Status(err) = %d, want %d", got, http.StatusBadGateway)
	}
}

func TestResponseOnlyIncludesSafeFields(t *testing.T) {
	err := goerrkit.New("password=secret")
	err = goerrkit.WithCode(err, goerrkit.CodeInternal)
	err = goerrkit.WithMeta(err, goerrkit.Metadata{"dsn": "postgres://secret"})
	err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"request_id": "abc"})

	resp := httptransport.Response(err)
	if resp.Status != http.StatusInternalServerError {
		t.Fatalf("Response status = %d", resp.Status)
	}
	if resp.Error.Message != "internal error" {
		t.Fatalf("Response message = %q", resp.Error.Message)
	}
	if _, ok := resp.Error.Meta["dsn"]; ok {
		t.Fatalf("response exposed internal metadata")
	}
	if resp.Error.Meta["request_id"] != "abc" {
		t.Fatalf("response meta request_id = %v", resp.Error.Meta["request_id"])
	}
}

func TestWriteSerializesJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := goerrkit.Wrap(errors.New("record missing"), "lookup")
	err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
	err = goerrkit.WithPublicMessage(err, "user not found")

	if writeErr := httptransport.Write(recorder, err); writeErr != nil {
		t.Fatalf("Write returned error: %v", writeErr)
	}

	if got := recorder.Code; got != http.StatusNotFound {
		t.Fatalf("recorder.Code = %d, want %d", got, http.StatusNotFound)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}

	var resp struct {
		Error struct {
			Code    string         `json:"code"`
			Message string         `json:"message"`
			Meta    map[string]any `json:"meta"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if resp.Error.Code != string(goerrkit.CodeNotFound) {
		t.Fatalf("resp.Error.Code = %q", resp.Error.Code)
	}
	if resp.Error.Message != "user not found" {
		t.Fatalf("resp.Error.Message = %q", resp.Error.Message)
	}
}

func TestWriteFallsBackWhenPublicMetaCannotMarshal(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := goerrkit.WithCode(goerrkit.New("boom"), goerrkit.CodeInvalidArgument)
	err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{"bad": func() {}})

	if writeErr := httptransport.Write(recorder, err); writeErr != nil {
		t.Fatalf("Write returned error: %v", writeErr)
	}

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("recorder.Code = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	var resp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if resp.Error.Code != string(goerrkit.CodeInternal) {
		t.Fatalf("resp.Error.Code = %q", resp.Error.Code)
	}
	if resp.Error.Message != "internal error" {
		t.Fatalf("resp.Error.Message = %q", resp.Error.Message)
	}
}
