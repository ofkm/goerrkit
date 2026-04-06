---
title: API Reference
weight: 5
---

# API Reference

## Core constructors

- `goerrkit.New(message string) *goerrkit.Error`
- `goerrkit.Wrap(err error, message string) *goerrkit.Error`
- `goerrkit.Join(errs ...error) *goerrkit.Error`

## Error annotations

- `goerrkit.WithCode(err error, code goerrkit.Code) *goerrkit.Error`
- `goerrkit.WithPublicMessage(err error, message string) *goerrkit.Error`
- `goerrkit.WithOp(err error, op string) *goerrkit.Error`
- `goerrkit.WithMeta(err error, meta goerrkit.Metadata) *goerrkit.Error`
- `goerrkit.WithPublicMeta(err error, meta goerrkit.Metadata) *goerrkit.Error`
- `goerrkit.WithRetryable(err error, retryable bool) *goerrkit.Error`
- `goerrkit.WithStack(err error) *goerrkit.Error`

## Accessors

- `goerrkit.CodeOf(err error) goerrkit.Code`
- `goerrkit.PublicMessageOf(err error) string`
- `goerrkit.MetaOf(err error) goerrkit.Metadata`
- `goerrkit.PublicMetaOf(err error) goerrkit.Metadata`
- `goerrkit.StackOf(err error) goerrkit.Stack`

## Transport packages

- `transport.PayloadFor(err error) transport.Payload`
- `transport.NewMapper(opts ...transport.Option) transport.Mapper`
- `httptransport.Status(err error, opts ...httptransport.Option) int`
- `httptransport.Response(err error, opts ...httptransport.Option) httptransport.ErrorResponse`
- `httptransport.Write(w http.ResponseWriter, err error, opts ...httptransport.Option) error`
