package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/ofkm/goerrkit"
	httptransport "github.com/ofkm/goerrkit/transport/http"
	"github.com/ofkm/goerrkit/types"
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
	Meta   types.Metadata      `json:"meta,omitempty"`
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

	log.Printf("Gin + Huma example listening on %s", addr())
	log.Fatal(router.Run(addr()))
}

// addr reads PORT from the environment and panics via goerrkit.Must if the
// value is present but not a valid integer — fail fast at startup rather than
// silently ignoring bad config.
func addr() string {
	portStr := os.Getenv("PORT")
	if portStr == "" {
		return ":8888"
	}
	port := goerrkit.Must(strconv.Atoi(portStr))
	return fmt.Sprintf(":%d", port)
}

func findUser(ctx context.Context, id string) (User, error) {
	switch id {
	case "42":
		return User{
			ID:   "42",
			Name: "Ada Lovelace",
		}, nil
	case "404":
		err := goerrkit.Wrap(sql.ErrNoRows, "lookup user").
			WithCode(types.CodeNotFound).
			WithPublicMessage("user not found").
			WithPublicMeta(types.Metadata{"user_id": id})

		if requestID, ok := ctx.Value(requestIDKey{}).(string); ok && requestID != "" {
			err = err.WithMeta(types.Metadata{"request_id": requestID})
		}

		return User{}, err
	default:
		err := goerrkit.Wrap(errors.New("database temporarily unavailable"), "lookup user").
			WithCode(types.CodeUnavailable).
			WithPublicMessage("user lookup is temporarily unavailable").
			WithRetryable(true)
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

func codeFromStatus(status int) types.Code {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return types.CodeInvalidArgument
	case http.StatusUnauthorized:
		return types.CodeUnauthorized
	case http.StatusForbidden:
		return types.CodeForbidden
	case http.StatusNotFound:
		return types.CodeNotFound
	case http.StatusConflict:
		return types.CodeConflict
	case http.StatusRequestTimeout:
		return types.CodeCanceled
	case http.StatusTooManyRequests:
		return types.CodeRateLimited
	case http.StatusServiceUnavailable:
		return types.CodeUnavailable
	case http.StatusGatewayTimeout:
		return types.CodeTimeout
	default:
		return types.CodeInternal
	}
}
