package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/ofkm/goerrkit"
	httptransport "github.com/ofkm/goerrkit/transport/http"
)

type requestIDKey struct{}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Problem struct {
	Type   string              `json:"type,omitempty"`
	Title  string              `json:"title,omitempty"`
	Status int                 `json:"status,omitempty"`
	Detail string              `json:"detail,omitempty"`
	Code   string              `json:"code,omitempty"`
	Meta   goerrkit.Metadata   `json:"meta,omitempty"`
	Errors []*huma.ErrorDetail `json:"errors,omitempty"`
}

func (p *Problem) Error() string {
	return p.Detail
}

func (p *Problem) GetStatus() int {
	return p.Status
}

func (p *Problem) ContentType(ct string) string {
	if ct == "application/json" {
		return "application/problem+json"
	}
	return ct
}

func main() {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	config := huma.DefaultConfig("Users API", "1.0.0")
	config.DocsPath = "/reference"
	config.OpenAPIPath = "/openapi"

	api := humagin.New(router, config)

	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		details := make([]*huma.ErrorDetail, 0, len(errs))
		for _, err := range errs {
			if err == nil {
				continue
			}
			if detailer, ok := err.(huma.ErrorDetailer); ok {
				details = append(details, detailer.ErrorDetail())
				continue
			}
			details = append(details, &huma.ErrorDetail{Message: err.Error()})
		}

		return &Problem{
			Title:  http.StatusText(status),
			Status: status,
			Detail: msg,
			Code:   string(codeFromStatus(status)),
			Errors: details,
		}
	}

	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		ginCtx := humagin.Unwrap(ctx)
		requestID := ginCtx.GetHeader("X-Request-ID")
		if requestID != "" {
			ctx = huma.WithValue(ctx, requestIDKey{}, requestID)
		}
		next(ctx)
	})

	type GetUserInput struct {
		ID string `path:"id" example:"42"`
	}

	type GetUserOutput struct {
		Body User
	}

	huma.Register(api, huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/users/{id}",
		Summary:     "Get a user",
		Description: "Returns a user or a structured problem response derived from goerrkit.",
	}, func(ctx context.Context, input *GetUserInput) (*GetUserOutput, error) {
		user, err := findUser(ctx, input.ID)
		if err != nil {
			return nil, toProblem(err)
		}

		return &GetUserOutput{
			Body: user,
		}, nil
	})

	log.Println("Gin + Huma example listening on :8888")
	log.Fatal(router.Run(":8888"))
}

func findUser(ctx context.Context, id string) (User, error) {
	switch id {
	case "42":
		return User{
			ID:   "42",
			Name: "Ada Lovelace",
		}, nil
	case "404":
		err := goerrkit.Wrap(sql.ErrNoRows, "lookup user")
		err = goerrkit.WithCode(err, goerrkit.CodeNotFound)
		err = goerrkit.WithPublicMessage(err, "user not found")
		err = goerrkit.WithPublicMeta(err, goerrkit.Metadata{
			"user_id": id,
		})

		if requestID, ok := ctx.Value(requestIDKey{}).(string); ok && requestID != "" {
			err = goerrkit.WithMeta(err, goerrkit.Metadata{
				"request_id": requestID,
			})
		}

		return User{}, err
	default:
		err := goerrkit.Wrap(errors.New("database temporarily unavailable"), "lookup user")
		err = goerrkit.WithCode(err, goerrkit.CodeUnavailable)
		err = goerrkit.WithPublicMessage(err, "user lookup is temporarily unavailable")
		err = goerrkit.WithRetryable(err, true)
		return User{}, err
	}
}

func toProblem(err error) huma.StatusError {
	status := httptransport.Status(err)
	detail := goerrkit.PublicMessageOf(err)
	if detail == "" {
		detail = http.StatusText(status)
	}

	return &Problem{
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
		Code:   string(goerrkit.CodeOf(err)),
		Meta:   goerrkit.PublicMetaOf(err),
	}
}

func codeFromStatus(status int) goerrkit.Code {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return goerrkit.CodeInvalidArgument
	case http.StatusUnauthorized:
		return goerrkit.CodeUnauthorized
	case http.StatusForbidden:
		return goerrkit.CodeForbidden
	case http.StatusNotFound:
		return goerrkit.CodeNotFound
	case http.StatusConflict:
		return goerrkit.CodeConflict
	case http.StatusRequestTimeout:
		return goerrkit.CodeCanceled
	case http.StatusTooManyRequests:
		return goerrkit.CodeRateLimited
	case http.StatusServiceUnavailable:
		return goerrkit.CodeUnavailable
	case http.StatusGatewayTimeout:
		return goerrkit.CodeTimeout
	default:
		return goerrkit.CodeInternal
	}
}
