package transport_test

import (
	"testing"

	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/transport"
	"github.com/ofkm/goerrkit/types"
)

func TestPayloadForUsesPublicFieldsOnly(t *testing.T) {
	err := goerrkit.New("sql: password mismatch")
	err = goerrkit.WithCode(err, types.CodeInternal)
	err = goerrkit.WithMeta(err, types.Metadata{"dsn": "postgres://secret"})
	err = goerrkit.WithPublicMeta(err, types.Metadata{"request_id": "abc123"})

	payload := transport.PayloadFor(err)
	if payload.Code != types.CodeInternal {
		t.Fatalf("payload.Code = %q", payload.Code)
	}
	if payload.Message != "internal error" {
		t.Fatalf("payload.Message = %q", payload.Message)
	}
	if _, ok := payload.Meta["dsn"]; ok {
		t.Fatalf("payload should not expose internal metadata")
	}
	if payload.Meta["request_id"] != "abc123" {
		t.Fatalf("payload.Meta[request_id] = %v", payload.Meta["request_id"])
	}
}

func TestMapperMergesAttributes(t *testing.T) {
	mapper := transport.NewMapper(
		transport.WithDefaultAttributes(transport.Attributes{"family": "server"}),
		transport.WithAttributes(types.CodeNotFound, transport.Attributes{"status": 404}),
	)

	err := goerrkit.WithCode(goerrkit.New("missing"), types.CodeNotFound)
	mapping := mapper.Map(err)

	if mapping.Attributes["family"] != "server" {
		t.Fatalf("family attribute = %v", mapping.Attributes["family"])
	}
	if mapping.Attributes["status"] != 404 {
		t.Fatalf("status attribute = %v", mapping.Attributes["status"])
	}
}
