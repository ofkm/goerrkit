package transport

import (
	"github.com/ofkm/goerrkit"
	"github.com/ofkm/goerrkit/types"
)

// Attributes stores transport-specific mapping data.
type Attributes map[string]any

// Payload is a transport-safe error body.
type Payload struct {
	Code    types.Code     `json:"code"`
	Message string         `json:"message"`
	Meta    types.Metadata `json:"meta,omitempty"`
}

// Mapping contains the serialized payload plus transport-specific attributes.
type Mapping struct {
	Payload    Payload
	Attributes Attributes
}

// Option configures a Mapper.
type Option func(*Mapper)

// Mapper converts errors into transport payloads and attributes.
type Mapper struct {
	defaultAttributes Attributes
	codeAttributes    map[types.Code]Attributes
}

// NewMapper constructs a mapper with the provided options.
func NewMapper(opts ...Option) Mapper {
	mapper := Mapper{
		codeAttributes: make(map[types.Code]Attributes),
	}
	for _, opt := range opts {
		opt(&mapper)
	}
	return mapper
}

// WithAttributes configures transport attributes for a code.
func WithAttributes(code types.Code, attrs Attributes) Option {
	return func(mapper *Mapper) {
		if mapper.codeAttributes == nil {
			mapper.codeAttributes = make(map[types.Code]Attributes)
		}
		mapper.codeAttributes[code] = cloneAttributes(attrs)
	}
}

// WithDefaultAttributes configures fallback transport attributes.
func WithDefaultAttributes(attrs Attributes) Option {
	return func(mapper *Mapper) {
		mapper.defaultAttributes = cloneAttributes(attrs)
	}
}

// Map converts err into a transport mapping.
func (m Mapper) Map(err error) Mapping {
	payload := PayloadFor(err)
	code := payload.Code
	attrs := cloneAttributes(m.defaultAttributes)
	if perCode, ok := m.codeAttributes[code]; ok {
		attrs = mergeAttributes(attrs, perCode)
	}
	return Mapping{
		Payload:    payload,
		Attributes: attrs,
	}
}

// PayloadFor converts err into a safe payload.
func PayloadFor(err error) Payload {
	if err == nil {
		return Payload{}
	}

	return Payload{
		Code:    goerrkit.CodeOf(err),
		Message: goerrkit.PublicMessageOf(err),
		Meta:    goerrkit.PublicMetaOf(err),
	}
}

func cloneAttributes(attrs Attributes) Attributes {
	if len(attrs) == 0 {
		return nil
	}

	cloned := make(Attributes, len(attrs))
	for key, value := range attrs {
		cloned[key] = value
	}
	return cloned
}

func mergeAttributes(current Attributes, incoming Attributes) Attributes {
	if len(incoming) == 0 {
		return cloneAttributes(current)
	}

	merged := cloneAttributes(current)
	if merged == nil {
		merged = make(Attributes, len(incoming))
	}
	for key, value := range incoming {
		merged[key] = value
	}

	return merged
}
